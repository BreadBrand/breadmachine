package handlers

import "testing"

func TestParseAllowedUIDs_SplitsAndTrims(t *testing.T) {
	uids, err := parseAllowedUIDs(" uid-a ,uid-b,, uid-c ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, want := range []string{"uid-a", "uid-b", "uid-c"} {
		if _, ok := uids[want]; !ok {
			t.Errorf("missing %q in %v", want, uids)
		}
	}
	if len(uids) != 3 {
		t.Errorf("want 3 uids, got %d", len(uids))
	}
}

func TestParseAllowedUIDs_RejectsEmpty(t *testing.T) {
	for _, raw := range []string{"", "   ", " , ,"} {
		if _, err := parseAllowedUIDs(raw); err == nil {
			t.Errorf("%q: want error, got nil", raw)
		}
	}
}

func TestIsAllowedUID(t *testing.T) {
	allowedUIDs = map[string]struct{}{"owner": {}}
	if !isAllowedUID("owner") {
		t.Error("owner should be allowed")
	}
	if isAllowedUID("stranger") {
		t.Error("stranger should not be allowed")
	}
	if isAllowedUID("") {
		t.Error("empty uid should not be allowed")
	}
}
