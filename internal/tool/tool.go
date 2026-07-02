package tool

// ToolCall represents a tool call to be dispatched.
type ToolCall struct {
	ID        string
	Name      string
	Arguments string
}

// Engine defines the interface for tool execution and dispatching.
type Engine interface {
	Dispatch(call ToolCall) (string, error)
}
