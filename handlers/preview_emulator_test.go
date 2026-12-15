package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/BreadBrand/breadmachine/models"
	"github.com/BreadBrand/breadmachine/utility"
	"github.com/google/uuid"
)

func getPreview(slug string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/api/preview/blog/"+slug, nil)
	req.SetPathValue("slug", slug)
	w := httptest.NewRecorder()
	GetPostPreview(w, req)
	return w
}

func unpublish(t *testing.T, token string, post models.Post) {
	t.Helper()
	body := publishedRequest(post.Title)
	body.Status = models.PostStatusDraft
	req := postRequest(http.MethodPut, "/api/posts/"+post.ID, token, body)
	req.SetPathValue("id", post.ID)
	w := httptest.NewRecorder()
	UpdatePost(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("unpublish: want 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestEmulator_PostPreview_PublishedPostRenders(t *testing.T) {
	requireEmulators(t)
	token := mintIDToken(t, "emulator-owner")
	post := writePost(t, token, publishedRequest("Preview "+uuid.NewString()))

	w := getPreview(post.Slug)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
	}
	if got := w.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/html") {
		t.Errorf("content type = %q, want text/html", got)
	}
	if !strings.Contains(w.Body.String(), "<title>"+post.Title+" · The Bread Machine</title>") {
		t.Errorf("preview is missing the post title\n%s", w.Body.String())
	}
}

func TestEmulator_PostPreview_NeverRendersDraftsOrUnpublishedPosts(t *testing.T) {
	requireEmulators(t)
	token := mintIDToken(t, "emulator-owner")

	draftRequest := publishedRequest("Draft " + uuid.NewString())
	draftRequest.Status = models.PostStatusDraft
	draft := writePost(t, token, draftRequest)
	if w := getPreview(utility.Slugify(draft.Title)); w.Code != http.StatusNotFound {
		t.Errorf("draft preview: want 404, got %d", w.Code)
	}

	published := writePost(t, token, publishedRequest("Pulled "+uuid.NewString()))
	unpublish(t, token, published)
	w := getPreview(published.Slug)
	if w.Code != http.StatusNotFound {
		t.Errorf("unpublished preview: want 404, got %d", w.Code)
	}
	if strings.Contains(w.Body.String(), published.Title) {
		t.Errorf("404 body leaks the post title\n%s", w.Body.String())
	}
}

func TestEmulator_PostPreview_UnknownAndReservedSlugsReturn404(t *testing.T) {
	requireEmulators(t)

	for _, slug := range []string{"does-not-exist-" + uuid.NewString(), "new", "drafts"} {
		if w := getPreview(slug); w.Code != http.StatusNotFound {
			t.Errorf("slug %q: want 404, got %d", slug, w.Code)
		}
	}
}

func TestEmulator_Sitemap_ListsOnlyPublishedPosts(t *testing.T) {
	requireEmulators(t)
	token := mintIDToken(t, "emulator-owner")
	listed := writePost(t, token, publishedRequest("Listed "+uuid.NewString()))
	pulled := writePost(t, token, publishedRequest("Pulled "+uuid.NewString()))
	unpublish(t, token, pulled)

	w := httptest.NewRecorder()
	GetSitemap(w, httptest.NewRequest(http.MethodGet, "/sitemap.xml", nil))

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
	}
	if got := w.Header().Get("Content-Type"); !strings.HasPrefix(got, "application/xml") {
		t.Errorf("content type = %q, want application/xml", got)
	}
	body := w.Body.String()
	if !strings.Contains(body, "/blog/"+listed.Slug+"<") {
		t.Errorf("sitemap is missing the published post %s", listed.Slug)
	}
	if strings.Contains(body, pulled.Slug) {
		t.Errorf("sitemap lists the unpublished post %s", pulled.Slug)
	}
}
