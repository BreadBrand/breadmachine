package handlers

import (
	"errors"
	"testing"
	"time"

	"github.com/BreadBrand/breadmachine/models"
)

func takenSet(slugs ...string) func(string) (bool, error) {
	taken := make(map[string]struct{}, len(slugs))
	for _, slug := range slugs {
		taken[slug] = struct{}{}
	}
	return func(slug string) (bool, error) {
		_, ok := taken[slug]
		return ok, nil
	}
}

func TestUniqueSlug_ReturnsBaseWhenFree(t *testing.T) {
	got, err := uniqueSlug("learning-go", takenSet())
	if err != nil || got != "learning-go" {
		t.Fatalf("got %q, %v; want learning-go, nil", got, err)
	}
}

func TestUniqueSlug_AddsNumericSuffixOnCollision(t *testing.T) {
	got, err := uniqueSlug("learning-go", takenSet("learning-go", "learning-go-2"))
	if err != nil || got != "learning-go-3" {
		t.Fatalf("got %q, %v; want learning-go-3, nil", got, err)
	}
}

func TestUniqueSlug_NeverReturnsAReservedSlug(t *testing.T) {
	got, err := uniqueSlug("drafts", takenSet())
	if err != nil || got != "drafts-2" {
		t.Fatalf("got %q, %v; want drafts-2, nil", got, err)
	}
}

func TestUniqueSlug_PropagatesLookupErrors(t *testing.T) {
	lookupFailure := errors.New("firestore unavailable")
	_, err := uniqueSlug("learning-go", func(string) (bool, error) { return false, lookupFailure })
	if !errors.Is(err, lookupFailure) {
		t.Fatalf("got %v, want %v", err, lookupFailure)
	}
}

func TestNonNilTags(t *testing.T) {
	if got := nonNilTags(nil); got == nil || len(got) != 0 {
		t.Errorf("nonNilTags(nil) = %#v, want empty non-nil slice", got)
	}
	if got := nonNilTags([]string{"go"}); len(got) != 1 || got[0] != "go" {
		t.Errorf("nonNilTags kept tags wrong: %#v", got)
	}
}

func TestToListItem_DropsBodyAndDefaultsTags(t *testing.T) {
	published := time.Date(2026, 3, 4, 12, 0, 0, 0, time.UTC)
	post := models.Post{
		ID: "p1", Slug: "learning-go", Title: "Learning Go", Summary: "Notes.", Body: "secret body",
		Tags: nil, Status: models.PostStatusPublished, PublishedAt: &published, UserID: "owner",
	}
	item := toListItem(post)
	if item.ID != "p1" || item.Slug != "learning-go" || item.Title != "Learning Go" || item.Summary != "Notes." {
		t.Errorf("fields not carried over: %+v", item)
	}
	if item.Tags == nil || len(item.Tags) != 0 {
		t.Errorf("tags = %#v, want empty non-nil slice", item.Tags)
	}
	if item.PublishedAt == nil || !item.PublishedAt.Equal(published) {
		t.Errorf("publishedAt not carried over: %v", item.PublishedAt)
	}
}

func TestSortByPublishedAtDesc_NewestFirstAndMissingLast(t *testing.T) {
	older := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	newer := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	posts := []models.Post{
		{ID: "none"},
		{ID: "older", PublishedAt: &older},
		{ID: "newer", PublishedAt: &newer},
	}
	sortByPublishedAtDesc(posts)
	order := posts[0].ID + "," + posts[1].ID + "," + posts[2].ID
	if order != "newer,older,none" {
		t.Errorf("order = %s, want newer,older,none", order)
	}
}

func TestSortByUpdatedAtDesc_NewestFirst(t *testing.T) {
	posts := []models.Post{
		{ID: "a", UpdatedAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)},
		{ID: "b", UpdatedAt: time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)},
	}
	sortByUpdatedAtDesc(posts)
	if posts[0].ID != "b" {
		t.Errorf("first = %s, want b", posts[0].ID)
	}
}
