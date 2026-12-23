package deepseek

const (
	// ToolTypeWebSearch lets the model search the web. With thinking enabled it searches in several steps.
	ToolTypeWebSearch = "deepseek_web_search"
	// ToolTypeReadURL lets the model read the URLs in the last user message.
	ToolTypeReadURL = "deepseek_read_url"
)

const (
	// SafetyLevelLow is the default content check of the API.
	SafetyLevelLow = "low"
	// SafetyLevelHigh reviews the input and output of the model.
	SafetyLevelHigh = "high"
)

// SafetyCheck sets the content safety review of a chat request.
// A refused response has the finish reason "content_filter", which can arrive after text was streamed.
type SafetyCheck struct {
	Level string `json:"level"` //One of the SafetyLevel constants.
}

// ServerToolStep is one step of the web tool calls made by the service.
// Pass the steps back unchanged in the assistant message of the next turn.
type ServerToolStep struct {
	Index            int              `json:"index"`                       //The number of the step, from 0.
	ReasoningContent *string          `json:"reasoning_content,omitempty"` //The thinking of the step. Nil with thinking disabled.
	Calls            []ServerToolCall `json:"calls"`                       //The calls made in this step.
}

// ServerToolCall is a single web search or page read.
type ServerToolCall struct {
	Index     int                `json:"index"`               //The number of the call within the step.
	ID        string             `json:"id"`                  //The ID of the call.
	Type      string             `json:"type"`                //ToolTypeWebSearch or ToolTypeReadURL.
	Kind      string             `json:"kind"`                //"search", "deep_search", "read_link", "image_search" or "deep_image_search".
	Action    ServerToolAction   `json:"action"`              //The arguments of the call.
	Status    string             `json:"status,omitempty"`    //"completed" or "failed".
	Sources   []ServerToolSource `json:"sources,omitzero"`    //The results of a search.
	Page      *ServerToolPage    `json:"page,omitempty"`      //The page that was opened or read.
	Signature string             `json:"signature,omitempty"` //The encrypted page of a read link.
	Error     *ServerToolError   `json:"error,omitempty"`     //The error of a failed call.
}

// ServerToolAction holds the arguments of a ServerToolCall.
type ServerToolAction struct {
	Type    string   `json:"type"`              //"search", "open_page", "find_in_page" or "read_link".
	Queries []string `json:"queries,omitzero"`  //The queries of a search. Empty for an image search.
	URL     string   `json:"url,omitempty"`     //The URL of a page.
	Pattern string   `json:"pattern,omitempty"` //The text to find in a page.
}

// ServerToolSource is a search result. The fields are for display only.
type ServerToolSource struct {
	Type        string  `json:"type"`
	URL         string  `json:"url"`
	Title       *string `json:"title"`
	Snippet     *string `json:"snippet"`
	SiteName    *string `json:"site_name"`
	SiteIcon    *string `json:"site_icon"`
	PublishedAt *string `json:"published_at"`
	ImageURL    string  `json:"image_url,omitempty"` //Set only by image searches.
}

// ServerToolPage is a page that was opened or read. The fields are for display only.
type ServerToolPage struct {
	URL         string  `json:"url"`
	Title       *string `json:"title"`
	PublishedAt *string `json:"published_at"`
}

// ServerToolError describes why a call failed.
type ServerToolError struct {
	Code string `json:"code"` //"url_not_accessible", "url_not_allowed" or "unavailable".
}

// ServerToolEvent reports the progress of the web tools in a stream.
type ServerToolEvent struct {
	Type string `json:"type"` //"step_reasoning_done", "call_started" or "call_completed".
	Step int    `json:"step"` //The number of the step.
	// Call is nil for "step_reasoning_done". On "call_completed" it holds the result and omits
	// the request fields, such as Kind and Action; match it to "call_started" by ID.
	Call *ServerToolCall `json:"call,omitempty"`
}

// Annotation is a citation in an answer.
type Annotation struct {
	Type        string       `json:"type"` //"url_citation".
	URLCitation *URLCitation `json:"url_citation,omitempty"`
}

// URLCitation links a range of the content to a page.
type URLCitation struct {
	URL        string `json:"url"`
	Title      string `json:"title"`       //The URL when the title is unknown.
	StartIndex int    `json:"start_index"` //Counted in Unicode code points, not bytes.
	EndIndex   int    `json:"end_index"`   //Counted in Unicode code points, not bytes.
}

// ServerToolUse counts the web tool calls of a request. The tools themselves are not billed.
type ServerToolUse struct {
	ToolSearch      int `json:"tool_search"`
	ToolFetch       int `json:"tool_fetch"`
	ToolImageSearch int `json:"tool_image_search"`
}
