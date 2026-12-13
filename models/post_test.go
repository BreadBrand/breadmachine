package models

import (
	"strings"
	"testing"
)

func validPostRequest() PostRequest {
	return PostRequest{
		Title:    "Learning Go",
		Summary:  "Notes on learning Go.",
		Body:     "Hello **world**",
		Tags:     []string{"go"},
		Status:   PostStatusPublished,
		Category: PostCategoryTech,
	}
}

func TestPostRequestNormalized_AcceptsValidRequest(t *testing.T) {
	got, err := validPostRequest().Normalized()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Title != "Learning Go" || got.Status != PostStatusPublished {
		t.Errorf("unexpected result: %+v", got)
	}
}

func TestPostRequestNormalized_TrimsText(t *testing.T) {
	req := validPostRequest()
	req.Title = "  Learning Go  "
	req.Summary = "\tNotes.\n"
	req.Body = "\n\nBody text\n\n"
	got, err := req.Normalized()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Title != "Learning Go" || got.Summary != "Notes." || got.Body != "Body text" {
		t.Errorf("text not trimmed: %+v", got)
	}
}

func TestPostRequestNormalized_TrimsAndDedupesTags(t *testing.T) {
	req := validPostRequest()
	req.Tags = []string{" Go ", "go", "", "Rust", "GO"}
	got, err := req.Normalized()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Join(got.Tags, ",") != "Go,Rust" {
		t.Errorf("tags = %v, want [Go Rust]", got.Tags)
	}
}

func TestPostRequestNormalized_NilTagsBecomeEmptySlice(t *testing.T) {
	req := validPostRequest()
	req.Tags = nil
	got, err := req.Normalized()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Tags == nil || len(got.Tags) != 0 {
		t.Errorf("tags = %#v, want empty non-nil slice", got.Tags)
	}
}

func TestPostRequestNormalized_DraftMayOmitSummaryAndBody(t *testing.T) {
	req := PostRequest{Title: "Half-written", Status: PostStatusDraft, Category: PostCategoryBread}
	if _, err := req.Normalized(); err != nil {
		t.Fatalf("draft with only a title should be valid: %v", err)
	}
}

func TestPostRequestNormalized_CountsCharactersNotBytes(t *testing.T) {
	req := validPostRequest()
	req.Title = strings.Repeat("é", MaxPostTitleLength)
	if _, err := req.Normalized(); err != nil {
		t.Fatalf("title of %d multi-byte characters should be valid: %v", MaxPostTitleLength, err)
	}
}

func TestPostRequestNormalized_Rejects(t *testing.T) {
	cases := []struct {
		name   string
		change func(*PostRequest)
	}{
		{"empty title", func(r *PostRequest) { r.Title = "" }},
		{"whitespace title", func(r *PostRequest) { r.Title = "   " }},
		{"title too long", func(r *PostRequest) { r.Title = strings.Repeat("a", MaxPostTitleLength+1) }},
		{"summary too long", func(r *PostRequest) { r.Summary = strings.Repeat("a", MaxPostSummaryLength+1) }},
		{"body too long", func(r *PostRequest) { r.Body = strings.Repeat("a", MaxPostBodyLength+1) }},
		{"too many tags", func(r *PostRequest) {
			r.Tags = nil
			for i := 0; i < MaxPostTags+1; i++ {
				r.Tags = append(r.Tags, strings.Repeat("t", i+1))
			}
		}},
		{"tag too long", func(r *PostRequest) { r.Tags = []string{strings.Repeat("a", MaxPostTagLength+1)} }},
		{"missing category", func(r *PostRequest) { r.Category = "" }},
		{"unknown category", func(r *PostRequest) { r.Category = "cooking" }},
		{"wrong-case category", func(r *PostRequest) { r.Category = "Bread" }},
		{"missing status", func(r *PostRequest) { r.Status = "" }},
		{"unknown status", func(r *PostRequest) { r.Status = "archived" }},
		{"published without summary", func(r *PostRequest) { r.Summary = "  " }},
		{"published with whitespace body", func(r *PostRequest) { r.Body = " \n\t " }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := validPostRequest()
			tc.change(&req)
			if _, err := req.Normalized(); err == nil {
				t.Errorf("want an error, got nil")
			}
		})
	}
}

func TestParsePostCategory(t *testing.T) {
	cases := []struct {
		input string
		want  PostCategory
		ok    bool
	}{
		{"bread", PostCategoryBread, true},
		{"tech", PostCategoryTech, true},
		{"", "", false},
		{"Bread", "", false},
		{"cooking", "", false},
	}
	for _, tc := range cases {
		got, ok := ParsePostCategory(tc.input)
		if got != tc.want || ok != tc.ok {
			t.Errorf("ParsePostCategory(%q) = %q, %v; want %q, %v", tc.input, got, ok, tc.want, tc.ok)
		}
	}
}

func TestPostRequestNormalized_AcceptsEachCategory(t *testing.T) {
	for _, category := range []PostCategory{PostCategoryBread, PostCategoryTech} {
		req := validPostRequest()
		req.Category = category
		got, err := req.Normalized()
		if err != nil {
			t.Fatalf("category %q should be valid: %v", category, err)
		}
		if got.Category != category {
			t.Errorf("category = %q, want %q", got.Category, category)
		}
	}
}

func TestPostRequestNormalized_DraftStillNeedsACategory(t *testing.T) {
	req := PostRequest{Title: "Half-written", Status: PostStatusDraft}
	if _, err := req.Normalized(); err == nil {
		t.Fatal("a draft without a category should be rejected")
	}
}
