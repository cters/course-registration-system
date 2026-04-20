package ai

// ToolCall is the provider-agnostic representation of a single function call
// returned by the AI model. Use-case and domain layers never import SDK types.
type ToolCall struct {
	Name string
	Args map[string]interface{}
}

// ChatMessage is a provider-agnostic message in a multi-turn conversation.
// Role is either "user" or "model".
type ChatMessage struct {
	Role    string
	Content string
}
