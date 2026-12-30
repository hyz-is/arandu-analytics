package analytics

import (
	"fmt"
	"regexp"
)

// GoogleAds is the account of Google Ads and the label of the conversion each
// event is.
type GoogleAds struct {
	// ID is the tag ID, "AW-…".
	ID string
	// Labels are the conversion labels by event name. An event without one is
	// not told to Google Ads.
	Labels map[string]string
}

var (
	googleAdsID    = regexp.MustCompile(`^AW-[0-9]{6,15}$`)
	googleAdsLabel = regexp.MustCompile(`^[A-Za-z0-9_-]{6,64}$`)
)

// googleAds is Google Ads' conversions, through the Google tag.
var googleAds = destination{
	tool: Tool{
		Key: "google_ads", Name: "Google Ads", Category: Advertising,
		Company: "Google LLC", Country: "Estados Unidos",
		Purpose: "Saber quais anúncios no Google trouxeram um cadastro, um contato ou uma compra e mostrar anúncios a quem já visitou o site.",
		Data:    "O endereço da página, o identificador do clique no anúncio, o navegador, o aparelho e o evento, com o valor e o número do pedido quando é uma compra.",
		Cookies: []Cookie{
			{Name: "_gcl_*", Duration: "90 dias"},
			{Name: "_gac_*", Duration: "90 dias"},
		},
		PrivacyURL: "https://policies.google.com/privacy?hl=pt-BR",
	},
	on: func(c Config) bool { return c.GoogleAds.ID != "" || len(c.GoogleAds.Labels) > 0 },
	check: func(c Config) []error {
		var errs []error
		if !googleAdsID.MatchString(c.GoogleAds.ID) {
			errs = append(errs, malformed("GoogleAds.ID", c.GoogleAds.ID, "a tag ID, such as AW-123456789"))
		}
		for name, label := range c.GoogleAds.Labels {
			if !googleAdsLabel.MatchString(label) {
				errs = append(errs, malformed("GoogleAds.Labels", label, "a conversion label"))
			}
			if err := (Event{Name: name, Currency: "BRL", Order: "x", Item: "x"}).Validate(); err != nil {
				errs = append(errs, fmt.Errorf("GoogleAds.Labels: %w", err))
			}
		}
		return errs
	},
	options: func(c Config) map[string]any {
		return map[string]any{"id": c.GoogleAds.ID, "labels": c.GoogleAds.Labels}
	},
	policy: map[string][]string{
		"script-src": {"https://www.googletagmanager.com", "https://www.googleadservices.com", "https://www.google.com"},
		"img-src": {"https://www.googletagmanager.com", "https://www.googleadservices.com", "https://googleads.g.doubleclick.net",
			"https://pagead2.googlesyndication.com", "https://www.google.com", "https://www.google.com.br"},
		"connect-src": {"https://www.googletagmanager.com", "https://www.googleadservices.com", "https://googleads.g.doubleclick.net",
			"https://pagead2.googlesyndication.com", "https://www.google.com", "https://www.google.com.br", "https://ad.doubleclick.net"},
		"frame-src": {"https://www.googletagmanager.com"},
	},
}
