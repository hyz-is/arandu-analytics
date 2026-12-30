package analytics

import "regexp"

var contentsquareTag = regexp.MustCompile(`^[A-Za-z0-9]{8,40}$`)

// contentsquare is Contentsquare's recordings and heat maps, which is what
// Hotjar became.
var contentsquare = destination{
	tool: Tool{
		Key: "contentsquare", Name: "Contentsquare (Hotjar)", Category: Measurement,
		Company: "Contentsquare", Country: NotPublished,
		Purpose: "Ver em mapas de calor e em gravações da navegação onde o site confunde ou falha.",
		Data:    "O endereço da página sem os parâmetros, os cliques, a rolagem, os movimentos na tela, o conteúdo público da página, o navegador, o aparelho, o endereço IP da conexão, o evento e o valor quando é uma compra.",
		Cookies: []Cookie{
			{Name: "_cs_id", Duration: "13 meses"},
			{Name: "_cs_s", Duration: "30 minutos"},
			{Name: "_cs_c", Duration: "13 meses"},
			{Name: "_cs_cvars", Duration: "a visita"},
			{Name: "_cs_ex", Duration: "30 dias"},
			{Name: "_cs_optout", Duration: "13 meses"},
		},
		PrivacyURL: "https://contentsquare.com/privacy-policy/",
	},
	on: func(c Config) bool { return c.ContentsquareTagID != "" },
	check: func(c Config) []error {
		if contentsquareTag.MatchString(c.ContentsquareTagID) {
			return nil
		}
		return []error{malformed("ContentsquareTagID", c.ContentsquareTagID, "a tag ID, in letters and digits")}
	},
	options: func(c Config) map[string]any { return map[string]any{"id": c.ContentsquareTagID} },
	policy: map[string][]string{
		"script-src":  {"https://*.contentsquare.net"},
		"connect-src": {"https://*.contentsquare.net", "https://*.contentsquare.com"},
	},
}
