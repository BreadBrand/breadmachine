package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/BreadBrand/breadmachine/models"
)

func renderedPostPreview(t *testing.T, post models.Post) string {
	t.Helper()
	out, err := renderPostPreview(post)
	if err != nil {
		t.Fatalf("renderPostPreview: %v", err)
	}
	return string(out)
}

func TestRenderPostPreview_CarriesPostFields(t *testing.T) {
	post := models.Post{
		Slug:     "my-loaf",
		Title:    "My Loaf",
		Summary:  "A good loaf.",
		Category: models.PostCategoryBread,
	}
	out := renderedPostPreview(t, post)

	for _, want := range []string{
		"<title>My Loaf · The Bread Machine</title>",
		`<meta name="description" content="A good loaf.">`,
		`<link rel="canonical" href="https://bread-machine.dev/blog/my-loaf">`,
		`<meta property="og:type" content="article">`,
		`<meta property="og:title" content="My Loaf">`,
		`<meta property="og:description" content="A good loaf.">`,
		`<meta property="og:url" content="https://bread-machine.dev/blog/my-loaf">`,
		`<meta property="og:image" content="https://bread-machine.dev/images/og-image.jpg">`,
		`<meta property="og:image:width" content="1200">`,
		`<meta property="og:image:height" content="630">`,
		`<meta property="article:section" content="bread">`,
		`<meta name="twitter:card" content="summary_large_image">`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("preview is missing %q\n%s", want, out)
		}
	}
}

func TestRenderPostPreview_EscapesHostileText(t *testing.T) {
	post := models.Post{
		Slug:     "x",
		Title:    `</title><script>alert(1)</script> & "quoted"`,
		Summary:  `" onload="alert(2)`,
		Category: models.PostCategoryTech,
	}
	out := renderedPostPreview(t, post)

	if strings.Contains(out, "<script>") {
		t.Errorf("preview contains an unescaped script tag\n%s", out)
	}
	if strings.Contains(out, `" onload="`) {
		t.Errorf("preview lets the summary break out of an attribute\n%s", out)
	}
	if got := strings.Count(out, "</title>"); got != 1 {
		t.Errorf("preview has %d closing title tags, want 1\n%s", got, out)
	}
}

func TestRenderPostPreview_FallsBackWhenSparse(t *testing.T) {
	out := renderedPostPreview(t, models.Post{Slug: "bare", Title: "Bare"})

	if !strings.Contains(out, "Convert dry-yeast bread recipes to sourdough") {
		t.Errorf("empty summary did not fall back to the site description\n%s", out)
	}
	if strings.Contains(out, "article:section") {
		t.Errorf("empty category should not emit article:section\n%s", out)
	}
}

func TestRenderPostPreview_EscapesUnusualSlug(t *testing.T) {
	out := renderedPostPreview(t, models.Post{Slug: "a b/c", Title: "T"})

	if !strings.Contains(out, "https://bread-machine.dev/blog/a%20b%2Fc") {
		t.Errorf("slug was not path-escaped in the canonical URL\n%s", out)
	}
}

func TestRenderBlogIndexPreview(t *testing.T) {
	out, err := renderBlogIndexPreview()
	if err != nil {
		t.Fatalf("renderBlogIndexPreview: %v", err)
	}
	body := string(out)

	for _, want := range []string{
		"<title>Blog · The Bread Machine</title>",
		`<link rel="canonical" href="https://bread-machine.dev/blog">`,
		`<meta property="og:type" content="website">`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("index preview is missing %q\n%s", want, body)
		}
	}
	if strings.Contains(body, "article:section") {
		t.Errorf("index preview should not emit article:section\n%s", body)
	}
}

func TestGetBlogIndexPreview_IsNotPubliclyCacheable(t *testing.T) {
	w := httptest.NewRecorder()
	GetBlogIndexPreview(w, httptest.NewRequest(http.MethodGet, "/api/preview/blog", nil))

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	cacheControl := w.Header().Get("Cache-Control")
	if !strings.Contains(cacheControl, "private") || strings.Contains(cacheControl, "public") {
		t.Errorf("Cache-Control = %q, want a private directive so shared caches never store the bot page", cacheControl)
	}
}

