package nlp

import (
	"regexp"
	"strings"
)

type Entity struct {
	Type  string `json:"type"`
	Value string `json:"value"`
	Start int    `json:"start"`
	End   int    `json:"end"`
}

type Extractor struct {
	patterns map[string]*regexp.Regexp
}

func NewExtractor() *Extractor {
	return &Extractor{
		patterns: map[string]*regexp.Regexp{
			"email":  regexp.MustCompile(`[\w.-]+@[\w.-]+\.\w+`),
			"url":    regexp.MustCompile(`https?://[^\s]+`),
			"phone":  regexp.MustCompile(`\+?\d[\d\s-]{8,}\d`),
			"ip":     regexp.MustCompile(`\b\d{1,3}(?:\.\d{1,3}){3}\b`),
			"hashtag": regexp.MustCompile(`#\w+`),
		},
	}
}

func (e *Extractor) Extract(text string) []Entity {
	var entities []Entity
	for typ, re := range e.patterns {
		for _, loc := range re.FindAllStringIndex(text, -1) {
			entities = append(entities, Entity{
				Type:  typ,
				Value: text[loc[0]:loc[1]],
				Start: loc[0],
				End:   loc[1],
			})
		}
	}
	return entities
}

func (e *Extractor) Sentiment(text string) map[string]any {
	lower := strings.ToLower(text)
	positive := []string{"good", "great", "excellent", "love", "happy"}
	negative := []string{"bad", "terrible", "hate", "awful", "sad"}

	score := 0
	for _, w := range positive {
		if strings.Contains(lower, w) {
			score++
		}
	}
	for _, w := range negative {
		if strings.Contains(lower, w) {
			score--
		}
	}

	label := "neutral"
	if score > 0 {
		label = "positive"
	} else if score < 0 {
		label = "negative"
	}

	return map[string]any{"label": label, "score": score, "text": text}
}
