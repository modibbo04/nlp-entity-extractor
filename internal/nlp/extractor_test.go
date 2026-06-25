package nlp

import "testing"

func TestExtractEmail(t *testing.T) {
	e := NewExtractor()
	entities := e.Extract("Email admin@example.com for help")
	if len(entities) == 0 || entities[0].Type != "email" {
		t.Fatalf("expected email entity, got %+v", entities)
	}
}
