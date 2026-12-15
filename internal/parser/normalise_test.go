package parser

import (
	"strings"
	"testing"
)

func TestNormalise_TooLarge(t *testing.T) {
	input := strings.Repeat("a", 10001)
	_, err := Normalise(input)
	if err != ErrInputTooLarge {
		t.Fatalf("expected ErrInputTooLarge, got %v", err)
	}
}

func TestNormalise_ExactLimit(t *testing.T) {
	input := strings.Repeat("a", 10000)
	_, err := Normalise(input)
	if err != nil {
		t.Fatalf("10000 runes should be accepted, got %v", err)
	}
}

func TestNormalise_HTMLTags(t *testing.T) {
	got, _ := Normalise("<b>flour</b> and <em>water</em>")
	if got != "flour and water" {
		t.Errorf("got %q", got)
	}
}

func TestNormalise_HTMLEntities(t *testing.T) {
	cases := []struct{ in, want string }{
		{"1 &amp; 2", "1 & 2"},
		{"&frac12; cup", "1/2 cup"},
		{"&frac14; tsp", "1/4 tsp"},
		{"&frac34; cup", "3/4 cup"},
		{"&nbsp;flour", " flour"},
	}
	for _, c := range cases {
		got, _ := Normalise(c.in)
		if got != c.want {
			t.Errorf("Normalise(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestNormalise_MarkdownStripping(t *testing.T) {
	cases := []struct{ in, want string }{
		{"**flour**", "flour"},
		{"__flour__", "flour"},
		{"*flour*", "flour"},
		{"_flour_", "flour"},
		{"# Ingredients", "Ingredients"},
		{"## Method", "Method"},
		{"[Bake](https://example.com)", "Bake"},
		{"`code`", "code"},
	}
	for _, c := range cases {
		got, _ := Normalise(c.in)
		if got != c.want {
			t.Errorf("Normalise(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestNormalise_TrailingAsterisks(t *testing.T) {
	cases := []struct{ in, want string }{
		{"sourdough starter**", "sourdough starter"},
		{"starter*", "starter"},
		{"flour***", "flour"},
	}
	for _, c := range cases {
		got, _ := Normalise(c.in)
		if got != c.want {
			t.Errorf("Normalise(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestNormalise_CurlyQuotes(t *testing.T) {
	got, _ := Normalise("‘starter’") // left/right single quotes
	if got != "'starter'" {
		t.Errorf("got %q", got)
	}
	got2, _ := Normalise("“fresh bread”") // left/right double quotes
	if got2 != `"fresh bread"` {
		t.Errorf("got %q", got2)
	}
}

func TestNormalise_UnicodeFractions(t *testing.T) {
	cases := []struct{ in, want string }{
		{"½ cup", "1/2 cup"},
		{"¼ tsp", "1/4 tsp"},
		{"¾ cup", "3/4 cup"},
		{"⅓ cup", "1/3 cup"},
		{"⅔ cup", "2/3 cup"},
	}
	for _, c := range cases {
		got, _ := Normalise(c.in)
		if got != c.want {
			t.Errorf("Normalise(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestNormalise_MixedNumbers(t *testing.T) {
	cases := []struct{ in, want string }{
		{"2 3/4 cups", "2.75 cups"},
		{"1 1/2 tsp", "1.5 tsp"},
		{"1 1/4 cup water", "1.25 cup water"},
	}
	for _, c := range cases {
		got, _ := Normalise(c.in)
		if got != c.want {
			t.Errorf("Normalise(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestNormalise_MixedNumbers_DoesNotAlterType00Flour(t *testing.T) {
	// "00" in "type 00 flour" must not be combined with anything
	got, _ := Normalise("500g type 00 flour")
	if got != "500g type 00 flour" {
		t.Errorf("type 00 flour was altered: got %q", got)
	}
}

func TestNormalise_AttributionLines(t *testing.T) {
	cases := []string{
		"Tested by Allrecipes Test Kitchen",
		"Reviewed by staff",
	}
	for _, line := range cases {
		got, _ := Normalise(line)
		if strings.TrimSpace(got) != "" {
			t.Errorf("attribution line not stripped: Normalise(%q) = %q", line, got)
		}
	}
}

func TestNormalise_CreditLinesBecomeAuthorMetadata(t *testing.T) {
	cases := map[string]string{
		"Submitted by Terri McCarrell":  "Author: Terri McCarrell",
		"submitted by: Terri McCarrell": "Author: Terri McCarrell",
		"Recipe by John":                "Author: John",
		"Recipe by: John Smith":         "Author: John Smith",
		"RECIPE BY John Smith":          "Author: John Smith",
		"Author: Emilie Raffa":          "Author: Emilie Raffa",
		"Author:Emilie Raffa":           "Author: Emilie Raffa",
	}
	for line, want := range cases {
		got, _ := Normalise("Bread\n" + line + "\nIngredients\n500 g flour")
		wantFull := "Bread\n" + want + "\nIngredients\n500 g flour"
		if got != wantFull {
			t.Errorf("Normalise(%q):\ngot:\n%s\nwant:\n%s", line, got, wantFull)
		}
	}
}

func TestNormalise_AuthorLabelJoinedWithNameOnNextLine(t *testing.T) {
	got, _ := Normalise("Bread\nAuthor:\nJane Doe\nIngredients\n500 g flour")
	want := "Bread\nAuthor: Jane Doe\nIngredients\n500 g flour"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestNormalise_CreditLineWithoutNameIsDropped(t *testing.T) {
	for _, line := range []string{"Recipe by", "Submitted by:", "Recipe by  "} {
		got, _ := Normalise("Bread\n" + line + "\nIngredients\n500 g flour")
		if got != "Bread\nIngredients\n500 g flour" {
			t.Errorf("Normalise(%q) kept a nameless credit:\n%s", line, got)
		}
	}
}

func TestNormalise_AuthorInInlineMetadataStillSplit(t *testing.T) {
	got, _ := Normalise("Author: Emilie Raffa Prep Time: 12 hours Cook Time: 50 minutes")
	want := "Author: Emilie Raffa\nPrep Time: 12 hours\nCook Time: 50 minutes"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestNormalise_SourceLines(t *testing.T) {
	cases := []string{
		"Find it online: https://www.theclevercarrot.com/recipe",
		"Source: The Joy of Cooking",
		"Originally published at breadblog.com",
		"https://example.com/recipe",
	}
	for _, line := range cases {
		got, _ := Normalise(line)
		if strings.TrimSpace(got) != "" {
			t.Errorf("source line not stripped: Normalise(%q) = %q", line, got)
		}
	}
}

func TestNormalise_ScalingArtifacts(t *testing.T) {
	got, _ := Normalise("Yield: 1 loaf 1x")
	if strings.Contains(got, "1x") {
		t.Errorf("scaling artifact not stripped: got %q", got)
	}
}

func TestNormalise_NutritionBlock(t *testing.T) {
	input := "Directions\nMix everything.\n\nNutrition Facts\nCalories 200\nProtein 5g\n\nNotes\nStore in fridge."
	got, _ := Normalise(input)
	if strings.Contains(got, "Calories") || strings.Contains(got, "Protein") {
		t.Errorf("nutrition block not stripped: got %q", got)
	}
	if !strings.Contains(got, "Mix everything") {
		t.Errorf("content before nutrition block was stripped: got %q", got)
	}
}

func TestNormalise_BrowserPrintArtifacts(t *testing.T) {
	input := "5/26/26, 1:40 PM Basic All Purpose Sourdough Sandwich Bread\nabout:blank 1/3\n500g flour\nabout:blank 2/3"
	got, _ := Normalise(input)
	if strings.Contains(got, "about:blank") {
		t.Errorf("about:blank not stripped: got %q", got)
	}
	if strings.Contains(got, "1:40 PM") {
		t.Errorf("browser header not stripped: got %q", got)
	}
	if !strings.Contains(got, "500g flour") {
		t.Errorf("real content was stripped: got %q", got)
	}
}

func TestNormalise_InlineMetadataExpansion(t *testing.T) {
	input := "Prep Time: 12 hours Cook Time: 50 minutes Yield: 1 loaf"
	got, _ := Normalise(input)
	lines := strings.Split(strings.TrimSpace(got), "\n")
	if len(lines) < 3 {
		t.Errorf("inline metadata not expanded into separate lines: got %d lines:\n%s", len(lines), got)
	}
}

func TestNormalise_InlineMetadataExpansion_SpaceBeforeColon(t *testing.T) {
	// Some recipe sites emit "Prep Time :10minutes" with a space before the colon.
	// expandInlineMetadata must still split these into separate lines.
	input := "Prep Time :10minutes minutesCook Time :22minutes minutesAdditional Time :10minutes minutes"
	got, _ := Normalise(input)
	lines := strings.Split(strings.TrimSpace(got), "\n")
	if len(lines) < 3 {
		t.Errorf("space-before-colon metadata not split: got %d line(s):\n%s", len(lines), got)
	}
	var hasPrepTime, hasCookTime, hasAdditional bool
	for _, l := range lines {
		lower := strings.ToLower(l)
		if strings.HasPrefix(lower, "prep time") {
			hasPrepTime = true
		}
		if strings.HasPrefix(lower, "cook time") {
			hasCookTime = true
		}
		if strings.HasPrefix(lower, "additional time") {
			hasAdditional = true
		}
	}
	if !hasPrepTime || !hasCookTime || !hasAdditional {
		t.Errorf("not all time fields split out; lines:\n%s", got)
	}
}

func TestNormalise_CollapseBlankLines(t *testing.T) {
	input := "line1\n\n\n\nline2"
	got, _ := Normalise(input)
	if strings.Contains(got, "\n\n\n") {
		t.Errorf("triple blank line not collapsed: got %q", got)
	}
}

func TestNormalise_DegreeSymbolPreserved(t *testing.T) {
	got, _ := Normalise("Bake at 220°C")
	if !strings.Contains(got, "°") {
		t.Errorf("degree symbol was stripped: got %q", got)
	}
}

func TestNormalise_RecipeCardUILines_Stripped(t *testing.T) {
	input := "200 g flour\nCook Mode\nPrevent your screen from going dark\n400 ml water"
	got, _ := Normalise(input)
	if strings.Contains(got, "Cook Mode") {
		t.Error("'Cook Mode' should be stripped")
	}
	if strings.Contains(got, "Prevent your screen") {
		t.Error("'Prevent your screen from going dark' should be stripped")
	}
	if !strings.Contains(got, "flour") || !strings.Contains(got, "water") {
		t.Error("surrounding content should be preserved")
	}
}

func TestNormalise_MetadataLabelJoinedWithValueOnNextLine(t *testing.T) {
	input := "Bread\nPrep Time:\n2 hours\nCook Time:\n2.5 hours\nServings:\n5\nIngredients\n500 g flour"
	got, _ := Normalise(input)
	want := "Bread\nPrep Time: 2 hours\nCook Time: 2.5 hours\nServings: 5\nIngredients\n500 g flour"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestNormalise_MetadataLabelWithoutColonJoinedWithValue(t *testing.T) {
	input := "Bread\nPrep Time\n20 mins\nCook Time\n1 hour 15 mins\nIngredients\n500 g flour"
	got, _ := Normalise(input)
	want := "Bread\nPrep Time: 20 mins\nCook Time: 1 hour 15 mins\nIngredients\n500 g flour"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestNormalise_MetadataLabelJoinedAcrossBlankLine(t *testing.T) {
	input := "Bread\nPrep Time:\n\n20 mins\nIngredients\n500 g flour"
	got, _ := Normalise(input)
	want := "Bread\nPrep Time: 20 mins\nIngredients\n500 g flour"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestNormalise_MetadataLabelsOnOneLineLeftAlone(t *testing.T) {
	input := "Bread\nPrep Time: 20 mins\nServings: 5\nIngredients\n500 g flour"
	got, _ := Normalise(input)
	if got != input {
		t.Errorf("same-line metadata changed:\n%s", got)
	}
}

func TestNormalise_DanglingMetadataLabelDropped(t *testing.T) {
	cases := map[string]string{
		"before section header": "Bread\nServings:\nIngredients\n500 g flour",
		"before another label":  "Bread\nPrep Time:\nCook Time: 20 mins\nIngredients\n500 g flour",
		"before a bare label":   "Bread\nPrep Time:\nCook Time:\n20 mins\nIngredients\n500 g flour",
		"at end of input":       "Bread\nIngredients\n500 g flour\nServings:",
		"before long text":      "Bread\nYield:\nThis recipe makes a rustic loaf with a crackly crust and a soft crumb inside.\nIngredients\n500 g flour",
	}
	for name, input := range cases {
		got, _ := Normalise(input)
		for _, line := range strings.Split(got, "\n") {
			trimmed := strings.TrimSpace(line)
			if strings.HasSuffix(trimmed, ":") {
				t.Errorf("%s: label with no value kept: %q\nfull output:\n%s", name, line, got)
			}
		}
		if !strings.Contains(got, "500 g flour") {
			t.Errorf("%s: ingredient lost:\n%s", name, got)
		}
	}
}

func TestNormalise_MetadataLabelDoesNotSwallowSectionHeader(t *testing.T) {
	input := "Bread\nServings:\nIngredients\n500 g flour"
	got, _ := Normalise(input)
	want := "Bread\nIngredients\n500 g flour"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestNormalise_InlineMetadata_ScalingArtifactRemovedBeforeSplitting(t *testing.T) {
	got, _ := Normalise("Prep Time: 10 mins Yield: 2x")
	if got != "Prep Time: 10 mins Yield:" {
		t.Errorf("got %q, want the line kept whole once the scaling artifact leaves only one metadata pair", got)
	}
}

func TestNormalise_InlineMetadata_ScalingArtifactElsewhereStillSplits(t *testing.T) {
	got, _ := Normalise("Prep Time: 10 mins Cook Time: 5 mins 2x")
	lines := strings.Split(got, "\n")
	if len(lines) != 2 || lines[0] != "Prep Time: 10 mins" || lines[1] != "Cook Time: 5 mins" {
		t.Errorf("got %q, want two split lines", got)
	}
}

func TestNormalise_TrailingAsteriskLeavesNoTrailingSpace(t *testing.T) {
	got, _ := Normalise("Simple Loaf\n500 g flour *\nBake it.")
	if strings.Contains(got, "flour \n") || strings.HasSuffix(strings.Split(got, "\n")[1], " ") {
		t.Errorf("trailing space left on line: %q", got)
	}
}
