package parser

import "testing"

func TestCanonicalUnit_LegacyTbs_MapsToTbsp(t *testing.T) {
	if got := CanonicalUnit("tbs"); got != "tbsp" {
		t.Errorf("CanonicalUnit(%q) = %q, want %q", "tbs", got, "tbsp")
	}
}

func TestCanonicalUnit_LegacyTbls_MapsToTbsp(t *testing.T) {
	if got := CanonicalUnit("tbls"); got != "tbsp" {
		t.Errorf("CanonicalUnit(%q) = %q, want %q", "tbls", got, "tbsp")
	}
	if got := CanonicalUnit("Tbls"); got != "tbsp" {
		t.Errorf("CanonicalUnit(%q) = %q, want %q", "Tbls", got, "tbsp")
	}
}

func TestCanonicalUnit_Unknown_PassesThrough(t *testing.T) {
	if got := CanonicalUnit("foobar"); got != "foobar" {
		t.Errorf("CanonicalUnit(%q) = %q, want input unchanged", "foobar", got)
	}
}

func TestCanonicalUnit_MixedCase_NormalisedToLower(t *testing.T) {
	if got := CanonicalUnit("Gram"); got != "g" {
		t.Errorf("CanonicalUnit(%q) = %q, want %q", "Gram", got, "g")
	}
	if got := CanonicalUnit("G"); got != "g" {
		t.Errorf("CanonicalUnit(%q) = %q, want %q", "G", got, "g")
	}
}
