package provider

import "context"

// Message represents a chat message.
type Message struct {
	Role    string
	Content string
}

// Tool represents a tool that can be called by the model.
type Tool struct {
	Name        string
	Description string
	Parameters  any
}

// ToolCall represents a request from the model to call a tool.
type ToolCall struct {
	ID        string
	Name      string
	Arguments string
}

// Response represents the model's response.
type Response struct {
	Content   string
	ToolCalls []ToolCall
}

// Provider defines the interface for AI providers.
type Provider interface {
	Complete(ctx context.Context, messages []Message, tools []Tool) (*Response, error)
}
