package models

import (
	"strings"
	"time"

	"github.com/BreadBrand/breadmachine/internal/bakersmath"
)

type Phase string

const PhaseDough Phase = "dough"

type YeastType string

const (
	YeastTypeDry       YeastType = "dry"
	YeastTypeSourdough YeastType = "sourdough"
	YeastTypeNone      YeastType = "none"
)

func (y YeastType) Valid() bool {
	switch y {
	case "", YeastTypeDry, YeastTypeSourdough, YeastTypeNone:
		return true
	}
	return false
}

type Ingredient struct {
	ID              string  `json:"id" firestore:"id"`
	IngredientName  string  `json:"ingredientName" firestore:"ingredientName"`
	BakerPercentage float64 `json:"bakerPercentage" firestore:"bakerPercentage"`
	Quantity        float64 `json:"quantity,omitempty" firestore:"quantity,omitempty"`
	Unit            string  `json:"unit" firestore:"unit"`
	Grams           float64 `json:"grams" firestore:"grams"`
	Phase           Phase   `json:"phase,omitempty" firestore:"phase,omitempty"`
	DensityGPerMl   float64 `json:"densityGPerMl,omitempty" firestore:"densityGPerMl,omitempty"`
}

type Meta struct {
	YieldGrams     float64   `json:"yieldGrams" firestore:"yieldGrams"`
	CreatedAt      time.Time `json:"createdAt" firestore:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt" firestore:"updatedAt"`
	Tags           []string  `json:"tags,omitempty" firestore:"tags,omitempty"`
	Servings       string    `json:"servings,omitempty" firestore:"servings,omitempty"`
	Author         string    `json:"author,omitempty" firestore:"author,omitempty"`
	PrepTime       int       `json:"prepTime,omitempty" firestore:"prepTime,omitempty"`
	CookTime       int       `json:"cookTime,omitempty" firestore:"cookTime,omitempty"`
	AdditionalTime int       `json:"additionalTime,omitempty" firestore:"additionalTime,omitempty"`
}

type Recipe struct {
	ID               string       `json:"id" firestore:"id"`
	Title            string       `json:"title" firestore:"title"`
	Description      string       `json:"description" firestore:"description"`
	Instructions     []string     `json:"instructions" firestore:"instructions"`
	DoughIngredients []Ingredient `json:"doughIngredients" firestore:"doughIngredients"`
	OtherIngredients []Ingredient `json:"otherIngredients" firestore:"otherIngredients"`
	Meta             Meta         `json:"meta" firestore:"meta"`
	UserID           string       `json:"userId,omitempty" firestore:"userId,omitempty"`
	YeastType        YeastType    `json:"yeastType,omitempty" firestore:"yeastType,omitempty"`
}

// CalculateBakerPercentages computes baker's percentages in place for the given
// ingredients. Call sites should pass DoughIngredients only — OtherIngredients
// (toppings, fillings) are not part of baker's math. Base weight is the sum of any
// ingredient whose name matches a known base keyword (flour, lentil, oat,
// cauliflower, chickpea, tapioca). Recipes with no matching base ingredient get
// zero percentages.
func CalculateBakerPercentages(ingredients []Ingredient) {
	flourPhase := classifyFlourPhases(ingredients)

	var totalBase float64
	for _, ing := range ingredients {
		if flourPhase[phaseKey(ing.Phase)] && bakersmath.IsBaseIngredient(ing.IngredientName) {
			totalBase += ing.Grams
		}
	}

	for i := range ingredients {
		ing := &ingredients[i]
		if totalBase > 0 && flourPhase[phaseKey(ing.Phase)] {
			ing.BakerPercentage = (ing.Grams / totalBase) * 100
		} else {
			ing.BakerPercentage = 0
		}
	}
}

func phaseKey(p Phase) string {
	return strings.ToLower(string(p))
}

func classifyFlourPhases(ingredients []Ingredient) map[string]bool {
	flourPhase := make(map[string]bool)
	for _, ing := range ingredients {
		key := phaseKey(ing.Phase)
		switch bakersmath.RuleFor(string(ing.Phase)) {
		case bakersmath.AlwaysFlour:
			flourPhase[key] = true
		case bakersmath.NeverFlour:
			flourPhase[key] = false
		default:
			if bakersmath.IsBaseIngredient(ing.IngredientName) {
				flourPhase[key] = true
			}
		}
	}
	return flourPhase
}
