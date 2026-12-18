// Package server assembles the ocwidgets MCP server: widget tools and ui:// resources.
package server

import (
	"context"
	"encoding/json"
	"fmt"

	"gitrepo.ru/neonxp/ocwidgets/internal/assets"
	"gitrepo.ru/neonxp/ocwidgets/internal/model"
	"gitrepo.ru/neonxp/ocwidgets/internal/view"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	// ViewerURI is the ui:// resource the host renders as the widget iframe.
	ViewerURI = "ui://ocwidgets/viewer"
	// UIMetaKey is the tool _meta key pointing the host at the ui resource.
	UIMetaKey = "ui"
	// UIMimeType is the ui resource MIME type per the MCP Apps spec.
	UIMimeType = "text/html;profile=mcp-app"
)

type showInput struct {
	HTML    string          `json:"html" jsonschema:"Full widget HTML without html wrapper; inline <script> (Alpine.js available) and <style> allowed; external URLs are blocked by sandbox policy"`
	Data    json.RawMessage `json:"data,omitempty" jsonschema:"JSON data; the widget receives it as window.__WIDGET_DATA__"`
	Title   string          `json:"title,omitempty" jsonschema:"Short widget name"`
	Summary string          `json:"summary" jsonschema:"1-2 sentences of what the user sees — text degradation for clients without UI"`
}

type renderInput struct {
	Template string `json:"template" jsonschema:"Template name; see list_templates tool and ocwidgets://templates resource"`
	Data     any    `json:"data,omitempty" jsonschema:"JSON data in the template shape (DataShape from list_templates)"`
	Title    string `json:"title,omitempty" jsonschema:"Short widget name"`
	Summary  string `json:"summary" jsonschema:"1-2 sentences of what the user sees"`
}

type fetchInput struct {
	URL string `json:"url" jsonschema:"Path to a JSON file or an http(s) URL"`
}

type fetchOutput struct {
	Data any `json:"data" jsonschema:"Parsed source JSON"`
}

type listOutput struct {
	Templates string `json:"templates" jsonschema:"Template catalog: names, descriptions, data shape"`
}

func uiMeta() mcp.Meta {
	return mcp.Meta{UIMetaKey: map[string]any{"resourceUri": ViewerURI}}
}

func viewerMeta() mcp.Meta {
	return mcp.Meta{UIMetaKey: map[string]any{
		"prefersBorder": false,
		"csp": map[string]any{
			"connectDomains":  []string{"https://tiles.openfreemap.org"},
			"resourceDomains": []string{"https://tiles.openfreemap.org"},
		},
	}}
}

