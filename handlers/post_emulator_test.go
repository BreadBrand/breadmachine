package handlers

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/BreadBrand/breadmachine/models"
	"github.com/BreadBrand/breadmachine/utility"
	"github.com/google/uuid"
)

func postRequest(method, path, token string, body any) *http.Request {
	var reader io.Reader
	if body != nil {
		raw, _ := json.Marshal(body)
		reader = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, reader)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return req
}

func publishedRequest(title string) models.PostRequest {
	return models.PostRequest{
		Title:   title,
		Summary: "A summary.",
		Body:    "Some **body**.",
		Tags:    []string{"go"},
		Status:  models.PostStatusPublished,
	}
}

func writePost(t *testing.T, token string, body models.PostRequest) models.Post {
	t.Helper()
	w := httptest.NewRecorder()
	CreatePost(w, postRequest(http.MethodPost, "/api/posts", token, body))
	if w.Code != http.StatusCreated {
		t.Fatalf("create post: want 201, got %d: %s", w.Code, w.Body.String())
	}
	var post models.Post
	if err := json.NewDecoder(w.Body).Decode(&post); err != nil {
		t.Fatalf("decode created post: %v", err)
	}
	return post
}

func getPublicPost(slug string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/api/posts/"+slug, nil)
	req.SetPathValue("slug", slug)
	w := httptest.NewRecorder()
	GetPost(w, req)
	return w
}

func listedPosts(t *testing.T) map[string]map[string]any {
	t.Helper()
	w := httptest.NewRecorder()
	GetPosts(w, httptest.NewRequest(http.MethodGet, "/api/posts", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("list posts: want 200, got %d", w.Code)
	}
	var items []map[string]any
	if err := json.NewDecoder(w.Body).Decode(&items); err != nil {
		t.Fatalf("decode post list: %v", err)
	}
	byID := make(map[string]map[string]any, len(items))
	for _, item := range items {
		id, _ := item["id"].(string)
		byID[id] = item
	}
	return byID
}

func TestCreatePost_Emulator_RejectsNonOwners(t *testing.T) {
	requireEmulators(t)
	tokens := map[string]string{
		"anonymous": "",
		"outsider":  mintOutsiderIDToken(t, "post-outsider"),
	}
	for name, token := range tokens {
		t.Run(name, func(t *testing.T) {
			w := httptest.NewRecorder()
			CreatePost(w, postRequest(http.MethodPost, "/api/posts", token, publishedRequest("Nope "+uuid.NewString())))
			if w.Code != http.StatusUnauthorized {
				t.Fatalf("want 401, got %d", w.Code)
			}
		})
	}
}

func TestCreatePost_Emulator_ValidationErrors(t *testing.T) {
	requireEmulators(t)
	token := mintIDToken(t, "post-owner")

	cases := map[string]any{
		"published without summary": models.PostRequest{Title: "No summary", Body: "x", Status: models.PostStatusPublished},
		"unknown status":            models.PostRequest{Title: "Odd status", Status: "archived"},
		"missing title":             models.PostRequest{Status: models.PostStatusDraft},
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			w := httptest.NewRecorder()
			CreatePost(w, postRequest(http.MethodPost, "/api/posts", token, body))
			if w.Code != http.StatusBadRequest {
				t.Fatalf("want 400, got %d: %s", w.Code, w.Body.String())
			}
		})
	}

	t.Run("invalid json", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/posts", bytes.NewReader([]byte("not json")))
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		CreatePost(w, req)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("want 400, got %d", w.Code)
		}
	})
}

func TestCreatePost_Emulator_DraftHasNoSlugAndIsNotPublic(t *testing.T) {
	requireEmulators(t)
	token := mintIDToken(t, "post-owner")

	draft := writePost(t, token, models.PostRequest{Title: "Draft only " + uuid.NewString(), Status: models.PostStatusDraft})

	if draft.Slug != "" || draft.PublishedAt != nil {
		t.Errorf("draft should have no slug or publishedAt, got slug=%q publishedAt=%v", draft.Slug, draft.PublishedAt)
	}
	if _, listed := listedPosts(t)[draft.ID]; listed {
		t.Errorf("draft %s leaked into the public list", draft.ID)
	}
}

func TestCreatePost_Emulator_PublishedGetsSlugAndListsWithoutBody(t *testing.T) {
	requireEmulators(t)
	token := mintIDToken(t, "post-owner")
	title := "Published " + uuid.NewString()

	post := writePost(t, token, publishedRequest(title))

	if post.Slug != utility.Slugify(title) {
		t.Errorf("slug = %q, want %q", post.Slug, utility.Slugify(title))
	}
	if post.PublishedAt == nil || post.UserID == "" {
		t.Errorf("publishedAt and userId should be set: %+v", post)
	}

	item, listed := listedPosts(t)[post.ID]
	if !listed {
		t.Fatalf("published post %s missing from the public list", post.ID)
	}
	if _, hasBody := item["body"]; hasBody {
		t.Errorf("list item should not include the body")
	}
	if _, isArray := item["tags"].([]any); !isArray {
		t.Errorf("tags should be a JSON array, got %#v", item["tags"])
	}

	w := getPublicPost(post.Slug)
	if w.Code != http.StatusOK {
		t.Fatalf("get by slug: want 200, got %d", w.Code)
	}
	var full models.Post
	if err := json.NewDecoder(w.Body).Decode(&full); err != nil {
		t.Fatalf("decode post: %v", err)
	}
	if full.Body != "Some **body**." {
		t.Errorf("body = %q", full.Body)
	}
}

func TestCreatePost_Emulator_SlugCollisionAddsSuffix(t *testing.T) {
	requireEmulators(t)
	token := mintIDToken(t, "post-owner")
	title := "Collision " + uuid.NewString()

	first := writePost(t, token, publishedRequest(title))
	second := writePost(t, token, publishedRequest(title))

	if second.Slug != first.Slug+"-2" {
		t.Errorf("second slug = %q, want %q", second.Slug, first.Slug+"-2")
	}
}

func TestCreatePost_Emulator_ReservedSlugIsSkipped(t *testing.T) {
	requireEmulators(t)
	token := mintIDToken(t, "post-owner")

	post := writePost(t, token, publishedRequest("Drafts"))

	if post.Slug == "drafts" || !strings.HasPrefix(post.Slug, "drafts-") {
		t.Errorf("slug = %q, want drafts-<n>", post.Slug)
	}
}

func TestCreatePost_Emulator_UnsluggableTitleFallsBackToPost(t *testing.T) {
	requireEmulators(t)
	token := mintIDToken(t, "post-owner")

	post := writePost(t, token, publishedRequest("日本語のタイトル"))

	if !strings.HasPrefix(post.Slug, "post") {
		t.Errorf("slug = %q, want post or post-<n>", post.Slug)
	}
}

func TestGetPost_Emulator_UnknownSlugIs404(t *testing.T) {
	requireEmulators(t)

	w := getPublicPost("no-such-post-" + uuid.NewString())

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d", w.Code)
	}
}
