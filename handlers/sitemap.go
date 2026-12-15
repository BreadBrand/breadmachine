package handlers

import (
	"encoding/xml"
	"net/http"
	"net/url"

	"github.com/BreadBrand/breadmachine/models"
)

const sitemapNamespace = "http://www.sitemaps.org/schemas/sitemap/0.9"

var publicSitemapPaths = []string{
	"/",
	"/tab",
	"/learn",
	"/learning/step/1",
	"/learning/step/2",
	"/learning/step/3",
	"/learning/step/4",
	"/blog",
	"/about-me",
}

type sitemapURL struct {
	Loc     string `xml:"loc"`
	LastMod string `xml:"lastmod,omitempty"`
}

type sitemapDocument struct {
	XMLName xml.Name     `xml:"urlset"`
	Xmlns   string       `xml:"xmlns,attr"`
	URLs    []sitemapURL `xml:"url"`
}

func buildSitemap(posts []models.Post) ([]byte, error) {
	urls := make([]sitemapURL, 0, len(publicSitemapPaths)+len(posts))
	for _, path := range publicSitemapPaths {
		urls = append(urls, sitemapURL{Loc: siteURL + path})
	}
	for _, post := range posts {
		urls = append(urls, sitemapURL{
			Loc:     siteURL + "/blog/" + url.PathEscape(post.Slug),
			LastMod: post.UpdatedAt.UTC().Format("2006-01-02"),
		})
	}
	body, err := xml.MarshalIndent(sitemapDocument{Xmlns: sitemapNamespace, URLs: urls}, "", "  ")
	if err != nil {
		return nil, err
	}
	return append([]byte(xml.Header), body...), nil
}

func GetSitemap(w http.ResponseWriter, r *http.Request) {
	posts, err := fetchPostsByStatus(r.Context(), models.PostStatusPublished)
	if err != nil {
		http.Error(w, "Failed to load the sitemap.", http.StatusInternalServerError)
		return
	}
	sortByPublishedAtDesc(posts)
	body, err := buildSitemap(posts)
	if err != nil {
		http.Error(w, "Failed to build the sitemap.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.Header().Set("Cache-Control", publicCacheControl)
	w.Write(body)
}
