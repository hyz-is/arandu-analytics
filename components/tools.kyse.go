//go:build kyse

package components

import (
	"github.com/arandu-io/hesape/view"
	kyse "github.com/arandu-io/kyse/components"

	"github.com/hyz-is/arandu-analytics"
)

@go
// ToolsProps is the list of the tools that are on, for the site's privacy
// policy: what each is for, which company receives what, in which country, and
// every cookie with how long it lasts.
//
// It is drawn from what is configured, so the policy names every tool that runs
// and none that does not. The surrounding text -- the legal basis, the rights of
// the visitor -- stays with the policy that prints it.
type ToolsProps struct {
	// ComponentProps is the class, attributes and parts the caller adds.
	kyse.ComponentProps
	// Analytics is the application's tools.
	Analytics *analytics.Analytics
	// Empty is what is written while no tool is on. The default says so.
	Empty string
	// Heading is the level of each tool's title, 2 to 6. Zero is 3.
	Heading int
}

// EmptyText is what is written while no tool is on.
func (p ToolsProps) EmptyText() string {
	return or(p.Empty, "Hoje o site não usa nenhuma ferramenta de medição ou de publicidade.")
}

// Level is the heading level, within what HTML has.
func (p ToolsProps) Level() int {
	if p.Heading < 2 || p.Heading > 6 {
		return 3
	}
	return p.Heading
}

// CategoryName is what a category is called to a visitor.
func (p ToolsProps) CategoryName(c analytics.Category) string {
	if c == analytics.Advertising {
		return "Publicidade"
	}
	return "Medição de visitas"
}

// Origin is who set a cookie.
func (p ToolsProps) Origin(tool analytics.Tool, cookie analytics.Cookie) string {
	if cookie.ThirdParty {
		return tool.Company
	}
	return "este site"
}

// PartNames are the parts this component publishes.
func (p ToolsProps) PartNames() []string { return []string{"root", "tool", "empty"} }
@endgo

<link rel="stylesheet" href="{{ view.Asset(analytics.StyleAsset) }}">
<div
	data-part="root"
	class="{{ .RootClass("analytics-tools") }}"
	@attributes(.RootAttrs())
>
	@if(!.Analytics.On())
		<p
			data-part="empty"
			@attributes(.PartAttrs("empty"))
		>{{ .EmptyText() }}</p>
	@endif
	@foreach(.Analytics.Tools() as tool)
		<section
			data-part="tool"
			class="{{ .PartClass("tool", "analytics-tool") }}"
			@attributes(.PartAttrs("tool"))
		>
			<p class="analytics-tool-name" role="heading" aria-level="{{ .Level() }}">{{ tool.Name }}</p>
			<dl>
				<div><dt>Categoria</dt><dd>{{ .CategoryName(tool.Category) }}</dd></div>
				<div><dt>Para que serve</dt><dd>{{ tool.Purpose }}</dd></div>
				<div><dt>O que recebe</dt><dd>{{ tool.Data }}</dd></div>
				<div><dt>Quem recebe</dt><dd>{{ tool.Company }} ({{ tool.Country }}). <a href="{{ tool.PrivacyURL }}" rel="noopener">Política de privacidade da empresa</a></dd></div>
			</dl>
			@if(tool.Server)
				<p class="analytics-tool-note">Enviado pelo nosso servidor. Não grava cookies no seu navegador.</p>
			@endif
			@if(len(tool.Cookies) > 0)
				<div class="analytics-tool-cookies">
					<table>
						<thead><tr><th scope="col">Cookie</th><th scope="col">Duração</th><th scope="col">Gravado por</th></tr></thead>
						<tbody>
							@foreach(tool.Cookies as cookie)
								<tr><td><code>{{ cookie.Name }}</code></td><td>{{ cookie.Duration }}</td><td>{{ .Origin(tool, cookie) }}</td></tr>
							@endforeach
						</tbody>
					</table>
				</div>
			@endif
		</section>
	@endforeach
</div>
