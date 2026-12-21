package mcpkit

import (
	"testing"
	"time"

	"github.com/google/jsonschema-go/jsonschema"
)

func TestSchemaFor(t *testing.T) {
	type T struct {
		Name string
		Age  int
		DOB  time.Time
	}

	tests := map[string]func() (*jsonschema.Schema, error){
		"no_pointer": schemaFor[T],
		"pointer":    schemaFor[*T],
	}

	for k, v := range tests {
		t.Run(k, func(t *testing.T) {
			schema, err := v()

			if err != nil {
				t.Fatalf("TestSchemaFor: %s", err)
			}

			if schema.Type != "object" || len(schema.Types) > 0 {
				t.Fatalf("expected [object] received %q %v", schema.Type, schema.Types)
			}
		})
	}
}