func renderedRecipePreview(t *testing.T, id string, recipe models.Recipe) string {
	t.Helper()
	out, err := renderRecipePreview(id, recipe)
	if err != nil {
		t.Fatalf("renderRecipePreview: %v", err)
	}
	return string(out)
}

func TestRenderRecipePreview_CarriesRecipeFields(t *testing.T) {
	out := renderedRecipePreview(t, "abc123", models.Recipe{
		Title:       "Simple Sourdough Ciabatta Bread",
		Description: "Made with four ingredients.",
	})

	for _, want := range []string{
		"<title>Simple Sourdough Ciabatta Bread · The Bread Machine</title>",
		`<meta name="description" content="Made with four ingredients.">`,
		`<link rel="canonical" href="https://bread-machine.dev/tab/recipes/abc123">`,
		`<meta property="og:type" content="article">`,
		`<meta property="og:title" content="Simple Sourdough Ciabatta Bread">`,
		`<meta property="og:description" content="Made with four ingredients.">`,
		`<meta property="og:url" content="https://bread-machine.dev/tab/recipes/abc123">`,
		`<meta property="og:image" content="https://bread-machine.dev/images/og-image.jpg">`,
		`<meta name="twitter:card" content="summary_large_image">`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("preview is missing %q\n%s", want, out)
		}
	}
	if strings.Contains(out, "article:section") {
		t.Errorf("recipe preview should not emit article:section\n%s", out)
	}
}

func TestRenderRecipePreview_ShortensLongDescriptions(t *testing.T) {
	long := strings.Repeat("Fluffy, bubbly and chewy naan. ", 20)
	out := renderedRecipePreview(t, "naan", models.Recipe{Title: "Naan", Description: long})

	want := `<meta property="og:description" content="` + summarizeDescription(long, maxPreviewDescriptionRunes) + `">`
	if !strings.Contains(out, want) {
		t.Errorf("description was not shortened\n%s", out)
	}
}

func TestRenderRecipePreview_FallsBackWhenSparse(t *testing.T) {
	out := renderedRecipePreview(t, "bare", models.Recipe{Title: "  ", Description: " \n "})

	if !strings.Contains(out, "<title>Recipe · The Bread Machine</title>") {
		t.Errorf("blank title did not fall back to Recipe\n%s", out)
	}
	if !strings.Contains(out, "Convert dry-yeast bread recipes to sourdough") {
		t.Errorf("blank description did not fall back to the site description\n%s", out)
	}
}

func TestRenderRecipePreview_EscapesHostileTextAndID(t *testing.T) {
	out := renderedRecipePreview(t, "a b/c", models.Recipe{
		Title:       `</title><script>alert(1)</script>`,
		Description: `" onload="alert(2)`,
	})

	if strings.Contains(out, "<script>") {
		t.Errorf("preview contains an unescaped script tag\n%s", out)
	}
	if strings.Contains(out, `" onload="`) {
		t.Errorf("preview lets the description break out of an attribute\n%s", out)
	}
	if !strings.Contains(out, "https://bread-machine.dev/tab/recipes/a%20b%2Fc") {
		t.Errorf("id was not path-escaped in the canonical URL\n%s", out)
	}
}

func TestSummarizeDescription(t *testing.T) {
	tests := []struct {
		name, in, want string
		max            int
	}{
		{"short text is kept", "A good loaf.", "A good loaf.", 160},
		{"whitespace is collapsed", "  A good\n\n loaf.  ", "A good loaf.", 160},
		{"empty stays empty", "   ", "", 160},
		{"exactly max is kept", "abcde", "abcde", 5},
		{"cuts at a word boundary", "one two three four", "one two…", 12},
		{"drops trailing punctuation before the ellipsis", "one two, three four", "one two…", 12},
		{"cuts a single long word", "abcdefghij", "abcd…", 5},
		{"counts runes, not bytes", "crème brûlée tart", "crème…", 8},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := summarizeDescription(tt.in, tt.max)
			if got != tt.want {
				t.Errorf("summarizeDescription(%q, %d) = %q, want %q", tt.in, tt.max, got, tt.want)
			}
			if n := utf8.RuneCountInString(got); n > tt.max {
				t.Errorf("result has %d runes, over the max of %d", n, tt.max)
			}
		})
	}
}
