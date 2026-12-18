package model

// Card is a dashboard metric card.
type Card struct {
	Label string `json:"label" jsonschema:"Card caption"`
	Value string `json:"value" jsonschema:"Big value"`
	Tone  string `json:"tone,omitempty" jsonschema:"good or bad — value highlight"`
	Note  string `json:"note,omitempty" jsonschema:"Small note line"`
}

// Bind ties a value to a jsonpath expression in the source.
type Bind struct {
	Source string `json:"source" jsonschema:"Source name from sources"`
	Path   string `json:"path" jsonschema:"Jsonpath like $.a.b[0].c or $.list[*].temp"`
	Labels string `json:"labels,omitempty" jsonschema:"For sparkline: jsonpath of the parallel X-labels array e.g. $.list[*].hour"`
}

// DashCell is a live dashboard cell: static value or bind.
type DashCell struct {
	Type   string   `json:"type,omitempty" jsonschema:"card|gauge|sparkline|bar|table; empty = card"`
	Label  string   `json:"label" jsonschema:"Caption"`
	Value  any      `json:"value,omitempty" jsonschema:"Static value"`
	Bind   *Bind    `json:"bind,omitempty" jsonschema:"Binding to a source; overrides value"`
	Unit   string   `json:"unit,omitempty" jsonschema:"Units appended to the value"`
	Tone   string   `json:"tone,omitempty" jsonschema:"good|bad — highlight"`
	Note   string   `json:"note,omitempty" jsonschema:"Small note line"`
	Color  string   `json:"color,omitempty" jsonschema:"CSS color for gauge/bar/sparkline"`
	Max    *float64 `json:"max,omitempty" jsonschema:"Upper bound for gauge/bar; default 100"`
	Format string   `json:"format,omitempty" jsonschema:"Digits after the decimal point e.g. 1"`
	Cols   string   `json:"cols,omitempty" jsonschema:"For table: comma-separated column list; all by default"`
	Span   int      `json:"span,omitempty" jsonschema:"Card width in grid columns; table spans full width by default"`
}

// StatusItem is a checklist entry with a state.
type StatusItem struct {
	Label string `json:"label" jsonschema:"Check name"`
	State string `json:"state" jsonschema:"ok|pass|fail|error"`
	Note  string `json:"note,omitempty" jsonschema:"Note/detail"`
}

// Bar is a horizontal fill bar.
type Bar struct {
	Label string  `json:"label" jsonschema:"Caption"`
	Pct   float64 `json:"pct" jsonschema:"Fill 0..100"`
	Value string  `json:"value,omitempty" jsonschema:"Text value at the right"`
	Color string  `json:"color,omitempty" jsonschema:"CSS bar color"`
}

// TimelineItem is a feed event.
type TimelineItem struct {
	Label string `json:"label" jsonschema:"Event"`
	State string `json:"state,omitempty" jsonschema:"ok|done|fail|error|active|pending"`
	Time  string `json:"time,omitempty" jsonschema:"Time label"`
	Note  string `json:"note,omitempty" jsonschema:"Detail"`
}

// DashboardData is the data shape of the dashboard template.
type DashboardData struct {
	Title    string            `json:"title,omitempty"`
	Subtitle string            `json:"subtitle,omitempty"`
	Body     string            `json:"body,omitempty"`
	Cards    []Card            `json:"cards,omitempty"`
	Sources  map[string]string `json:"sources,omitempty"`
	Cells    []DashCell        `json:"cells,omitempty"`
	Refresh  int               `json:"refresh,omitempty"`
}

// StatusData is the data shape of the status template.
type StatusData struct {
	Title string       `json:"title,omitempty"`
	Items []StatusItem `json:"items"`
}

// BarsData is the data shape of the bars template.
type BarsData struct {
	Title string `json:"title,omitempty"`
	Bars  []Bar  `json:"bars"`
}

// TimelineData is the data shape of the timeline template.
type TimelineData struct {
	Title string         `json:"title,omitempty"`
	Items []TimelineItem `json:"items"`
}

