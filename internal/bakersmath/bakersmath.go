package bakersmath

import (
	"regexp"
	"strings"
)

type PhaseRule int

const (
	ByContent PhaseRule = iota
	AlwaysFlour
	NeverFlour
)

var baseIngredientKeywords = []string{"flour", "lentil", "oat", "cauliflower", "chickpea", "tapioca"}

var alwaysFlourPhases = map[string]bool{
	"dough": true, "": true, "starter build": true, "levain": true, "starter": true,
	"pre-ferment": true, "final dough": true, "scald": true, "tangzhong": true, "yudane": true,
}

var neverFlourPhase = regexp.MustCompile(`(?i)\b(topping|filling|sauce|pesto)\b`)

func IsBaseIngredient(name string) bool {
	lower := strings.ToLower(name)
	for _, keyword := range baseIngredientKeywords {
		if strings.Contains(lower, keyword) {
			return true
		}
	}
	return false
}

func RuleFor(phase string) PhaseRule {
	switch {
	case alwaysFlourPhases[strings.ToLower(phase)]:
		return AlwaysFlour
	case neverFlourPhase.MatchString(phase):
		return NeverFlour
	default:
		return ByContent
	}
}
