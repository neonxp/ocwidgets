package server

import (
	"context"
	"encoding/json"
	"fmt"

	"gitrepo.ru/neonxp/ocwidgets/internal/model"
	"gitrepo.ru/neonxp/ocwidgets/internal/view"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type dashboardIn struct {
	Title    string            `json:"title,omitempty" jsonschema:"Widget title"`
	Subtitle string            `json:"subtitle,omitempty" jsonschema:"Subtitle"`
	Cards    []model.Card      `json:"cards,omitempty" jsonschema:"Static metric cards"`
	Body     string            `json:"body,omitempty" jsonschema:"HTML block under the grid without html wrapper"`
	Sources  map[string]string `json:"sources,omitempty" jsonschema:"Named JSON sources of the live dashboard: name -> file path or http(s) URL"`
	Cells    []model.DashCell  `json:"cells,omitempty" jsonschema:"Live dashboard cells; presence enables live mode"`
	Refresh  *int              `json:"refresh,omitempty" jsonschema:"Live cells auto-refresh interval in seconds; 0 — no refresh"`
	Summary  string            `json:"summary" jsonschema:"1-2 sentences of what the user sees"`
}

type canvasIn struct {
	Title   string             `json:"title,omitempty" jsonschema:"Widget title"`
	Nodes   []model.CanvasNode `json:"nodes" jsonschema:"Canvas nodes"`
	Edges   []model.CanvasEdge `json:"edges,omitempty" jsonschema:"Edges between nodes"`
	Summary string             `json:"summary" jsonschema:"1-2 sentences of what the user sees"`
}

type statusIn struct {
	Title   string             `json:"title,omitempty" jsonschema:"Title"`
	Items   []model.StatusItem `json:"items" jsonschema:"Checklist items"`
	Summary string             `json:"summary" jsonschema:"1-2 sentences of what the user sees"`
}

type barsIn struct {
	Title   string      `json:"title,omitempty" jsonschema:"Title"`
	Bars    []model.Bar `json:"bars" jsonschema:"Bars"`
	Summary string      `json:"summary" jsonschema:"1-2 sentences of what the user sees"`
}

type wSeries struct {
	Label  string    `json:"label" jsonschema:"Series name"`
	Points []float64 `json:"points" jsonschema:"Numeric points of the series"`
	Color  string    `json:"color,omitempty" jsonschema:"CSS line color"`
}

type chartIn struct {
	Title   string    `json:"title,omitempty" jsonschema:"Title"`
	Series  []wSeries `json:"series" jsonschema:"Chart line series"`
	XLabels []string  `json:"xLabels,omitempty" jsonschema:"X axis point labels (hours, dates, categories); indices by default"`
	Unit    string    `json:"unit,omitempty" jsonschema:"Units, e.g. °C"`
	Summary string    `json:"summary" jsonschema:"1-2 sentences of what the user sees"`
}

type timelineIn struct {
	Title   string               `json:"title,omitempty" jsonschema:"Title"`
	Items   []model.TimelineItem `json:"items" jsonschema:"Events top to bottom"`
	Summary string               `json:"summary" jsonschema:"1-2 sentences of what the user sees"`
}

type mapIn struct {
	Title   string            `json:"title,omitempty" jsonschema:"Title"`
	Center  []float64         `json:"center,omitempty" jsonschema:"Center [lng,lat]; fits markers and geojson by default"`
	Zoom    *float64          `json:"zoom,omitempty" jsonschema:"Zoom 0..20; fits content by default"`
	Markers []model.MapMarker `json:"markers,omitempty" jsonschema:"Map markers"`
	GeoJSON map[string]any    `json:"geojson,omitempty" jsonschema:"GeoJSON (FeatureCollection/Feature/Geometry): polygons and lines become layers, Points become markers; color and label/name properties set color and popup"`
	Summary string            `json:"summary" jsonschema:"1-2 sentences of what the user sees"`
}

type heatmapIn struct {
	Title   string          `json:"title,omitempty" jsonschema:"Title"`
	Cols    []string        `json:"cols,omitempty" jsonschema:"Column labels (days, hours)"`
	Rows    []model.HeatRow `json:"rows" jsonschema:"Matrix rows with values"`
	Summary string          `json:"summary" jsonschema:"1-2 sentences of what the user sees"`
}

type gaugeIn struct {
	Title   string        `json:"title,omitempty" jsonschema:"Title"`
	Gauges  []model.Gauge `json:"gauges" jsonschema:"Circular 0..100 indicators"`
	Summary string        `json:"summary" jsonschema:"1-2 sentences of what the user sees"`
}

type funnelIn struct {
	Title   string              `json:"title,omitempty" jsonschema:"Title"`
	Stages  []model.FunnelStage `json:"stages" jsonschema:"Funnel stages top to bottom"`
	Summary string              `json:"summary" jsonschema:"1-2 sentences of what the user sees"`
}

type stepperIn struct {
	Title   string       `json:"title,omitempty" jsonschema:"Title"`
	Steps   []model.Step `json:"steps" jsonschema:"Pipeline steps left to right"`
	Summary string       `json:"summary" jsonschema:"1-2 sentences of what the user sees"`
}

func addWidgets(s *mcp.Server) {
	addWidget[dashboardIn](s, "dashboard", "Chat dashboard widget", "Metric cards: static cards or live cells. sources are named JSON files/URLs (path or http), cells are card|gauge|sparkline|bar|table with a static value or bind:{source,path} (jsonpath $.a.b[0].c, $.list[*].temp); refresh is the live cells auto-refresh in seconds. Use for summary, overview, system state, metric monitoring.")
	addWidget[statusIn](s, "status", "Chat checklist widget", "Ok/fail status list with notes rendered in the chat. Use for statuses, results, done and not done.")
	addWidget[barsIn](s, "bars", "Chat progress bars widget", "Horizontal 0..100 bars rendered in the chat. Use for progress, shares, fill level, usage.")
	addWidget[chartIn](s, "chart", "Chat chart widget", "Interactive line chart of point series right in the chat: zoom, pan, hover tooltips, legend. Use for a chart, trend, comparison of numeric series.")
	addWidget[timelineIn](s, "timeline", "Chat timeline widget", "Vertical chronology with colored state dots in the chat. Use for events, history, stages.")
	addWidget[mapIn](s, "map", "Chat map widget", "Interactive OpenStreetMap with markers and GeoJSON (polygons, lines, points) with popups: zoom, drag, dark theme. Use for showing on a map, routes, points, addresses, geolocation.", mapCSPMeta())
	addWidget[heatmapIn](s, "heatmap", "Chat heatmap widget", "Rows x columns matrix with color intensity by value. Use for a heat map, activity matrix, peak hours, day/hour distribution.")
	addWidget[gaugeIn](s, "gauge", "Chat gauges widget", "Circular 0..100 dials. Use for test coverage, load, SLA, readiness percent — more visual than bars.")
	addWidget[funnelIn](s, "funnel", "Chat funnel widget", "Stepped funnel of stages with conversion between neighbors. Use for a funnel, conversion, stage dropoff.")
	addWidget[stepperIn](s, "stepper", "Chat stepper widget", "Horizontal steps with done/active/failed/pending states and timings. Use for build, deploy, onboarding stages, multi-step progress.")
	addWidget[canvasIn](s, "canvas", "Chat jsoncanvas board", "Interactive Obsidian JSON Canvas style board: text/file/link/group cards and curved arrow edges, pan/zoom/pinch, auto layout without coordinates. Use for flowchart, mindmap, relation map, free-form diagram.")
}

func mapCSPMeta() mcp.Meta {
	m := uiMeta()
	ui, _ := m[UIMetaKey].(map[string]any)
	ui["csp"] = map[string]any{
		"connectDomains":  []string{"https://tiles.openfreemap.org"},
		"resourceDomains": []string{"https://tiles.openfreemap.org"},
	}
	return m
}

func addWidget[In any](s *mcp.Server, name, title, desc string, extra ...mcp.Meta) {
	if !view.IsStatic(name) {
		if _, err := view.Get(name); err != nil {
			panic(fmt.Sprintf("ocwidgets: no template %s: %v", name, err))
		}
	}
	m := uiMeta()
	for _, e := range extra {
		for k, v := range e {
			if k == UIMetaKey {
				em, _ := v.(map[string]any)
				mm, _ := m[k].(map[string]any)
				for kk, vv := range em {
					mm[kk] = vv
				}
				continue
			}
			m[k] = v
		}
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "widget_" + name,
		Title:       title,
		Description: desc + " Always fill summary — it is the text degradation for clients without UI.",
		Meta:        m,
	}, func(ctx context.Context, req *mcp.CallToolRequest, in In) (*mcp.CallToolResult, model.Output, error) {
		b, err := json.Marshal(in)
		if err != nil {
			return nil, model.Output{}, err
		}
		if len(b) > model.MaxHTMLBytes {
			return nil, model.Output{}, fmt.Errorf("widget_%s: data exceeds the %d bytes limit", name, model.MaxHTMLBytes)
		}
		var m map[string]any
		if err := json.Unmarshal(b, &m); err != nil {
			return nil, model.Output{}, err
		}
		summary, _ := m["summary"].(string)
		widgetTitle, _ := m["title"].(string)
		if view.IsStatic(name) {
			html, err := view.RenderHTML(name, b)
			if err != nil {
				return nil, model.Output{}, fmt.Errorf("widget_%s: %w", name, err)
			}
			if err := model.Validate("widget_"+name, []byte(html)); err != nil {
				return nil, model.Output{}, err
			}
			return nil, model.Output{
				Title:    widgetTitle,
				Kind:     "html",
				Template: name,
				HTML:     html,
				Summary:  summary,
			}, nil
		}
		delete(m, "summary")
		return nil, model.Output{
			Title:    widgetTitle,
			Kind:     "template",
			Template: name,
			Skeleton: "ocwidgets://skeletons/" + name,
			Summary:  summary,
			Data:     m,
		}, nil
	})
}
