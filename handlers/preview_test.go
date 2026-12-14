package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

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
