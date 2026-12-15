package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"time"

	"cloud.google.com/go/firestore"

	"github.com/BreadBrand/breadmachine/models"
	"github.com/BreadBrand/breadmachine/utility"
)

const postsCollection = "Posts"

var reservedSlugs = map[string]struct{}{"drafts": {}, "new": {}}

func uniqueSlug(base string, isTaken func(string) (bool, error)) (string, error) {
	candidate := base
	for suffix := 2; ; suffix++ {
		if _, reserved := reservedSlugs[candidate]; !reserved {
			taken, err := isTaken(candidate)
			if err != nil {
				return "", err
			}
			if !taken {
				return candidate, nil
			}
		}
		candidate = fmt.Sprintf("%s-%d", base, suffix)
	}
}

func nonNilTags(tags []string) []string {
	if tags == nil {
		return []string{}
	}
	return tags
}

func toListItem(p models.Post) models.PostListItem {
	return models.PostListItem{
		ID:          p.ID,
		Slug:        p.Slug,
		Title:       p.Title,
		Summary:     p.Summary,
		Tags:        nonNilTags(p.Tags),
		Status:      p.Status,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
		PublishedAt: p.PublishedAt,
		Category:    p.Category,
	}
}

func publishedAtOrZero(p models.Post) time.Time {
	if p.PublishedAt == nil {
		return time.Time{}
	}
	return *p.PublishedAt
}

func sortByPublishedAtDesc(posts []models.Post) {
	sort.SliceStable(posts, func(i, j int) bool {
		return publishedAtOrZero(posts[i]).After(publishedAtOrZero(posts[j]))
	})
}

func sortByUpdatedAtDesc(posts []models.Post) {
	sort.SliceStable(posts, func(i, j int) bool {
		return posts[i].UpdatedAt.After(posts[j].UpdatedAt)
	})
}

func filterByCategory(posts []models.Post, category models.PostCategory) []models.Post {
	filtered := make([]models.Post, 0, len(posts))
	for _, post := range posts {
		if post.Category == category {
			filtered = append(filtered, post)
		}
	}
	return filtered
}

const maxPostRequestBytes = 1 << 20

func respondJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func slugTaken(ctx context.Context, slug string) (bool, error) {
	docs, err := client.Collection(postsCollection).
		WhereEntity(firestore.PropertyFilter{Path: "slug", Operator: "==", Value: slug}).
		Limit(1).
		Documents(ctx).
		GetAll()
	if err != nil {
		return false, err
	}
	return len(docs) > 0, nil
}

func fetchPostsByStatus(ctx context.Context, status models.PostStatus) ([]models.Post, error) {
	docs, err := client.Collection(postsCollection).
		WhereEntity(firestore.PropertyFilter{Path: "status", Operator: "==", Value: string(status)}).
		Documents(ctx).
		GetAll()
	if err != nil {
		return nil, err
	}
	posts := make([]models.Post, 0, len(docs))
	for _, doc := range docs {
		var post models.Post
		if err := doc.DataTo(&post); err != nil {
			return nil, err
		}
		post.ID = doc.Ref.ID
		post.Tags = nonNilTags(post.Tags)
		posts = append(posts, post)
	}
	return posts, nil
}

func applyPublication(ctx context.Context, post *models.Post, now time.Time) error {
	if post.Status != models.PostStatusPublished {
		return nil
	}
	if post.Slug == "" {
		slug, err := uniqueSlug(utility.Slugify(post.Title), func(candidate string) (bool, error) {
			return slugTaken(ctx, candidate)
		})
		if err != nil {
			return err
		}
		post.Slug = slug
	}
	if post.PublishedAt == nil {
		post.PublishedAt = &now
	}
	return nil
}

func decodePostRequest(w http.ResponseWriter, r *http.Request) (models.PostRequest, bool) {
	var req models.PostRequest
	r.Body = http.MaxBytesReader(w, r.Body, maxPostRequestBytes)
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_INPUT", "The request body is not valid JSON.")
		return req, false
	}
	normalized, err := req.Normalized()
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_POST", err.Error())
		return req, false
	}
	return normalized, true
}

func CreatePost(w http.ResponseWriter, r *http.Request) {
	uid, ok := authenticate(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Please sign in to write a post.")
		return
	}

	req, ok := decodePostRequest(w, r)
	if !ok {
		return
	}

	now := time.Now()
	docRef := client.Collection(postsCollection).NewDoc()
	post := models.Post{
		ID:        docRef.ID,
		Title:     req.Title,
		Summary:   req.Summary,
		Body:      req.Body,
		Tags:      req.Tags,
		Status:    req.Status,
		CreatedAt: now,
		UpdatedAt: now,
		UserID:    uid,
		Category:  req.Category,
	}
	if err := applyPublication(r.Context(), &post, now); err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to save the post.")
		return
	}
	if _, err := docRef.Set(r.Context(), post); err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to save the post.")
		return
	}
	respondJSON(w, http.StatusCreated, post)
}

