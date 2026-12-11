package handlers

import (
	"fmt"
	"sort"
	"time"

	"github.com/BreadBrand/breadmachine/models"
)

const postsCollection = "Posts"

var reservedSlugs = map[string]struct{}{"drafts": {}}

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
