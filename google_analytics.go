package analytics

import "regexp"

var googleAnalyticsID = regexp.MustCompile(`^G-[A-Z0-9]{4,16}$`)

// googleAnalytics is Google Analytics 4, through the Google tag.
var googleAnalytics = destination{
	tool: Tool{
		Key: "google_analytics", Name: "Google Analytics 4", Category: Measurement,
		Company: "Google LLC", Country: "Estados Unidos",
		Purpose: "Contar as visitas e saber quais páginas são abertas e de onde as pessoas chegam.",
		Data:    "O endereço da página sem dados pessoais, de onde veio a visita, o navegador, o aparelho, a região aproximada e os eventos do site (cadastro, contato e compra).",
		Cookies: []Cookie{
			{Name: "_ga", Duration: "2 anos"},
			{Name: "_ga_*", Duration: "2 anos"},
		},
		PrivacyURL: "https://policies.google.com/privacy?hl=pt-BR",
	},
	on: func(c Config) bool { return c.GoogleAnalyticsID != "" },
	check: func(c Config) []error {
		if googleAnalyticsID.MatchString(c.GoogleAnalyticsID) {
			return nil
		}
		return []error{malformed("GoogleAnalyticsID", c.GoogleAnalyticsID, "a measurement ID, such as G-XXXXXXXXXX")}
	},
	options: func(c Config) map[string]any { return map[string]any{"id": c.GoogleAnalyticsID} },
	policy: map[string][]string{
		"script-src":  {"https://www.googletagmanager.com"},
		"img-src":     {"https://www.googletagmanager.com", "https://*.google-analytics.com"},
		"connect-src": {"https://www.googletagmanager.com", "https://*.google-analytics.com", "https://*.google.com"},
	},
}
