package server_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"gitrepo.ru/neonxp/ocwidgets/internal/server"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func connect(t *testing.T) (*mcp.ClientSession, *mcp.ServerSession) {
	t.Helper()
	ctx := context.Background()
	cs, ss := mcp.NewInMemoryTransports()
	srv := server.New("test")
	sess, err := srv.Connect(ctx, ss, nil)
	if err != nil {
		t.Fatal(err)
	}
	cli := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "test"}, nil)
	csess, err := cli.Connect(ctx, cs, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { csess.Close(); sess.Close() })
	return csess, sess
}

func callOutput(t *testing.T, cs *mcp.ClientSession, tool string, args map[string]any) (serverOutput, *mcp.CallToolResult) {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: tool, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	var out serverOutput
	if res.StructuredContent != nil {
		b, _ := json.Marshal(res.StructuredContent)
		if err := json.Unmarshal(b, &out); err != nil {
			t.Fatalf("structuredContent %v: %v", res.StructuredContent, err)
		}
	}
	return out, res
}

type serverOutput struct {
	Title    string          `json:"title"`
	Kind     string          `json:"kind"`
	Template string          `json:"template"`
	HTML     string          `json:"html"`
	Skeleton string          `json:"skeleton"`
	Summary  string          `json:"summary"`
	Data     json.RawMessage `json:"data"`
}

func TestShowWidget(t *testing.T) {
	cs, _ := connect(t)
	out, res := callOutput(t, cs, "show_widget", map[string]any{
		"html":    "<b>привет</b><script>x=1</script>",
		"title":   "Тест",
		"summary": "жирное приветствие",
		"data":    map[string]any{"a": 1},
	})
	if out.Kind != "html" || out.HTML == "" {
		t.Fatalf("kind=%q html=%q", out.Kind, out.HTML)
	}
	if res.IsError {
		t.Fatal("IsError")
	}
	if len(res.Content) == 0 || !strings.Contains(res.Content[0].(*mcp.TextContent).Text, "Тест") {
		t.Fatalf("нет текстовой деградации: %v", res.Content)
	}
}

func TestShowWidgetRejectsEmpty(t *testing.T) {
	cs, _ := connect(t)
	_, res := callOutput(t, cs, "show_widget", map[string]any{"html": "   ", "summary": "x"})
	if !res.IsError {
		t.Fatal("пустой html должен быть ошибкой")
	}
}

func TestRenderTemplate(t *testing.T) {
	cs, _ := connect(t)
	out, res := callOutput(t, cs, "render_template", map[string]any{
		"template": "dashboard",
		"title":    "Мониторинг",
		"summary":  "карточки метрик",
		"data":     map[string]any{"title": "M", "cards": []any{map[string]any{"label": "cpu", "value": "42%", "tone": "good"}}},
	})
	if res.IsError || out.Kind != "html" || out.Template != "dashboard" {
		t.Fatalf("%+v err=%v", out, res.IsError)
	}
	if out.Skeleton != "" || !strings.Contains(out.HTML, `<p style="margin:0;font-size:1.6rem" class="oc-good">42%`) {
		t.Fatalf("html=%q skeleton=%q", out.HTML, out.Skeleton)
	}
	if strings.Contains(out.HTML, "x-data") {
		t.Fatal("серверный рендер не должен содержать alpine-директив")
	}
}

func TestRenderTemplateDynamic(t *testing.T) {
	cs, _ := connect(t)
	out, res := callOutput(t, cs, "render_template", map[string]any{
		"template": "chart",
		"title":    "t",
		"summary":  "график",
		"data":     map[string]any{"series": []any{map[string]any{"label": "a", "points": []any{1, 2}}}},
	})
	if res.IsError || out.Kind != "template" || out.Template != "chart" {
		t.Fatalf("%+v err=%v", out, res.IsError)
	}
	read, err := cs.ReadResource(context.Background(), &mcp.ReadResourceParams{URI: out.Skeleton})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(read.Contents[0].Text, "x-data") {
		t.Fatal("скелет-ресурс не содержит alpine")
	}
}

