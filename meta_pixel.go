package analytics

import "regexp"

var metaPixelID = regexp.MustCompile(`^[0-9]{8,20}$`)

// metaPixel is the Meta pixel, in the browser.
var metaPixel = destination{
	tool: Tool{
		Key: "meta_pixel", Name: "Pixel da Meta", Category: Advertising,
		Company: "Meta Platforms, Inc.", Country: "Estados Unidos",
		Purpose: "Medir os anúncios no Facebook e no Instagram e mostrar anúncios a quem já visitou o site.",
		Data:    "O endereço da página, o identificador do clique no anúncio, o navegador, o aparelho, o endereço IP da conexão e o evento, com o valor quando é uma compra.",
		Cookies: []Cookie{
			{Name: "_fbp", Duration: "90 dias"},
			{Name: "_fbc", Duration: "90 dias"},
			{Name: "multiFbc", Duration: "90 dias, no armazenamento do navegador"},
		},
		PrivacyURL: "https://www.facebook.com/privacy/policy",
	},
	on: func(c Config) bool { return c.MetaPixelID != "" },
	check: func(c Config) []error {
		if metaPixelID.MatchString(c.MetaPixelID) {
			return nil
		}
		return []error{malformed("MetaPixelID", c.MetaPixelID, "a pixel ID, which is all digits")}
	},
	options: func(c Config) map[string]any { return map[string]any{"id": c.MetaPixelID} },
	policy: map[string][]string{
		"script-src":  {"https://connect.facebook.net"},
		"img-src":     {"https://www.facebook.com"},
		"connect-src": {"https://www.facebook.com", "https://connect.facebook.net"},
	},
}
