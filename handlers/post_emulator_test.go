package handlers

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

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

func updatePost(token, id string, body any) *httptest.ResponseRecorder {
	req := postRequest(http.MethodPut, "/api/posts/"+id, token, body)
	req.SetPathValue("id", id)
	w := httptest.NewRecorder()
	UpdatePost(w, req)
	return w
}

func deletePost(token, id string) *httptest.ResponseRecorder {
	req := postRequest(http.MethodDelete, "/api/posts/"+id, token, nil)
	req.SetPathValue("id", id)
	w := httptest.NewRecorder()
	DeletePost(w, req)
	return w
}

func listDrafts(token string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	GetDraftPosts(w, postRequest(http.MethodGet, "/api/posts/drafts", token, nil))
	return w
}

func decodePost(t *testing.T, w *httptest.ResponseRecorder) models.Post {
	t.Helper()
	var post models.Post
	if err := json.NewDecoder(w.Body).Decode(&post); err != nil {
		t.Fatalf("decode post: %v", err)
	}
	return post
}

func TestUpdatePost_Emulator_RejectsOtherCallers(t *testing.T) {
	requireEmulators(t)
	owner := mintIDToken(t, "post-owner")
	otherOwner := mintIDToken(t, "post-other-owner")
	outsider := mintOutsiderIDToken(t, "post-outsider")
	post := writePost(t, owner, publishedRequest("Guarded "+uuid.NewString()))
	edit := publishedRequest("Hijacked")

	cases := []struct {
		name  string
		token string
		want  int
	}{
		{"anonymous", "", http.StatusUnauthorized},
		{"outsider", outsider, http.StatusUnauthorized},
		{"another owner", otherOwner, http.StatusForbidden},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := updatePost(tc.token, post.ID, edit).Code; got != tc.want {
				t.Fatalf("update: want %d, got %d", tc.want, got)
			}
			if got := deletePost(tc.token, post.ID).Code; got != tc.want {
				t.Fatalf("delete: want %d, got %d", tc.want, got)
			}
		})
	}
	if getPublicPost(post.Slug).Code != http.StatusOK {
		t.Fatalf("post should be untouched after rejected writes")
	}
}

func TestUpdatePost_Emulator_UnknownIDIs404(t *testing.T) {
	requireEmulators(t)
	token := mintIDToken(t, "post-owner")

	if got := updatePost(token, "missing-"+uuid.NewString(), publishedRequest("Ghost")).Code; got != http.StatusNotFound {
		t.Fatalf("update: want 404, got %d", got)
	}
	if got := deletePost(token, "missing-"+uuid.NewString()).Code; got != http.StatusNotFound {
		t.Fatalf("delete: want 404, got %d", got)
	}
}

func TestUpdatePost_Emulator_InvalidBodyIs400(t *testing.T) {
	requireEmulators(t)
	token := mintIDToken(t, "post-owner")
	post := writePost(t, token, publishedRequest("Validate "+uuid.NewString()))

	if got := updatePost(token, post.ID, models.PostRequest{Title: "", Status: models.PostStatusDraft}).Code; got != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", got)
	}
}

func TestUpdatePost_Emulator_KeepsSlugAndPublishedAtWhenTitleChanges(t *testing.T) {
	requireEmulators(t)
	token := mintIDToken(t, "post-owner")
	original := writePost(t, token, publishedRequest("Original "+uuid.NewString()))

	w := updatePost(token, original.ID, publishedRequest("Renamed "+uuid.NewString()))
	if w.Code != http.StatusOK {
		t.Fatalf("update: want 200, got %d: %s", w.Code, w.Body.String())
	}
	updated := decodePost(t, w)

	if updated.Slug != original.Slug {
		t.Errorf("slug changed from %q to %q", original.Slug, updated.Slug)
	}
	if !updated.PublishedAt.Truncate(time.Millisecond).Equal(original.PublishedAt.Truncate(time.Millisecond)) {
		t.Errorf("publishedAt changed from %v to %v", original.PublishedAt, updated.PublishedAt)
	}
	if updated.UserID != original.UserID || updated.ID != original.ID {
		t.Errorf("id or userId changed: %+v", updated)
	}
	if !strings.HasPrefix(updated.Title, "Renamed ") {
		t.Errorf("title = %q", updated.Title)
	}
}

