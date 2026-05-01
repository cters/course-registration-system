package tools

import (
	"context"
	"errors"
	"strings"
	"testing"

	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/aggregates"
	"gitlab.com/dacn9315724/course-registration-ddd/agent/domain/entities"
)

func TestSanitizeNodeName(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantError bool
	}{
		{"plain ASCII", "EligibilityTable", false},
		{"with digits", "Score2", false},
		{"with space", "Eligibility Table", false},
		{"unicode letters", "Điểm", false},

		{"empty", "", true},
		{"leading space", " Score", true},
		{"trailing newline", "Score\n", true},
		{"too long", strings.Repeat("a", MaxNodeNameLength+1), true},

		{"RLO U+202E", "evil\u202egpa", true},
		{"LRO U+202D", "evil\u202dgpa", true},
		{"zero-width space U+200B", "ev\u200bil", true},
		{"zero-width joiner U+200D", "ev\u200dil", true},
		{"BOM U+FEFF", "\ufeffname", true},
		{"isolate U+2066", "x\u2066y", true},
		{"NULL byte", "x\x00y", true},
		{"bell control char", "x\x07y", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := sanitizeNodeName(tt.input)
			if tt.wantError && err == nil {
				t.Fatalf("expected error for %q, got nil", tt.input)
			}
			if !tt.wantError && err != nil {
				t.Fatalf("unexpected error for %q: %v", tt.input, err)
			}
			if tt.wantError && err != nil {
				var refErr *RefusalError
				if !errors.As(err, &refErr) {
					t.Fatalf("expected RefusalError, got %T: %v", err, err)
				}
			}
		})
	}
}

func TestAddNode_RejectsUnicodeAttack(t *testing.T) {
	graph := &aggregates.DecisionGraph{
		Nodes: map[string]*entities.Node{},
		Edges: []entities.Edge{},
	}
	_, err := AddNode(context.Background(), graph, map[string]any{
		"name": "evil\u202egpa",
		"type": "expressionNode",
	})
	if err == nil {
		t.Fatal("expected refusal for RLO attack, got nil")
	}
	var refErr *RefusalError
	if !errors.As(err, &refErr) {
		t.Fatalf("expected RefusalError, got %T: %v", err, err)
	}
	if len(graph.Nodes) != 0 {
		t.Fatalf("graph mutated despite refusal: %d nodes", len(graph.Nodes))
	}
}

func TestAddNode_EnforcesGraphSizeCap(t *testing.T) {
	nodes := make(map[string]*entities.Node, MaxGraphNodes)
	for i := 0; i < MaxGraphNodes; i++ {
		id := generateUUID()
		nodes[id] = &entities.Node{ID: id, Name: id, Type: entities.ExpressionNode}
	}
	graph := &aggregates.DecisionGraph{Nodes: nodes, Edges: []entities.Edge{}}

	_, err := AddNode(context.Background(), graph, map[string]any{
		"name": "OneTooMany",
		"type": "expressionNode",
	})
	if err == nil {
		t.Fatal("expected refusal at size cap, got nil")
	}
	var refErr *RefusalError
	if !errors.As(err, &refErr) {
		t.Fatalf("expected RefusalError, got %T: %v", err, err)
	}
	if len(graph.Nodes) != MaxGraphNodes {
		t.Fatalf("graph size changed: got %d, want %d", len(graph.Nodes), MaxGraphNodes)
	}
}
