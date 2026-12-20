package elicit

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

func (p String) Type() string { return "string" }

type Integer struct {
	baseProperty
	Default *int `json:"default,omitempty"`
	Min     *int `json:"minimum,omitempty"`
	Max     *int `json:"maximum,omitempty"`
}

func (p Integer) Type() string { return "integer" }

type Float struct {
	baseProperty
	Default *float64 `json:"default,omitempty"`
	Min     *float64 `json:"minimum,omitempty"`
	Max     *float64 `json:"maximum,omitempty"`
}

func (f Float) Type() string { return "number" }

type Option struct {
	Label string `json:"title"`
	Value string `json:"const"`
}

type Select struct {
	baseProperty
	Options []Option `json:"oneOf"`
	Default string   `json:"default,omitempty"`
}

func (p Select) Type() string { return "string" }

type Boolean struct {
	baseProperty
	Default bool `json:"default"`
}

func (p Boolean) Type() string { return "boolean" }
