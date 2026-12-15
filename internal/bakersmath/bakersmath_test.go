package bakersmath

import "testing"

func TestIsBaseIngredient_MatchesEveryKeywordCaseInsensitively(t *testing.T) {
	for _, name := range []string{"bread flour", "Whole Wheat FLOUR", "red lentils", "rolled oats", "riced cauliflower", "chickpea paste", "tapioca starch"} {
		if !IsBaseIngredient(name) {
			t.Errorf("%q should be a base ingredient", name)
		}
	}
}

func TestIsBaseIngredient_RejectsOtherIngredients(t *testing.T) {
	for _, name := range []string{"", "water", "salt", "butter", "sourdough starter"} {
		if IsBaseIngredient(name) {
			t.Errorf("%q should not be a base ingredient", name)
		}
	}
}

func TestRuleFor_AlwaysFlourPhasesIgnoreCase(t *testing.T) {
	for _, phase := range []string{"", "dough", "Dough", "FINAL DOUGH", "Starter Build", "levain", "starter", "pre-ferment", "scald", "tangzhong", "yudane"} {
		if got := RuleFor(phase); got != AlwaysFlour {
			t.Errorf("%q: want AlwaysFlour, got %v", phase, got)
		}
	}
}

func TestRuleFor_NeverFlourPhasesMatchAsWholeWord(t *testing.T) {
	for _, phase := range []string{"topping", "Streusel Topping", "Cream Filling", "sauce", "PESTO"} {
		if got := RuleFor(phase); got != NeverFlour {
			t.Errorf("%q: want NeverFlour, got %v", phase, got)
		}
	}
}

func TestRuleFor_PartialWordIsDecidedByContent(t *testing.T) {
	for _, phase := range []string{"toppings", "fillings", "saucepan", "Stiff Sweet Starter", "soak", "autolyse"} {
		if got := RuleFor(phase); got != ByContent {
			t.Errorf("%q: want ByContent, got %v", phase, got)
		}
	}
}
