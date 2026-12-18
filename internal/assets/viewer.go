// Package assets embeds static resources: the viewer HTML shell, css, js and the agent manual.
package assets

import (
	_ "embed"
	"encoding/json"
	"strings"
)

//go:embed viewer.html
var shell string

//go:embed css/dev.css
var devCSS string

//go:embed css/widget.css
var widgetCSS string

//go:embed js/alpine.min.js
var alpineJS string

//go:embed js/chart.umd.min.js
var chartJS string

//go:embed js/hammer.min.js
var hammerJS string

//go:embed js/chartjs-plugin-zoom.min.js
var zoomJS string

//go:embed js/maplibre-gl.js
var mapLibreJS string

//go:embed css/maplibre-gl.css
var mapLibreCSS string

//go:embed js/ocdash.js
var ocdashJS string

// HTML builds the final ui:// resource: a shell with inlined dev.css+override and Alpine.
func HTML() string {
	return strings.NewReplacer(
		"__WIDGET_CSS__", jsLit(devCSS+"\n"+widgetCSS),
		"__ALPINE_JS__", jsLit(alpineJS),
		"__CHART_LIBS__", jsLit(chartJS+"\n"+hammerJS+"\n"+zoomJS),
		"__MAP_JS__", jsLit(mapLibreJS),
		"__MAP_CSS__", jsLit(mapLibreCSS),
		"__OCDASH_JS__", jsLit(ocdashJS),
	).Replace(shell)
}

func jsLit(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}
