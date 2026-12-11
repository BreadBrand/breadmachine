package models

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

type PostStatus string

const (
	PostStatusDraft     PostStatus = "draft"
	PostStatusPublished PostStatus = "published"
)

const (
	MaxPostTitleLength   = 150
	MaxPostSummaryLength = 300
	MaxPostBodyLength    = 200000
	MaxPostTags          = 10
	MaxPostTagLength     = 30
)

type Post struct {
	ID          string     `json:"id" firestore:"id"`
	Slug        string     `json:"slug" firestore:"slug"`
	Title       string     `json:"title" firestore:"title"`
	Summary     string     `json:"summary" firestore:"summary"`
	Body        string     `json:"body" firestore:"body"`
	Tags        []string   `json:"tags" firestore:"tags"`
	Status      PostStatus `json:"status" firestore:"status"`
	CreatedAt   time.Time  `json:"createdAt" firestore:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt" firestore:"updatedAt"`
	PublishedAt *time.Time `json:"publishedAt" firestore:"publishedAt"`
	UserID      string     `json:"userId" firestore:"userId"`
}

type PostListItem struct {
	ID          string     `json:"id"`
	Slug        string     `json:"slug"`
	Title       string     `json:"title"`
	Summary     string     `json:"summary"`
	Tags        []string   `json:"tags"`
	Status      PostStatus `json:"status"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
	PublishedAt *time.Time `json:"publishedAt"`
}

type PostRequest struct {
	Title   string     `json:"title"`
	Summary string     `json:"summary"`
	Body    string     `json:"body"`
	Tags    []string   `json:"tags"`
	Status  PostStatus `json:"status"`
}

func (r PostRequest) Normalized() (PostRequest, error) {
	r.Title = strings.TrimSpace(r.Title)
	r.Summary = strings.TrimSpace(r.Summary)
	r.Body = strings.TrimSpace(r.Body)

	tags, err := normalizePostTags(r.Tags)
	if err != nil {
		return r, err
	}
	r.Tags = tags

	if r.Title == "" {
		return r, errors.New("title is required")
	}
	if utf8.RuneCountInString(r.Title) > MaxPostTitleLength {
		return r, fmt.Errorf("title must be at most %d characters", MaxPostTitleLength)
	}
	if utf8.RuneCountInString(r.Summary) > MaxPostSummaryLength {
		return r, fmt.Errorf("summary must be at most %d characters", MaxPostSummaryLength)
	}
	if utf8.RuneCountInString(r.Body) > MaxPostBodyLength {
		return r, fmt.Errorf("body must be at most %d characters", MaxPostBodyLength)
	}

	switch r.Status {
	case PostStatusDraft:
	case PostStatusPublished:
		if r.Summary == "" {
			return r, errors.New("summary is required to publish")
		}
		if r.Body == "" {
			return r, errors.New("body is required to publish")
		}
	default:
		return r, errors.New("status must be draft or published")
	}
	return r, nil
}

func normalizePostTags(tags []string) ([]string, error) {
	seen := make(map[string]struct{}, len(tags))
	normalized := make([]string, 0, len(tags))
	for _, tag := range tags {
		tag = strings.TrimSpace(tag)
		if tag == "" {
			continue
		}
		if utf8.RuneCountInString(tag) > MaxPostTagLength {
			return nil, fmt.Errorf("each tag must be at most %d characters", MaxPostTagLength)
		}
		key := strings.ToLower(tag)
		if _, duplicate := seen[key]; duplicate {
			continue
		}
		seen[key] = struct{}{}
		normalized = append(normalized, tag)
	}
	if len(normalized) > MaxPostTags {
		return nil, fmt.Errorf("at most %d tags are allowed", MaxPostTags)
	}
	return normalized, nil
}
