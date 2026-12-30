package analytics

import "regexp"

var tiktokPixelID = regexp.MustCompile(`^[A-Z0-9]{16,24}$`)

// tiktokPixel is the TikTok pixel, in the browser.
var tiktokPixel = destination{
	tool: Tool{
		Key: "tiktok_pixel", Name: "Pixel do TikTok", Category: Advertising,
		Company: "TikTok Pte. Ltd.", Country: "Singapura",
		Purpose: "Medir os anúncios no TikTok e mostrar anúncios a quem já visitou o site.",
		Data:    "O endereço da página, o identificador do clique no anúncio, o navegador, o aparelho, o endereço IP da conexão e o evento, com o valor quando é uma compra.",
		Cookies: []Cookie{
			{Name: "_ttp", Duration: "13 meses"},
			{Name: "ttcsid", Duration: "13 meses"},
			{Name: "ttcsid_*", Duration: "13 meses"},
			{Name: "ttclid", Duration: "13 meses"},
			{Name: "tt_sessionId", Duration: "a visita"},
			{Name: "tt_pixel_session_index", Duration: "a visita"},
			{Name: "tt_appInfo", Duration: "a visita"},
			{Name: "_ttp", Duration: "13 meses", ThirdParty: true},
			{Name: "_pangle", Duration: "13 meses", ThirdParty: true},
		},
		PrivacyURL: "https://www.tiktok.com/legal/page/row/privacy-policy/pt-BR",
	},
	on: func(c Config) bool { return c.TikTokPixelID != "" },
	check: func(c Config) []error {
		if tiktokPixelID.MatchString(c.TikTokPixelID) {
			return nil
		}
		return []error{malformed("TikTokPixelID", c.TikTokPixelID, "a pixel ID, in capital letters and digits")}
	},
	options: func(c Config) map[string]any { return map[string]any{"id": c.TikTokPixelID} },
	policy: map[string][]string{
		"script-src":  tiktokOrigins,
		"img-src":     tiktokOrigins,
		"connect-src": tiktokOrigins,
		// How the pixel talks to TikTok's own app, when the page is open in it.
		"frame-src": {"bytedance:", "sslocal:"},
	},
}

var tiktokOrigins = []string{"https://analytics.tiktok.com", "https://analytics-ipv6.tiktokw.us", "https://ads.tiktok.com"}