// MapMarker is a point on the map.
type MapMarker struct {
	Lng   float64 `json:"lng" jsonschema:"Longitude"`
	Lat   float64 `json:"lat" jsonschema:"Latitude"`
	Label string  `json:"label,omitempty" jsonschema:"Popup caption"`
	Color string  `json:"color,omitempty" jsonschema:"CSS marker color"`
}

// HeatRow is a row of the heat matrix.
type HeatRow struct {
	Label  string    `json:"label" jsonschema:"Row caption"`
	Values []float64 `json:"values" jsonschema:"Cell values; color scales by matrix max"`
}

// HeatmapData is the data shape of the heatmap template.
type HeatmapData struct {
	Title string    `json:"title,omitempty"`
	Cols  []string  `json:"cols,omitempty"`
	Rows  []HeatRow `json:"rows"`
}

// Gauge is a circular 0..100 indicator.
type Gauge struct {
	Label string  `json:"label" jsonschema:"Caption"`
	Value float64 `json:"value" jsonschema:"Value 0..100"`
	Note  string  `json:"note,omitempty" jsonschema:"Extra line under the number"`
	Color string  `json:"color,omitempty" jsonschema:"CSS arc color"`
}

// GaugeData is the data shape of the gauge template.
type GaugeData struct {
	Title  string  `json:"title,omitempty"`
	Gauges []Gauge `json:"gauges"`
}

// FunnelStage is a funnel stage.
type FunnelStage struct {
	Label string  `json:"label" jsonschema:"Stage name"`
	Value float64 `json:"value" jsonschema:"Value (conversion is computed against the first stage)"`
}

// FunnelData is the data shape of the funnel template.
type FunnelData struct {
	Title  string        `json:"title,omitempty"`
	Stages []FunnelStage `json:"stages"`
}

// Step is a pipeline step.
type Step struct {
	Label string `json:"label" jsonschema:"Step name"`
	State string `json:"state" jsonschema:"done|active|failed|pending"`
	Note  string `json:"note,omitempty" jsonschema:"Timing or note"`
}

// StepperData is the data shape of the stepper template.
type StepperData struct {
	Title string `json:"title,omitempty"`
	Steps []Step `json:"steps"`
}

// MapData is the data shape of the map template.
type MapData struct {
	Title   string      `json:"title,omitempty"`
	Center  []float64   `json:"center,omitempty"`
	Zoom    *float64    `json:"zoom,omitempty"`
	Markers []MapMarker `json:"markers"`
}

// CanvasNode is a jsoncanvas node (Obsidian JSON Canvas 1.0 format).
type CanvasNode struct {
	ID     string  `json:"id,omitempty" jsonschema:"Identifier; generated if empty"`
	Type   string  `json:"type,omitempty" jsonschema:"text|file|link|group; default text"`
	X      float64 `json:"x,omitempty" jsonschema:"X coordinate; without coordinates auto grid layout"`
	Y      float64 `json:"y,omitempty" jsonschema:"Y coordinate"`
	Width  float64 `json:"width,omitempty" jsonschema:"Width; default 250"`
	Height float64 `json:"height,omitempty" jsonschema:"Height; default 120"`
	Text   string  `json:"text,omitempty" jsonschema:"Text for type=text in markdown"`
	Label  string  `json:"label,omitempty" jsonschema:"Caption for type=group"`
	File   string  `json:"file,omitempty" jsonschema:"File path for type=file"`
	URL    string  `json:"url,omitempty" jsonschema:"Link for type=link"`
	Color  string  `json:"color,omitempty" jsonschema:"1..6 Obsidian palette or CSS color"`
}

// CanvasEdge is a link between jsoncanvas nodes.
type CanvasEdge struct {
	FromNode string `json:"fromNode" jsonschema:"Source node id"`
	ToNode   string `json:"toNode" jsonschema:"Target node id"`
	FromSide string `json:"fromSide,omitempty" jsonschema:"top|right|bottom|left; nearest side by default"`
	ToSide   string `json:"toSide,omitempty" jsonschema:"top|right|bottom|left"`
	Label    string `json:"label,omitempty" jsonschema:"Label at the middle of the edge"`
	Color    string `json:"color,omitempty" jsonschema:"1..6 Obsidian palette or CSS color"`
}
