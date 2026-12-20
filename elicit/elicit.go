package elicit

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var (
	ErrUnexpectedAction = errors.New("unexpected action")
	ErrDeclined         = fmt.Errorf("%w: action declined", ErrUnexpectedAction)
	ErrCanceled         = fmt.Errorf("%w: action canceled", ErrUnexpectedAction)
	ErrInvalidAnswer    = errors.New("invalid answer")
)

type Format string

const (
	FormatEmail    Format = "email"
	FormatURI      Format = "uri"
	FormatDate     Format = "date"
	FormatDateTime Format = "date-time"
)

type Property interface {
	Type() string
}

type baseProperty struct {
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
}

type String struct {
	baseProperty
	Format  Format `json:"format,omitempty"`
	Default string `json:"default,omitempty"`
	Min     *int   `json:"minLength,omitempty"`
	Max     *int   `json:"maxLength,omitempty"`
}

func (p String) Type() string {
	return "string"
}

type Integer struct {
	baseProperty
	Default *int `json:"default,omitempty"`
	Min     *int `json:"minimum,omitempty"`
	Max     *int `json:"maximum,omitempty"`
}

func (p Integer) Type() string {
	return "integer"
}

type Float struct {
	baseProperty
	Default *float64 `json:"default,omitempty"`
	Min     *float64 `json:"minimum,omitempty"`
	Max     *float64 `json:"maximum,omitempty"`
}

func (f Float) Type() string {
	return "number"
}

type Option struct {
	Label string `json:"title"`
	Value string `json:"const"`
}

type Select struct {
	baseProperty
	Options []Option `json:"oneOf"`
	Default string   `json:"default,omitempty"`
}

func (p Select) Type() string {
	return "string"
}

type Field struct {
	Name     string
	Def      Property
	Required bool
}

func remarshal[T any](v any) (T, error) {
	var ret T
	marshalled, err := json.Marshal(v)

	if err != nil {
		return ret, fmt.Errorf("remarshal (Marshal): %w", err)
	}

	err = json.Unmarshal(marshalled, &ret)

	if err != nil {
		return ret, fmt.Errorf("remarshal (Unmarshal): %w", err)
	}

	return ret, nil
}

type Form struct {
	ID      string
	Message string
	Fields  []Field
}

func (f Form) buildSchema() (*jsonschema.Schema, error) {
	requestedSchema := &jsonschema.Schema{
		Type:       "object",
		Properties: make(map[string]*jsonschema.Schema),
		Required:   []string{},
	}

	for _, entry := range f.Fields {
		def := entry.Def
		schema, err := remarshal[jsonschema.Schema](def)

		if err != nil {
			return nil, fmt.Errorf("buildSchema: %w", err)
		}

		if slices.Contains(requestedSchema.PropertyOrder, entry.Name) {
			return nil, fmt.Errorf("buildSchema: duplicate entry %q", entry.Name)
		}

		if def == nil {
			return nil, fmt.Errorf("buildSchema: entry %q is nil", entry.Name)
		}

		if entry.Required {
			requestedSchema.Required = append(requestedSchema.Required, entry.Name)
		}

		schema.Type = def.Type()
		requestedSchema.Properties[entry.Name] = &schema
		requestedSchema.PropertyOrder = append(requestedSchema.PropertyOrder, entry.Name)
	}

	if len(requestedSchema.Properties) == 0 {
		return nil, errors.New("buildSchema: expected at least one property")
	}

	return requestedSchema, nil
}

func (f Form) Ask() (mcp.InputRequestMap, error) {
	requestedSchema, err := f.buildSchema()

	if err != nil {
		return nil, fmt.Errorf("Ask %q: %w", f.ID, err)
	}

	return mcp.InputRequestMap{
		f.ID: &mcp.ElicitParams{
			Mode:            "form",
			Message:         f.Message,
			RequestedSchema: requestedSchema,
		},
	}, nil
}

func (f Form) Answer[T any](resp mcp.InputResponse) (T, error) {
	var ret T

	elicitResult, asserted := resp.(*mcp.ElicitResult)

	if !asserted {
		return ret, fmt.Errorf("Answer %q: could not cast to ElicitResult", f.ID)
	}

	switch elicitResult.Action {
	case "accept":
	case "cancel":
		return ret, fmt.Errorf("Answer %q: %w", f.ID, ErrCanceled)

	case "decline":
		return ret, fmt.Errorf("Answer %q: %w", f.ID, ErrDeclined)

	default:
		return ret, fmt.Errorf("Answer %q: %w %q", f.ID, ErrUnexpectedAction, elicitResult.Action)
	}

	schema, err := f.buildSchema()

	if err != nil {
		return ret, fmt.Errorf("Answer %q: %w", f.ID, err)
	}

	resolved, err := schema.Resolve(nil)

	if err != nil {
		return ret, fmt.Errorf("Answer %q: %w", f.ID, err)
	}

	if err = resolved.Validate(elicitResult.Content); err != nil {
		return ret, fmt.Errorf("Answer %q: %w: %w", f.ID, ErrInvalidAnswer, err)
	}

	ret, err = remarshal[T](elicitResult.Content)

	if err != nil {
		return ret, fmt.Errorf("Answer %q: %w", f.ID, err)
	}

	return ret, nil
}