func TestWidgetDashboard(t *testing.T) {
	cs, _ := connect(t)
	out, res := callOutput(t, cs, "widget_dashboard", map[string]any{
		"title":   "Мониторинг",
		"summary": "карточки метрик",
		"cards":   []any{map[string]any{"label": "cpu", "value": "42%", "tone": "good"}},
	})
	if res.IsError || out.Kind != "html" || out.Template != "dashboard" {
		t.Fatalf("%+v err=%v", out, res.IsError)
	}
	if !strings.Contains(out.HTML, `class="oc-good"`) || strings.Contains(out.HTML, "x-data") {
		t.Fatalf("html=%q", out.HTML)
	}
	if out.Summary != "карточки метрик" {
		t.Fatalf("summary=%q", out.Summary)
	}
	if out.Data != nil {
		t.Fatalf("data для статики не нужен: %v", string(out.Data))
	}
}

func TestWidgetDashboardSchemaRejectsBadType(t *testing.T) {
	cs, _ := connect(t)
	_, res := callOutput(t, cs, "widget_bars", map[string]any{
		"summary": "x",
		"bars":    []any{map[string]any{"label": "a", "pct": "не число"}},
	})
	if !res.IsError {
		t.Fatal("нечисловой pct должен отклоняться схемой")
	}
}

func TestRenderTemplateUnknown(t *testing.T) {
	cs, _ := connect(t)
	_, res := callOutput(t, cs, "render_template", map[string]any{"template": "нет-такого", "summary": "x"})
	if !res.IsError {
		t.Fatal("неизвестный шаблон должен быть ошибкой")
	}
}

func TestToolsHaveUIMeta(t *testing.T) {
	cs, _ := connect(t)
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"show_widget": false, "render_template": false, "widget_dashboard": false, "widget_chart": false}
	for _, tl := range res.Tools {
		if _, ok := want[tl.Name]; !ok {
			continue
		}
		want[tl.Name] = true
		m, _ := tl.Meta["ui"].(map[string]any)
		if m == nil || m["resourceUri"] != server.ViewerURI {
			t.Fatalf("tool %s: нет _meta.ui.resourceUri=%s (meta=%v)", tl.Name, server.ViewerURI, tl.Meta)
		}
	}
	for n, ok := range want {
		if !ok {
			t.Fatalf("нет инструмента %s", n)
		}
	}
}

func TestResources(t *testing.T) {
	cs, _ := connect(t)
	rr, err := cs.ListResources(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	uris := map[string]string{}
	for _, r := range rr.Resources {
		uris[r.URI] = r.MIMEType
	}
	if uris[server.ViewerURI] != server.UIMimeType {
		t.Fatalf("viewer ресурс: %v", uris)
	}
	for _, name := range []string{"dashboard", "status", "bars", "chart"} {
		uri := "ocwidgets://templates/" + name
		if _, ok := uris[uri]; !ok {
			t.Fatalf("нет ресурса %s (есть %v)", uri, uris)
		}
	}
	if _, ok := uris["ocwidgets://manual"]; !ok {
		t.Fatal("нет ресурса мануала")
	}
	read, err := cs.ReadResource(context.Background(), &mcp.ReadResourceParams{URI: server.ViewerURI})
	if err != nil {
		t.Fatal(err)
	}
	if len(read.Contents) != 1 || !strings.Contains(read.Contents[0].Text, "ocwidgets") {
		t.Fatal("пустой viewer html")
	}
	tmpl, err := cs.ReadResource(context.Background(), &mcp.ReadResourceParams{URI: "ocwidgets://templates"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(tmpl.Contents[0].Text, "dashboard") {
		t.Fatal("каталог шаблонов пуст")
	}
}
