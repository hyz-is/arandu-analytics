//go:build kyse

package components

import (
	"strings"

	"github.com/arandu-io/hesape/view"
	kyse "github.com/arandu-io/kyse/components"
	"github.com/arandu-io/kyse/icons"

	"github.com/hyz-is/arandu-analytics"
)

@go
// ConsentBehavior is the name the question's behaviour is registered under with
// arandu.ui.define.
const ConsentBehavior = "analytics-consent"

// PreferencesAction is the name of the action that opens the question again:
// data-kyse-on-click="cookie-preferences" on a link or a button anywhere.
const PreferencesAction = "cookie-preferences"

// ConsentProps is the question about the tools, drawn once in the layout and
// before the end of the body.
//
// It is drawn hidden and shown by its behaviour while there is no answer, so a
// browser without script is asked nothing and loads nothing. "Recusar" and
// "Aceitar" are the same button with another word. "Configurar" opens one
// switch per category, all of them off.
//
// With no tool configured it draws nothing at all.
type ConsentProps struct {
	// ComponentProps is the class, attributes and parts the caller adds.
	kyse.ComponentProps
	// Analytics is the application's tools.
	Analytics *analytics.Analytics
	// PolicyURL is where the site explains its cookies: "/privacidade#cookies".
	PolicyURL string
	// Copy is the wording. A field left empty keeps the Portuguese one.
	Copy ConsentCopy
}

// ConsentCopy is every word of the question.
type ConsentCopy struct {
	Title, Text, PolicyLink                  string
	Accept, Reject, Configure, Save          string
	Necessary, NecessaryHint                 string
	Measurement, MeasurementHint             string
	Advertising, AdvertisingHint             string
}

func or(value, fallback string) string {
	if value != "" {
		return value
	}
	return fallback
}

// Words is the wording with every field filled in.
func (p ConsentProps) Words() ConsentCopy {
	c := p.Copy
	return ConsentCopy{
		Title: or(c.Title, "Você escolhe os cookies"),
		Text: or(c.Text, "Os cookies necessários fazem o site funcionar. Os outros só entram com a sua permissão, e você pode mudar de ideia quando quiser."),
		PolicyLink: or(c.PolicyLink, "Ver a política de cookies"),
		Accept: or(c.Accept, "Aceitar"), Reject: or(c.Reject, "Recusar"),
		Configure: or(c.Configure, "Configurar"), Save: or(c.Save, "Salvar escolha"),
		Necessary: or(c.Necessary, "Necessários"),
		NecessaryHint: or(c.NecessaryHint, "Sempre ligados: entrar na conta, enviar formulários e guardar esta escolha."),
		Measurement: or(c.Measurement, "Medição de visitas"),
		MeasurementHint: or(c.MeasurementHint, "Mostra como o site é usado. "+p.names(analytics.Measurement)+"."),
		Advertising: or(c.Advertising, "Publicidade"),
		AdvertisingHint: or(c.AdvertisingHint, "Mede os nossos anúncios e permite mostrá-los a quem já visitou o site. "+p.names(analytics.Advertising)+"."),
	}
}

// names is the tools of a category, as a visitor reads them.
func (p ConsentProps) names(category analytics.Category) string {
	names := []string{}
	for _, tool := range p.Analytics.Tools() {
		if tool.Category == category {
			names = append(names, tool.Name)
		}
	}
	return strings.Join(names, ", ")
}

// Measures and Advertises report whether there is a tool of each category to
// ask about.
func (p ConsentProps) Measures() bool { return p.Analytics.Uses(analytics.Measurement) }
func (p ConsentProps) Advertises() bool { return p.Analytics.Uses(analytics.Advertising) }

// RootAttrs are the outermost element's attributes, with the behaviour and what
// it is given filled in.
func (p ConsentProps) RootAttrs() map[string]string {
	if p.Behavior.Name == "" {
		p.Behavior = kyse.Behavior{Name: ConsentBehavior, Props: p.Analytics.ClientProps()}
	}
	return p.ComponentProps.RootAttrs()
}

// answer is one of the buttons, named to the behaviour by data-consent.
func answer(label, action, variant string) kyse.ButtonProps {
	return kyse.ButtonProps{
		Label: label, Variant: variant,
		ComponentProps: kyse.ComponentProps{Attrs: kyse.Attrs{"data-consent": action}},
	}
}

// category is one switch, off until the visitor turns it on.
func category(name analytics.Category, label, hint string) kyse.SwitchProps {
	return kyse.SwitchProps{
		Name: "consent_" + string(name), ID: "analytics-consent-" + string(name), Label: label, Hint: hint,
		ComponentProps: kyse.ComponentProps{Parts: kyse.Parts{"input": {Attrs: kyse.Attrs{"data-category": string(name)}}}},
	}
}

// PartNames are the parts this component publishes.
func (p ConsentProps) PartNames() []string {
	return []string{"root", "title", "text", "options", "actions"}
}
@endgo

@if(.Analytics.On())
	<link rel="stylesheet" href="{{ view.Asset(analytics.StyleAsset) }}">
	<section
		data-part="root"
		class="{{ .RootClass("analytics-consent") }}"
		aria-labelledby="analytics-consent-title"
		hidden
		@attributes(.RootAttrs())
	>
		<h2
			data-part="title"
			id="analytics-consent-title"
			class="{{ .PartClass("title", "analytics-consent-title") }}"
			@attributes(.PartAttrs("title"))
		>{!! icons.Cookie(icons.Props{}) !!}<span>{{ .Words().Title }}</span></h2>
		<p
			data-part="text"
			class="{{ .PartClass("text", "analytics-consent-text") }}"
			@attributes(.PartAttrs("text"))
		>{{ .Words().Text }}
			@if(.PolicyURL != "")
				<a href="{{ .PolicyURL }}">{{ .Words().PolicyLink }}</a>
			@endif
		</p>
		<div
			data-part="options"
			data-consent-part="options"
			class="{{ .PartClass("options", "analytics-consent-options") }}"
			hidden
			@attributes(.PartAttrs("options"))
		>
			{!! kyse.Switch(kyse.SwitchProps{Name: "consent_necessary", ID: "analytics-consent-necessary", Label: .Words().Necessary, Hint: .Words().NecessaryHint, On: true, Disabled: true}) !!}
			@if(.Measures())
				{!! kyse.Switch(category(analytics.Measurement, .Words().Measurement, .Words().MeasurementHint)) !!}
			@endif
			@if(.Advertises())
				{!! kyse.Switch(category(analytics.Advertising, .Words().Advertising, .Words().AdvertisingHint)) !!}
			@endif
		</div>
		<div
			data-part="actions"
			class="{{ .PartClass("actions", "analytics-consent-actions") }}"
			@attributes(.PartAttrs("actions"))
		>
			{!! kyse.Button(answer(.Words().Configure, "configure", "ghost")) !!}
			{!! kyse.Button(answer(.Words().Save, "save", "ghost")) !!}
			{!! kyse.Button(answer(.Words().Reject, "reject", "outline")) !!}
			{!! kyse.Button(answer(.Words().Accept, "accept", "outline")) !!}
		</div>
	</section>
	<script src="{{ view.Asset(analytics.ScriptAsset) }}" defer></script>
@endif
