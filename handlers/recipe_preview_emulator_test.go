package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"cloud.google.com/go/firestore"
	"github.com/BreadBrand/breadmachine/models"
	"github.com/google/uuid"
)

func getRecipePreview(id string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/api/preview/recipes/"+id, nil)
	req.SetPathValue("id", id)
	w := httptest.NewRecorder()
	GetRecipePreview(w, req)
	return w
}

func TestEmulator_RecipePreview_SavedRecipeRenders(t *testing.T) {
	requireEmulators(t)
	title := "Preview Loaf " + uuid.NewString()
	id := seedRecipe(t, models.Recipe{Title: title, Description: "A crusty loaf."})

	w := getRecipePreview(id)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
	}
	if got := w.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/html") {
		t.Errorf("content type = %q, want text/html", got)
	}
	cacheControl := w.Header().Get("Cache-Control")
	if !strings.Contains(cacheControl, "private") || strings.Contains(cacheControl, "public") {
		t.Errorf("Cache-Control = %q, want a private directive", cacheControl)
	}
	body := w.Body.String()
	for _, want := range []string{
		"<title>" + title + " · The Bread Machine</title>",
		`<meta property="og:description" content="A crusty loaf.">`,
		`<meta property="og:url" content="https://bread-machine.dev/tab/recipes/` + id + `">`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("preview is missing %q\n%s", want, body)
		}
	}
}

func TestEmulator_RecipePreview_UnknownIDIs404(t *testing.T) {
	requireEmulators(t)

	w := getRecipePreview("missing-" + uuid.NewString())

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `<meta name="robots" content="noindex">`) {
		t.Errorf("404 preview should be noindex\n%s", w.Body.String())
	}
}

func TestEmulator_RecipePreview_FirestoreFailureIs500(t *testing.T) {
	requireEmulators(t)
	broken, err := firestore.NewClient(context.Background(), "demo-breadmachine")
	if err != nil {
		t.Fatalf("failed to create firestore client: %v", err)
	}
	broken.Close()
	original := client
	client = broken
	t.Cleanup(func() { client = original })

	w := getRecipePreview("any-id")

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d: %s", w.Code, w.Body.String())
	}
}
