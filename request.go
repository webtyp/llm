package llm

// ToolDef describes a tool the model may ask to run. The model reads Name, Description and InputSchema; ReadOnly and
// AsksFirst are for the app around it (MCP readOnlyHint, WebMCP consequentialHint): a backend never sends them.
type ToolDef struct {
	Name        string // unique identifier
	Description string // what the tool does — this is what the model reads to decide
	InputSchema string // JSON Schema of the arguments
	ReadOnly    bool   // the tool changes nothing
	AsksFirst   bool   // the app asks the person before running it
}

// Request is everything the model sees for one generation.
type Request struct {
	System          string    // instructions that stay the same across the conversation
	Messages        []Message // the conversation, oldest first
	Tools           []ToolDef // the tools the model may ask to run in this generation
	ResponseSchema  string    // optional JSON Schema constraining Response.Text; empty = free text
	MaxOutputTokens int       // the most tokens the model may generate for this answer
}
