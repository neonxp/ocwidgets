// Package model describes ocwidgets widget data and payloads.
package model

import (
	"bytes"
	"fmt"
	"html"
)

const (
	MaxHTMLBytes  = 200_000
	MaxTitleRunes = 120
)

// Input is the widget tools arguments.
type Input struct {
	HTML  string `json:"html" jsonschema:"Full widget HTML without html wrapper; scripts only as inline <script>; external URLs are blocked by sandbox policy"`
	Data  any    `json:"data,omitempty" jsonschema:"JSON data for the widget; available as window.__WIDGET_DATA__"`
	Title string `json:"title,omitempty" jsonschema:"Short widget name"`
}

// Output is the structured tools result readable by the viewer.
type Output struct {
	Title    string `json:"title" jsonschema:"Widget name"`
	Kind     string `json:"kind" jsonschema:"Render kind: html or template"`
	Template string `json:"template,omitempty" jsonschema:"Template name if used"`
	HTML     string `json:"html,omitempty" jsonschema:"HTML to render (show_widget only)"`
	Skeleton string `json:"skeleton,omitempty" jsonschema:"Resource URI of the skeleton; viewer loads it via resources/read"`
	Summary  string `json:"summary" jsonschema:"Brief text of what is shown"`
	Data     any    `json:"data,omitempty" jsonschema:"Widget data"`
}

// Text returns the text degradation of the result for clients without UI.
func (o Output) Text() string {
	if o.Template != "" {
		return fmt.Sprintf("Widget %q rendered from template %s. %s", html.EscapeString(o.Title), o.Template, o.Summary)
	}
	return fmt.Sprintf("Widget %q rendered. %s", html.EscapeString(o.Title), o.Summary)
}

// Validate checks widget HTML against common limits.
func Validate(name string, raw []byte) error {
	if len(bytes.TrimSpace(raw)) == 0 {
		return fmt.Errorf("%s: empty HTML", name)
	}
	if len(raw) > MaxHTMLBytes {
		return fmt.Errorf("%s: HTML exceeds the %d bytes limit", name, MaxHTMLBytes)
	}
	return nil
}