// New creates a configured MCP server.
func New(version string) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "ocwidgets", Version: version}, &mcp.ServerOptions{
		Instructions: "This server renders interactive widgets right in the chat: chart, dashboard, checklist, progress bars, event feed, map. When the user asks to visualize data (a plot, a status list, progress, a map), prefer a widget over plain text: widget_chart — line chart: trend, comparison of numeric series; widget_dashboard — KPI metric cards, live jsonpath-bound dashboard; widget_status — ok/fail checklist, results; widget_bars — progress bars, shares, fill levels; widget_timeline — events, history, stages; widget_map — OSM map: points, addresses, geolocation, geojson; widget_heatmap — activity matrix, peak hours; widget_gauge — 0..100 dials: coverage, load, SLA; widget_funnel — funnel and stage conversion; widget_stepper — pipeline steps done/active/failed; widget_canvas — jsoncanvas board: flowcharts, mindmaps, links; show_widget — custom HTML when templates do not fit. Leave tables and diffs to markdown and the built-in viewer — OpenCode renders them better. Use the native question tool for user input. Every tool requires the summary argument: 1-2 sentences of what the user sees (text degradation).",
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "show_widget",
		Title:       "Show HTML widget",
		Description: "Render your own HTML widget right in the chat (Alpine.js available). Use when the stock widget_chart/widget_dashboard/widget_status/widget_bars/widget_timeline/widget_map templates do not fit; prefer widget_* for common screens. Before the first call read the ocwidgets://manual resource — Alpine syntax, the ocwidgets.callTool bridge and sandbox limits.",
		Meta:        uiMeta(),
		InputSchema: json.RawMessage(`{"type":"object","properties":{
			"html":{"type":"string","description":"Full widget HTML without html wrapper; inline <script> (Alpine.js available) and <style>; external URLs are blocked by sandbox policy"},
			"data":{"description":"JSON data; the widget receives it as window.__WIDGET_DATA__"},
			"title":{"type":"string","description":"Short widget name"},
			"summary":{"type":"string","description":"1-2 sentences of what the user sees — text degradation for clients without UI"}},
			"required":["html","summary"]}`),
	}, func(_ context.Context, _ *mcp.CallToolRequest, in showInput) (*mcp.CallToolResult, model.Output, error) {
		if err := model.Validate("show_widget", []byte(in.HTML)); err != nil {
			return nil, model.Output{}, err
		}
		return nil, model.Output{
			Title:   in.Title,
			Kind:    "html",
			HTML:    in.HTML,
			Summary: in.Summary,
			Data:    in.Data,
		}, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "render_template",
		Title:       "Render widget from template",
		Description: "Build a widget from a template and JSON data: dashboard, status, bars, chart, timeline, map. Prefer the typed widget_* tools instead.",
		Meta:        uiMeta(),
	}, func(ctx context.Context, req *mcp.CallToolRequest, in renderInput) (*mcp.CallToolResult, model.Output, error) {
		if _, err := view.Lookup(in.Template); err != nil {
			return nil, model.Output{}, err
		}
		if view.IsStatic(in.Template) {
			raw, err := json.Marshal(in.Data)
			if err != nil {
				return nil, model.Output{}, err
			}
			if len(raw) > model.MaxHTMLBytes {
				return nil, model.Output{}, fmt.Errorf("render_template: data exceeds the %d bytes limit", model.MaxHTMLBytes)
			}
			html, err := view.RenderHTML(in.Template, raw)
			if err != nil {
				return nil, model.Output{}, err
			}
			if err := model.Validate("render_template", []byte(html)); err != nil {
				return nil, model.Output{}, err
			}
			return nil, model.Output{
				Title:    in.Title,
				Kind:     "html",
				Template: in.Template,
				HTML:     html,
				Summary:  in.Summary,
			}, nil
		}
		if b, err := json.Marshal(in.Data); err == nil && len(b) > model.MaxHTMLBytes {
			return nil, model.Output{}, fmt.Errorf("render_template: data exceeds the %d bytes limit", model.MaxHTMLBytes)
		}
		return nil, model.Output{
			Title:    in.Title,
			Kind:     "template",
			Template: in.Template,
			Skeleton: "ocwidgets://skeletons/" + in.Template,
			Summary:  in.Summary,
			Data:     in.Data,
		}, nil
	})

	addWidgets(s)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "fetch_json",
		Title:       "Read JSON source",
		Description: "Read JSON from a path or URL for live widgets (called from the iframe through the bridge). Local files are forbidden in saas mode.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in fetchInput) (*mcp.CallToolResult, fetchOutput, error) {
		b, err := loadBytes(in.URL, sessionBase(ctx, req.Session))
		if err != nil {
			return nil, fetchOutput{}, err
		}
		var v any
		if err := json.Unmarshal(b, &v); err != nil {
			return nil, fetchOutput{}, fmt.Errorf("%s: %w", in.URL, err)
		}
		return nil, fetchOutput{Data: v}, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_templates",
		Title:       "List templates",
		Description: "Template catalog with each data shape. Read before render_template/widget_* for unfamiliar templates.",
	}, func(_ context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, listOutput, error) {
		return nil, listOutput{Templates: view.List()}, nil
	})

	s.AddResource(&mcp.Resource{
		URI:         ViewerURI,
		Name:        "ocwidgets viewer",
		MIMEType:    UIMimeType,
		Description: "Widget render shell (the host injects it into the iframe).",
		Meta:        viewerMeta(),
	}, func(_ context.Context, _ *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{
			{URI: ViewerURI, MIMEType: UIMimeType, Text: assets.HTML(),
				Meta: viewerMeta()},
		}}, nil
	})

	s.AddResource(&mcp.Resource{
		URI:         "ocwidgets://templates",
		Name:        "Template catalog",
		MIMEType:    "text/markdown",
		Description: "Template names, descriptions and data shapes — for render_template.",
	}, func(_ context.Context, _ *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{
			{URI: "ocwidgets://templates", MIMEType: "text/markdown", Text: view.List()},
		}}, nil
	})

	s.AddResource(&mcp.Resource{
		URI:         "ocwidgets://manual",
		Name:        "Widget manual",
		MIMEType:    "text/markdown",
		Description: "How an agent writes custom HTML for show_widget: Alpine, the bridge, data, CSS, sandbox limits. Read before the first show_widget.",
	}, func(_ context.Context, _ *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{
			{URI: "ocwidgets://manual", MIMEType: "text/markdown", Text: assets.AlpineManual},
		}}, nil
	})

	for _, d := range view.Registry {
		uri := "ocwidgets://templates/" + d.Name
		if !view.IsStatic(d.Name) {
			skelURI := "ocwidgets://skeletons/" + d.Name
			s.AddResource(&mcp.Resource{
				URI:         skelURI,
				Name:        "Skeleton: " + d.Name,
				MIMEType:    "text/html",
				Description: "HTML skeleton of template " + d.Name + " for the viewer.",
			}, func(_ context.Context, _ *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
				skel, err := view.Get(d.Name)
				if err != nil {
					return nil, err
				}
				return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{
					{URI: skelURI, MIMEType: "text/html", Text: skel},
				}}, nil
			})
		}
		s.AddResource(&mcp.Resource{
			URI:         uri,
			Name:        "Template: " + d.Name,
			MIMEType:    "text/markdown",
			Description: d.Description,
		}, func(_ context.Context, _ *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
			text := fmt.Sprintf("# %s\n\n%s\n\n## Data shape\n\n```json\n%s\n```\n", d.Name, d.Description, d.DataShape)
			if !view.IsStatic(d.Name) {
				skel, err := view.Get(d.Name)
				if err != nil {
					return nil, err
				}
				text += fmt.Sprintf("\n## Skeleton\n\n```html\n%s\n```\n", skel)
			}
			return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{
				{URI: uri, MIMEType: "text/markdown", Text: text},
			}}, nil
		})
	}

	return s
}
