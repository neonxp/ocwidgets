package view

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"gitrepo.ru/neonxp/ocwidgets/internal/model"
	"gitrepo.ru/neonxp/ocwidgets/internal/view/template"

	"github.com/a-h/templ"
)

// IsStatic reports templates rendered server-side into final HTML (no Alpine).
func IsStatic(name string) bool {
	_, ok := staticRenderers[name]
	return ok
}

// RenderHTML builds final static template HTML from tool JSON data.
func RenderHTML(name string, raw json.RawMessage) (string, error) {
	f, ok := staticRenderers[name]
	if !ok {
		return "", fmt.Errorf("static template %q not found", name)
	}
	return f(raw)
}

var staticRenderers = map[string]func(json.RawMessage) (string, error){
	"dashboard": func(raw json.RawMessage) (string, error) {
		var d model.DashboardData
		if err := json.Unmarshal(raw, &d); err != nil {
			return "", err
		}
		return renderString(template.DashboardView(d))
	},
	"status": func(raw json.RawMessage) (string, error) {
		var d model.StatusData
		if err := json.Unmarshal(raw, &d); err != nil {
			return "", err
		}
		return renderString(template.StatusView(d.Title, d.Items))
	},
	"bars": func(raw json.RawMessage) (string, error) {
		var d model.BarsData
		if err := json.Unmarshal(raw, &d); err != nil {
			return "", err
		}
		return renderString(template.BarsView(d.Title, d.Bars))
	},
	"timeline": func(raw json.RawMessage) (string, error) {
		var d model.TimelineData
		if err := json.Unmarshal(raw, &d); err != nil {
			return "", err
		}
		return renderString(template.TimelineView(d.Title, d.Items))
	},
	"heatmap": func(raw json.RawMessage) (string, error) {
		var d model.HeatmapData
		if err := json.Unmarshal(raw, &d); err != nil {
			return "", err
		}
		return renderString(template.HeatmapView(d.Title, d.Cols, d.Rows))
	},
	"gauge": func(raw json.RawMessage) (string, error) {
		var d model.GaugeData
		if err := json.Unmarshal(raw, &d); err != nil {
			return "", err
		}
		return renderString(template.GaugeView(d.Title, d.Gauges))
	},
	"funnel": func(raw json.RawMessage) (string, error) {
		var d model.FunnelData
		if err := json.Unmarshal(raw, &d); err != nil {
			return "", err
		}
		return renderString(template.FunnelView(d.Title, d.Stages))
	},
	"stepper": func(raw json.RawMessage) (string, error) {
		var d model.StepperData
		if err := json.Unmarshal(raw, &d); err != nil {
			return "", err
		}
		return renderString(template.StepperView(d.Title, d.Steps))
	},
}

func renderString(c templ.Component) (string, error) {
	var sb strings.Builder
	if err := c.Render(context.Background(), &sb); err != nil {
		return "", err
	}
	return sb.String(), nil
}
