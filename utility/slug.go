package utility

import (
	"regexp"
	"strings"
)

const maxSlugLength = 80

var nonSlugChars = regexp.MustCompile(`[^a-z0-9]+`)

func Slugify(title string) string {
	slug := nonSlugChars.ReplaceAllString(strings.ToLower(title), "-")
	slug = strings.Trim(slug, "-")
	if len(slug) > maxSlugLength {
		slug = strings.Trim(slug[:maxSlugLength], "-")
	}
	if slug == "" {
		return "post"
	}
	return slug
}
