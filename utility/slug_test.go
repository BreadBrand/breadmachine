package utility

import (
	"strings"
	"testing"
)

func TestSlugify(t *testing.T) {
	cases := []struct {
		name  string
		title string
		want  string
	}{
		{"plain words", "Getting Started with Go", "getting-started-with-go"},
		{"extra whitespace and punctuation", "  Hello,   World!  ", "hello-world"},
		{"symbols collapse to one hyphen", "C++ vs. Rust: A Comparison", "c-vs-rust-a-comparison"},
		{"accented letters drop out", "Café notes", "caf-notes"},
		{"only non-Latin characters", "日本語のタイトル", "post"},
		{"only punctuation", "!!!", "post"},
		{"empty", "", "post"},
		{"long single word is cut at 80", strings.Repeat("a", 120), strings.Repeat("a", 80)},
		{"cut never leaves a trailing hyphen", strings.Repeat("word ", 30), strings.TrimSuffix(strings.Repeat("word-", 16), "-")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Slugify(tc.title); got != tc.want {
				t.Errorf("Slugify(%q) = %q, want %q", tc.title, got, tc.want)
			}
		})
	}
}