func TestUpdatePost_Emulator_PublishingADraftAssignsSlugAndPublishedAt(t *testing.T) {
	requireEmulators(t)
	token := mintIDToken(t, "post-owner")
	title := "Later published " + uuid.NewString()
	draft := writePost(t, token, models.PostRequest{Title: title, Status: models.PostStatusDraft})

	w := updatePost(token, draft.ID, publishedRequest(title))
	if w.Code != http.StatusOK {
		t.Fatalf("update: want 200, got %d: %s", w.Code, w.Body.String())
	}
	published := decodePost(t, w)

	if published.Slug != utility.Slugify(title) || published.PublishedAt == nil {
		t.Errorf("want slug %q and a publishedAt, got %+v", utility.Slugify(title), published)
	}
	if getPublicPost(published.Slug).Code != http.StatusOK {
		t.Errorf("published post should be readable by slug")
	}
}

func TestUpdatePost_Emulator_UnpublishedPostIsHiddenAndRepublishesUnderSameSlug(t *testing.T) {
	requireEmulators(t)
	token := mintIDToken(t, "post-owner")
	title := "Pulled back " + uuid.NewString()
	original := writePost(t, token, publishedRequest(title))

	draftEdit := publishedRequest(title)
	draftEdit.Status = models.PostStatusDraft
	if got := updatePost(token, original.ID, draftEdit).Code; got != http.StatusOK {
		t.Fatalf("unpublish: want 200, got %d", got)
	}
	if got := getPublicPost(original.Slug).Code; got != http.StatusNotFound {
		t.Errorf("unpublished post by slug: want 404, got %d", got)
	}
	if _, listed := listedPosts(t)[original.ID]; listed {
		t.Errorf("unpublished post leaked into the public list")
	}

	w := updatePost(token, original.ID, publishedRequest(title))
	if w.Code != http.StatusOK {
		t.Fatalf("republish: want 200, got %d", w.Code)
	}
	republished := decodePost(t, w)
	if republished.Slug != original.Slug {
		t.Errorf("slug changed on republish: %q to %q", original.Slug, republished.Slug)
	}
	if !republished.PublishedAt.Truncate(time.Millisecond).Equal(original.PublishedAt.Truncate(time.Millisecond)) {
		t.Errorf("publishedAt changed on republish: %v to %v", original.PublishedAt, republished.PublishedAt)
	}
	if getPublicPost(original.Slug).Code != http.StatusOK {
		t.Errorf("republished post should be readable again")
	}
}

func TestDeletePost_Emulator_OwnerCanDelete(t *testing.T) {
	requireEmulators(t)
	token := mintIDToken(t, "post-owner")
	post := writePost(t, token, publishedRequest("Short lived "+uuid.NewString()))

	if got := deletePost(token, post.ID).Code; got != http.StatusNoContent {
		t.Fatalf("want 204, got %d", got)
	}
	if got := getPublicPost(post.Slug).Code; got != http.StatusNotFound {
		t.Errorf("deleted post by slug: want 404, got %d", got)
	}
}

func TestGetDraftPosts_Emulator_RejectsNonOwners(t *testing.T) {
	requireEmulators(t)
	tokens := map[string]string{
		"anonymous": "",
		"outsider":  mintOutsiderIDToken(t, "post-outsider"),
	}
	for name, token := range tokens {
		t.Run(name, func(t *testing.T) {
			if got := listDrafts(token).Code; got != http.StatusUnauthorized {
				t.Fatalf("want 401, got %d", got)
			}
		})
	}
}

func TestGetDraftPosts_Emulator_OwnerSeesDraftsWithBodiesButNotPublished(t *testing.T) {
	requireEmulators(t)
	token := mintIDToken(t, "post-owner")
	draft := writePost(t, token, models.PostRequest{
		Title: "Visible draft " + uuid.NewString(), Body: "draft body", Status: models.PostStatusDraft,
	})
	published := writePost(t, token, publishedRequest("Not a draft "+uuid.NewString()))

	w := listDrafts(token)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	var drafts []models.Post
	if err := json.NewDecoder(w.Body).Decode(&drafts); err != nil {
		t.Fatalf("decode drafts: %v", err)
	}

	foundDraft := false
	for _, d := range drafts {
		if d.ID == published.ID {
			t.Errorf("published post appeared in the drafts list")
		}
		if d.ID == draft.ID {
			foundDraft = true
			if d.Body != "draft body" {
				t.Errorf("draft body = %q", d.Body)
			}
		}
	}
	if !foundDraft {
		t.Errorf("owner's draft missing from the drafts list")
	}
}
