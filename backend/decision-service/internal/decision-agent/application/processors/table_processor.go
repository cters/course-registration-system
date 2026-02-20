package processors

import (
	"encoding/json"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/entities"
)

// TableProcessor handles decision table node logic
type TableProcessor struct{}

func NewTableProcessor() *TableProcessor {
	return &TableProcessor{}
}

func (p *TableProcessor) Process(ctx map[string]interface{}, node *entities.Node) (string, error) {
	var config entities.TableConfig
	
	// Convert map to JSON bytes first
	contentBytes, err := json.Marshal(node.Content)
	if err != nil {
		return "", fmt.Errorf("failed to marshal content for node %s: %w", node.ID, err)
	}
	
	if err := json.Unmarshal(contentBytes, &config); err != nil {
		return "", fmt.Errorf(
			"failed to parse table config for node %s: %w",
			node.ID, err,
		)
	}

	// TODO: Implement decision table logic
	fmt.Printf("Đã xử lý Table Node %s\n", node.ID)

	return "", nil
}