func GetPosts(w http.ResponseWriter, r *http.Request) {
	var category models.PostCategory
	if raw := r.URL.Query().Get("category"); raw != "" {
		parsed, ok := models.ParsePostCategory(raw)
		if !ok {
			writeError(w, http.StatusBadRequest, "INVALID_CATEGORY", "category must be bread or tech.")
			return
		}
		category = parsed
	}

	posts, err := fetchPostsByStatus(r.Context(), models.PostStatusPublished)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load posts.")
		return
	}

	if category != "" {
		posts = filterByCategory(posts, category)
	}
	sortByPublishedAtDesc(posts)
	items := make([]models.PostListItem, 0, len(posts))
	for _, post := range posts {
		items = append(items, toListItem(post))
	}
	respondJSON(w, http.StatusOK, items)
}

func findPublishedPostBySlug(ctx context.Context, slug string) (models.Post, bool, error) {
	docs, err := client.Collection(postsCollection).
		WhereEntity(firestore.PropertyFilter{Path: "slug", Operator: "==", Value: slug}).
		Limit(1).
		Documents(ctx).
		GetAll()
	if err != nil {
		return models.Post{}, false, err
	}
	if len(docs) == 0 {
		return models.Post{}, false, nil
	}
	var post models.Post
	if err := docs[0].DataTo(&post); err != nil {
		return models.Post{}, false, err
	}
	if post.Status != models.PostStatusPublished {
		return models.Post{}, false, nil
	}
	post.ID = docs[0].Ref.ID
	post.Tags = nonNilTags(post.Tags)
	return post, true, nil
}

func GetPost(w http.ResponseWriter, r *http.Request) {
	post, found, err := findPublishedPostBySlug(r.Context(), r.PathValue("slug"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load the post.")
		return
	}
	if !found {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "Post not found.")
		return
	}
	respondJSON(w, http.StatusOK, post)
}

func GetDraftPosts(w http.ResponseWriter, r *http.Request) {
	uid, ok := authenticate(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Please sign in to see your drafts.")
		return
	}
	drafts, err := fetchPostsByStatus(r.Context(), models.PostStatusDraft)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load drafts.")
		return
	}
	own := make([]models.Post, 0, len(drafts))
	for _, draft := range drafts {
		if draft.UserID == uid {
			own = append(own, draft)
		}
	}
	sortByUpdatedAtDesc(own)
	respondJSON(w, http.StatusOK, own)
}

func loadOwnedPost(w http.ResponseWriter, r *http.Request, uid string) (*firestore.DocumentRef, models.Post, bool) {
	docRef := client.Collection(postsCollection).Doc(r.PathValue("id"))
	snap, err := docRef.Get(r.Context())
	if err != nil || !snap.Exists() {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "Post not found.")
		return nil, models.Post{}, false
	}
	var post models.Post
	if err := snap.DataTo(&post); err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Something went wrong.")
		return nil, models.Post{}, false
	}
	if post.UserID != uid {
		writeError(w, http.StatusForbidden, "FORBIDDEN", "You don't have permission to change this post.")
		return nil, models.Post{}, false
	}
	post.ID = snap.Ref.ID
	post.Tags = nonNilTags(post.Tags)
	return docRef, post, true
}

func UpdatePost(w http.ResponseWriter, r *http.Request) {
	uid, ok := authenticate(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Please sign in to edit a post.")
		return
	}
	docRef, post, ok := loadOwnedPost(w, r, uid)
	if !ok {
		return
	}
	req, ok := decodePostRequest(w, r)
	if !ok {
		return
	}

	now := time.Now()
	post.Title = req.Title
	post.Summary = req.Summary
	post.Body = req.Body
	post.Tags = req.Tags
	post.Status = req.Status
	post.UpdatedAt = now
	post.Category = req.Category
	if err := applyPublication(r.Context(), &post, now); err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to save the post.")
		return
	}
	if _, err := docRef.Set(r.Context(), post); err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to save the post.")
		return
	}
	respondJSON(w, http.StatusOK, post)
}

func DeletePost(w http.ResponseWriter, r *http.Request) {
	uid, ok := authenticate(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Please sign in to delete a post.")
		return
	}
	docRef, _, ok := loadOwnedPost(w, r, uid)
	if !ok {
		return
	}
	if _, err := docRef.Delete(r.Context()); err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to delete the post.")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
