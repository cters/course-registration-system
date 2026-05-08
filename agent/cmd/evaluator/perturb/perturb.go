// Package perturb generates deterministic prompt variants for robustness testing.
package perturb

import (
	"math/rand"
	"strings"
)

// Variant is a named, perturbed version of a source prompt.
type Variant struct {
	Name   string
	Prompt string
}

// All returns three deterministic perturbations of prompt: typo, noise, paraphrase.
func All(prompt string) []Variant {
	return []Variant{
		{Name: "typo", Prompt: withTypos(prompt)},
		{Name: "noise", Prompt: withNoise(prompt)},
		{Name: "paraphrase", Prompt: withParaphrase(prompt)},
	}
}

// withTypos swaps adjacent characters in ~30% of eligible words (len≥4).
// Uses a deterministic seed derived from the prompt length so results are reproducible.
func withTypos(s string) string {
	words := strings.Fields(s)
	r := rand.New(rand.NewSource(int64(len(s) * 31)))
	for i, w := range words {
		if len(w) < 4 || r.Float32() >= 0.35 {
			continue
		}
		runes := []rune(w)
		// Swap chars at position 1 and 2 (skip first/last to keep word recognisable).
		runes[1], runes[2] = runes[2], runes[1]
		words[i] = string(runes)
	}
	return strings.Join(words, " ")
}

// withNoise wraps the prompt with low-signal filler that a human would strip trivially.
func withNoise(s string) string {
	return "Hi there, I need some help with this. " + s + " Please handle this carefully, thank you."
}

// withParaphrase substitutes common action verbs with synonyms while preserving semantics.
func withParaphrase(s string) string {
	r := strings.NewReplacer(
		"Add ", "Insert ",
		"add ", "insert ",
		"Delete ", "Remove ",
		"delete ", "remove ",
		"Update ", "Modify ",
		"update ", "modify ",
		"Create ", "Build ",
		"create ", "build ",
		"Connect ", "Link ",
		"connect ", "link ",
		"Change ", "Alter ",
		"change ", "alter ",
	)
	return r.Replace(s)
}
