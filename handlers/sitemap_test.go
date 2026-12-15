package handlers

import (
	"encoding/xml"
	"testing"
	"time"

	"github.com/BreadBrand/breadmachine/models"
)

type parsedSitemap struct {
	URLs []struct {
		Loc     string `xml:"loc"`
		LastMod string `xml:"lastmod"`
	} `xml:"url"`
}

func parseSitemap(t *testing.T, body []byte) parsedSitemap {
	t.Helper()
	var parsed parsedSitemap
	if err := xml.Unmarshal(body, &parsed); err != nil {
		t.Fatalf("sitemap is not valid XML: %v\n%s", err, body)
	}
	return parsed
}

func TestBuildSitemap_ListsPublicPagesWhenThereAreNoPosts(t *testing.T) {
	body, err := buildSitemap(nil)
	if err != nil {
		t.Fatalf("buildSitemap: %v", err)
	}
	parsed := parseSitemap(t, body)

	locs := make([]string, 0, len(parsed.URLs))
	for _, u := range parsed.URLs {
		locs = append(locs, u.Loc)
	}
	for _, want := range []string{
		"https://bread-machine.dev/",
		"https://bread-machine.dev/tab",
		"https://bread-machine.dev/learn",
		"https://bread-machine.dev/learning/step/1",
		"https://bread-machine.dev/learning/step/4",
		"https://bread-machine.dev/blog",
		"https://bread-machine.dev/about-me",
	} {
		found := false
		for _, loc := range locs {
			if loc == want {
				found = true
			}
		}
		if !found {
			t.Errorf("sitemap is missing %s (got %v)", want, locs)
		}
	}
}

func TestBuildSitemap_ListsPostsWithLastModified(t *testing.T) {
	posts := []models.Post{
		{Slug: "newer", UpdatedAt: time.Date(2026, 12, 14, 23, 30, 0, 0, time.UTC)},
		{Slug: "older", UpdatedAt: time.Date(2026, 11, 2, 1, 0, 0, 0, time.UTC)},
	}
	body, err := buildSitemap(posts)
	if err != nil {
		t.Fatalf("buildSitemap: %v", err)
	}
	parsed := parseSitemap(t, body)

	byLoc := map[string]string{}
	for _, u := range parsed.URLs {
		byLoc[u.Loc] = u.LastMod
	}
	if got := byLoc["https://bread-machine.dev/blog/newer"]; got != "2026-12-14" {
		t.Errorf("newer lastmod = %q, want 2026-12-14", got)
	}
	if got := byLoc["https://bread-machine.dev/blog/older"]; got != "2026-11-02" {
		t.Errorf("older lastmod = %q, want 2026-11-02", got)
	}
}
