package ai

// ToolCall is a provider-agnostic representation of a function call from the AI model.
type ToolCall struct {
	Name string
	Args map[string]interface{}
}

// ChatMessage is a provider-agnostic turn in a multi-turn conversation.
type ChatMessage struct {
	Role    string // "user" or "model"
	Content string
}
