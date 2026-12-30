package analytics

import (
	"embed"
	"strings"

	"github.com/arandu-io/hesape/view"
)

const (
	// ScriptAsset is the name the page's script is served under, from this
	// origin, by the application's asset handler. components.Consent and
	// components.Event write the tag that loads it.
	ScriptAsset = "analytics.js"
	// StyleAsset is the stylesheet of the question and of the list of tools.
	StyleAsset = "analytics.css"
)

//go:embed assets
var files embed.FS

// The assets are registered when the package is linked: a view that draws the
// question names them, and they have to exist before the first page is drawn.
func init() {
	view.RegisterAsset(ScriptAsset, "application/javascript; charset=utf-8", Script())
	view.RegisterAsset(StyleAsset, "text/css; charset=utf-8", asset("assets/analytics.css"))
}

// Script is the page's script: what decides whether anything runs, followed by
// how each tool is loaded and told of an event. They are one file because each
// tool's part is small and a visitor who accepts would otherwise wait for a
// second round trip.
func Script() []byte {
	var out strings.Builder
	out.Write(asset("assets/analytics.js"))
	entries, err := files.ReadDir("assets/destinations")
	if err != nil {
		panic("analytics: " + err.Error())
	}
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".js") {
			out.WriteByte('\n')
			out.Write(asset("assets/destinations/" + entry.Name()))
		}
	}
	out.WriteString("\nwindow.arandu.analytics.begin();\n")
	return []byte(out.String())
}

// asset reads an embedded file. The files are compiled in, so one that is
// missing is a package that was built wrong and not something to recover from.
func asset(name string) []byte {
	body, err := files.ReadFile(name)
	if err != nil {
		panic("analytics: " + err.Error())
	}
	return body
}
