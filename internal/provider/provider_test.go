package provider

import (
	"context"
	"testing"
)

func TestProviderInterface(t *testing.T) {
	// This test just ensures the package compiles and we can define a mock provider.
	var _ Provider = (*MockProvider)(nil)
}

type MockProvider struct{}

func (m *MockProvider) Complete(ctx context.Context, messages []Message, tools []Tool) (*Response, error) {
	return &Response{Content: "mock response"}, nil
}
