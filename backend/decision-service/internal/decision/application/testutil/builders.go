package testutil

import (
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/domain/decision"
) // DecisionBuilder provides a fluent interface for building test decision aggregate
type DecisionBuilder struct {
	name         string
	key          string
	description  string
	payload      []byte
	createdBy    string
	id           int
	inputSchema  []byte
	outputSchema []byte
}

// NewDecisionBuilder creates a new builder with sensible defaults
func NewDecisionBuilder() *DecisionBuilder {
	return &DecisionBuilder{
		name:        "test-decision",
		key:         "testDecision",
		description: "Test decision description",
		payload:     []byte(`{"type":"decision","content":"test"}`),
		createdBy:   "test-user",
		id:          1,
	}
}

func (b *DecisionBuilder) WithName(name string) *DecisionBuilder {
	b.name = name
	return b
}

func (b *DecisionBuilder) WithKey(key string) *DecisionBuilder {
	b.key = key
	return b
}

func (b *DecisionBuilder) WithDescription(desc string) *DecisionBuilder {
	b.description = desc
	return b
}

func (b *DecisionBuilder) WithPayload(payload []byte) *DecisionBuilder {
	b.payload = payload
	return b
}

func (b *DecisionBuilder) WithCreatedBy(createdBy string) *DecisionBuilder {
	b.createdBy = createdBy
	return b
}

func (b *DecisionBuilder) WithID(id int) *DecisionBuilder {
	b.id = id
	return b
}

func (b *DecisionBuilder) WithInputSchema(schema []byte) *DecisionBuilder {
	b.inputSchema = schema
	return b
}

func (b *DecisionBuilder) WithOutputSchema(schema []byte) *DecisionBuilder {
	b.outputSchema = schema
	return b
}

func (b *DecisionBuilder) Build() *decision.DecisionDefinition {
	// Default empty schemas if not provided
	inputSchema := b.inputSchema
	if inputSchema == nil {
		inputSchema = []byte("{}")
	}
	outputSchema := b.outputSchema
	if outputSchema == nil {
		outputSchema = []byte("{}")
	}
	
	d, err := decision.NewDecisionDefinition(
		b.name, b.key, b.description, b.payload, b.createdBy,
		inputSchema, outputSchema,
	)
	if err != nil {
		panic(fmt.Sprintf("failed to build decision: %v", err))
	}
	if b.id > 0 {
		d.SetID(b.id)
	}
	return d
}

// ValidDecisionPayload returns a valid decision payload for testing
func ValidDecisionPayload() []byte {
	return []byte(`{"type": "decision"}`)
}

// ComplexDecisionPayload returns a complex decision payload
func ComplexDecisionPayload() []byte {
	return []byte(`{"type": "decision", "version": "2.0"}`)
}

// InvalidDecisionPayload returns an invalid (empty) payload
func InvalidDecisionPayload() []byte {
	return []byte{}
}

// GetDecisionHash computes the hash of a payload for testing
func GetDecisionHash(payload []byte) string {
	d, err := decision.NewDecisionDefinition(
		"temp", "temp", "temp", payload, "test",
		[]byte("{}"), []byte("{}"),
	)
	if err != nil {
		panic(err)
	}
	return d.PayloadHash()
}
