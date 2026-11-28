package mcp

import (
	"context"
	"testing"
)

// scenario: no status tool in the tool list
func TestStatusToolIsNotListed(t *testing.T) {
	// Purpose: chapter status is gone, so design_set_status is not exposed.
	for _, tool := range (&Tools{}).List(context.Background()) {
		if tool.Name == "design_set_status" {
			t.Fatal("design_set_status is still listed")
		}
	}
}
