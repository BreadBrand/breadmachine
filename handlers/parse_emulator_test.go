package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/BreadBrand/breadmachine/internal/parser"
	"github.com/google/uuid"
)

func postParse(t *testing.T, token, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/recipes/parse", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	ParseHandler(w, req)
	return w
}

func parseBody(text string) string {
	encoded, _ := json.Marshal(map[string]string{"text": text})
	return string(encoded)
}

func assertAPIError(t *testing.T, w *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	if w.Code != status {
		t.Fatalf("status: want %d, got %d (body %s)", status, w.Code, w.Body.String())
	}
	var apiErr apiError
	if err := json.NewDecoder(w.Body).Decode(&apiErr); err != nil {
		t.Fatalf("failed to decode error body: %v", err)
	}
	if apiErr.Error != code {
		t.Errorf("error code: want %q, got %q", code, apiErr.Error)
	}
}

func TestParseHandler_Emulator_Unauthenticated(t *testing.T) {
	requireEmulators(t)

	w := postParse(t, "not-a-real-token", parseBody("500g flour"))

	assertAPIError(t, w, http.StatusUnauthorized, "UNAUTHORIZED")
}

func TestParseHandler_Emulator_InvalidJSON(t *testing.T) {
	requireEmulators(t)
	token := mintIDToken(t, "emulator-owner")

	w := postParse(t, token, "{not json")

	assertAPIError(t, w, http.StatusBadRequest, "INVALID_JSON")
}

func TestParseHandler_Emulator_BlankText(t *testing.T) {
	requireEmulators(t)
	token := mintIDToken(t, "emulator-owner")

	for _, text := range []string{"", "   \n\t  "} {
		w := postParse(t, token, parseBody(text))
		assertAPIError(t, w, http.StatusBadRequest, "INPUT_EMPTY")
	}
}

func TestParseHandler_Emulator_TextWithNoRecipeContentIsEmpty(t *testing.T) {
	requireEmulators(t)
	token := mintIDToken(t, "emulator-owner")

	w := postParse(t, token, parseBody("Cook Mode"))

	assertAPIError(t, w, http.StatusBadRequest, "INPUT_EMPTY")
}

func TestParseHandler_Emulator_OversizedText(t *testing.T) {
	requireEmulators(t)
	token := mintIDToken(t, "emulator-owner")

	w := postParse(t, token, parseBody(strings.Repeat("a", 10001)))

	assertAPIError(t, w, http.StatusBadRequest, "INPUT_TOO_LARGE")
}

func TestParseHandler_Emulator_ProseWithoutRecipeFailsToParse(t *testing.T) {
	requireEmulators(t)
	token := mintIDToken(t, "emulator-owner")

	w := postParse(t, token, parseBody("Just a few thoughts about my weekend.\nIt rained on Saturday."))

	assertAPIError(t, w, http.StatusUnprocessableEntity, "PARSE_FAILED")
}

func TestParseHandler_Emulator_Success_ReturnsParsedRecipe(t *testing.T) {
	requireEmulators(t)
	token := mintIDToken(t, "emulator-owner")
	text := "Simple Loaf\nIngredients\n500 g bread flour\n350 g water\n10 g salt\nDirections\n1. Mix everything.\n2. Bake at 230C."

	w := postParse(t, token, parseBody(text))

	if w.Code != http.StatusOK {
		t.Fatalf("status: want 200, got %d (body %s)", w.Code, w.Body.String())
	}
	if got := w.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("content type: want application/json, got %q", got)
	}
	var dto parser.RecipeDTO
	if err := json.NewDecoder(w.Body).Decode(&dto); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if dto.Title != "Simple Loaf" {
		t.Errorf("title: want %q, got %q", "Simple Loaf", dto.Title)
	}
	if len(dto.DoughIngredients) != 3 {
		t.Errorf("dough ingredients: want 3, got %d", len(dto.DoughIngredients))
	}
	if len(dto.Instructions) != 2 {
		t.Errorf("instructions: want 2, got %d", len(dto.Instructions))
	}
}

func TestParseHandler_Emulator_IngredientsOnlyIsViable(t *testing.T) {
	requireEmulators(t)
	token := mintIDToken(t, "emulator-"+uuid.NewString())

	w := postParse(t, token, parseBody("Ingredients\n500 g flour\n350 g water"))

	if w.Code != http.StatusOK {
		t.Fatalf("status: want 200, got %d (body %s)", w.Code, w.Body.String())
	}
}
