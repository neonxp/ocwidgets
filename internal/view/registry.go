// Package view renders widgets: server-side templ components and Alpine skeletons.
package view

import (
	"embed"
	"fmt"
	"sort"
	"strings"
)

//go:embed skeletons/*.html
var skeletons embed.FS

// Doc describes a template for resources and the list_templates listing.
type Doc struct {
	Name        string
	Description string
	DataShape   string
}

// Registry holds all available templates.
var Registry = []Doc{
	{"dashboard", "Metric cards: static cards or live cells (card|gauge|sparkline|bar|table) bound by jsonpath from sources with refresh",
		`{"title":"","subtitle":"","cards":[{"label":"","value":"","tone":"good|bad","note":""}],"sources":{"name":"path or https://...json"},"cells":[{"type":"card|gauge|sparkline|bar|table","label":"","value":0,"bind":{"source":"name","path":"$.a.b[0].c","labels":"$.list[*].hour"},"unit":"","max":100,"format":"1","cols":"field1,field2","span":2}],"refresh":60,"body":"<html>"}`},
	{"status", "Ok/fail status list with notes — checklists, runs, health",
		`{"title":"","items":[{"label":"","state":"ok|fail","note":""}]}`},
	{"bars", "Horizontal progress bars with captions and values",
		`{"title":"","bars":[{"label":"","pct":0,"value":"","color":""}]}`},
	{"chart", "Interactive line chart: wheel zoom, pan, hover tooltips, legend",
		`{"title":"","series":[{"label":"","points":[1,2,3],"color":""}],"xLabels":["00","01"],"unit":"°C"}`},
	{"timeline", "Vertical event feed with colored state dots (ok/fail/active) and time",
		`{"title":"","items":[{"label":"","state":"ok|fail|active|pending","time":"","note":""}]}`},
	{"map", "Interactive OSM map (MapLibre): markers and GeoJSON (polygons, lines, points) with popups, dark theme follows the chat",
		`{"title":"","center":[lng,lat],"zoom":12,"markers":[{"lng":0,"lat":0,"label":"","color":""}],"geojson":{"type":"FeatureCollection","features":[]}}`},
	{"heatmap", "Heat matrix: color intensity by value, rows x columns",
		`{"title":"","cols":["Mon","Tue"],"rows":[{"label":"","values":[1,2]}]}`},
	{"gauge", "Circular 0..100 dials: coverage, load, SLA",
		`{"title":"","gauges":[{"label":"","value":0,"note":"","color":""}]}`},
	{"funnel", "Stage funnel with conversion between neighboring steps",
		`{"title":"","stages":[{"label":"","value":0}]}`},
	{"stepper", "Pipeline steps (done/active/failed/pending) with timings",
		`{"title":"","steps":[{"label":"","state":"done|active|failed|pending","note":""}]}`},
	{"canvas", "Obsidian JSON Canvas board: text|file|link|group cards and curved arrow edges, pan/zoom, auto layout",
		`{"title":"","nodes":[{"id":"a","type":"text|file|link|group","x":0,"y":0,"width":250,"height":120,"text":"","label":"","file":"","url":"","color":"1..6"}],"edges":[{"fromNode":"a","toNode":"b","fromSide":"top|right|bottom|left","toSide":"","fromEnd":"none|arrow","toEnd":"none|arrow","label":"","color":"1..6"}]}`},
}

// Lookup returns a template description by name.
func Lookup(name string) (Doc, error) {
	for _, d := range Registry {
		if d.Name == name {
			return d, nil
		}
	}
	return Doc{}, fmt.Errorf("unknown template %q, available: %s", name, strings.Join(names(), ", "))
}

// Get returns the dynamic template HTML skeleton by name.
func Get(name string) (string, error) {
	if IsStatic(name) {
		return "", fmt.Errorf("template %s renders on the server, no skeleton", name)
	}
	for _, d := range Registry {
		if d.Name == name {
			b, err := skeletons.ReadFile("skeletons/" + name + ".html")
			if err != nil {
				return "", fmt.Errorf("template %s: %w", name, err)
			}
			return string(b), nil
		}
	}
	return "", fmt.Errorf("unknown template %q, available: %s", name, strings.Join(names(), ", "))
}

// List formats the template catalog for the tool text result.
func List() string {
	var sb strings.Builder
	for _, d := range Registry {
		fmt.Fprintf(&sb, "- %s — %s\n  data: %s\n", d.Name, d.Description, d.DataShape)
	}
	return sb.String()
}

func names() []string {
	out := make([]string, 0, len(Registry))
	for _, d := range Registry {
		out = append(out, d.Name)
	}
	sort.Strings(out)
	return out
}
