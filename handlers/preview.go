package handlers

import (
	"bytes"
	"context"
	"html/template"
	"net/http"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/BreadBrand/breadmachine/models"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	siteURL              = "https://bread-machine.dev"
	siteName             = "The Bread Machine"
	siteDescription      = "Convert dry-yeast bread recipes to sourdough, scale by baker's percentage, and manage bake-day scheduling."
	blogIndexDescription = "Posts about baking bread and building software."
	previewImageURL      = siteURL + "/images/og-image.jpg"
	previewImageAlt      = "A rustic loaf of bread on a wooden board with a knife"
	publicCacheControl   = "public, max-age=300"
	privateCacheControl  = "private, max-age=300"
	// Recipe descriptions are often long pasted intros; link cards show about
	// this many characters before cutting them off themselves.
	maxPreviewDescription = 160
	notFoundPreviewBody   = `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Not found</title><meta name="robots" content="noindex"></head><body><h1>Not found</h1></body></html>`
)

type previewPage struct {
	Title        string
	Description  string
	CanonicalURL string
	OGType       string
	Section      string
	SiteName     string
	ImageURL     string
	ImageAlt     string
}

var previewTemplate = template.Must(template.New("preview").Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>{{.Title}} · {{.SiteName}}</title>
<meta name="description" content="{{.Description}}">
<link rel="canonical" href="{{.CanonicalURL}}">
<meta property="og:type" content="{{.OGType}}">
<meta property="og:site_name" content="{{.SiteName}}">
<meta property="og:title" content="{{.Title}}">
<meta property="og:description" content="{{.Description}}">
<meta property="og:url" content="{{.CanonicalURL}}">
<meta property="og:image" content="{{.ImageURL}}">
<meta property="og:image:width" content="1200">
<meta property="og:image:height" content="630">
<meta property="og:image:alt" content="{{.ImageAlt}}">
{{if .Section}}<meta property="article:section" content="{{.Section}}">
{{end}}<meta name="twitter:card" content="summary_large_image">
</head>
<body>
<h1>{{.Title}}</h1>
<p>{{.Description}}</p>
</body>
</html>
`))

func renderPreview(page previewPage) ([]byte, error) {
	page.SiteName = siteName
	page.ImageURL = previewImageURL
	page.ImageAlt = previewImageAlt
	var buf bytes.Buffer
	if err := previewTemplate.Execute(&buf, page); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func renderPostPreview(post models.Post) ([]byte, error) {
	description := post.Summary
	if description == "" {
		description = siteDescription
	}
	return renderPreview(previewPage{
		Title:        post.Title,
		Description:  description,
		CanonicalURL: siteURL + "/blog/" + url.PathEscape(post.Slug),
		OGType:       "article",
		Section:      string(post.Category),
	})
}

// summarizeDescription collapses whitespace and shortens text to at most max
// characters, cutting at a word boundary and adding an ellipsis.
func summarizeDescription(text string, max int) string {
	text = strings.Join(strings.Fields(text), " ")
	if utf8.RuneCountInString(text) <= max {
		return text
	}
	runes := []rune(text)
	cut := string(runes[:max-1])
	if i := strings.LastIndex(cut, " "); i > 0 {
		cut = cut[:i]
	}
	return strings.TrimRight(cut, " ,;:.-–—") + "…"
}

// renderRecipePreview builds the link-preview page for a recipe. id is the
// Firestore document id from the URL, which is what the shared link uses.
func renderRecipePreview(id string, recipe models.Recipe) ([]byte, error) {
	title := strings.TrimSpace(recipe.Title)
	if title == "" {
		title = "Recipe"
	}
	description := summarizeDescription(recipe.Description, maxPreviewDescription)
	if description == "" {
		description = siteDescription
	}
	return renderPreview(previewPage{
		Title:        title,
		Description:  description,
		CanonicalURL: siteURL + "/tab/recipes/" + url.PathEscape(id),
		OGType:       "article",
	})
}

func renderBlogIndexPreview() ([]byte, error) {
	return renderPreview(previewPage{
		Title:        "Blog",
		Description:  blogIndexDescription,
		CanonicalURL: siteURL + "/blog",
		OGType:       "website",
	})
}

func writePreview(w http.ResponseWriter, status int, body []byte) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if status == http.StatusOK {
		w.Header().Set("Cache-Control", privateCacheControl)
	}
	w.WriteHeader(status)
	w.Write(body)
}

func GetPostPreview(w http.ResponseWriter, r *http.Request) {
	post, found, err := findPublishedPostBySlug(r.Context(), r.PathValue("slug"))
	if err != nil {
		http.Error(w, "Failed to load the post.", http.StatusInternalServerError)
		return
	}
	if !found {
		writePreview(w, http.StatusNotFound, []byte(notFoundPreviewBody))
		return
	}
	body, err := renderPostPreview(post)
	if err != nil {
		http.Error(w, "Failed to render the preview.", http.StatusInternalServerError)
		return
	}
	writePreview(w, http.StatusOK, body)
}

func GetBlogIndexPreview(w http.ResponseWriter, r *http.Request) {
	body, err := renderBlogIndexPreview()
	if err != nil {
		http.Error(w, "Failed to render the preview.", http.StatusInternalServerError)
		return
	}
	writePreview(w, http.StatusOK, body)
}

// findRecipeByID returns found=false for a missing document, and an error only
// for a real failure, so the preview can tell a 404 from a 500.
func findRecipeByID(ctx context.Context, id string) (models.Recipe, bool, error) {
	docSnap, err := client.Collection("Recipes").Doc(id).Get(ctx)
	if status.Code(err) == codes.NotFound {
		return models.Recipe{}, false, nil
	}
	if err != nil {
		return models.Recipe{}, false, err
	}
	var recipe models.Recipe
	if err := docSnap.DataTo(&recipe); err != nil {
		return models.Recipe{}, false, err
	}
	return recipe, true, nil
}

func GetRecipePreview(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	recipe, found, err := findRecipeByID(r.Context(), id)
	if err != nil {
		http.Error(w, "Failed to load the recipe.", http.StatusInternalServerError)
		return
	}
	if !found {
		writePreview(w, http.StatusNotFound, []byte(notFoundPreviewBody))
		return
	}
	body, err := renderRecipePreview(id, recipe)
	if err != nil {
		http.Error(w, "Failed to render the preview.", http.StatusInternalServerError)
		return
	}
	writePreview(w, http.StatusOK, body)
}
