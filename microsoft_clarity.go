package analytics

import "regexp"

var clarityProjectID = regexp.MustCompile(`^[a-z0-9]{6,16}$`)

// microsoftClarity is Microsoft Clarity's recordings and heat maps.
var microsoftClarity = destination{
	tool: Tool{
		Key: "microsoft_clarity", Name: "Microsoft Clarity", Category: Measurement,
		Company: "Microsoft Corporation", Country: "Estados Unidos",
		Purpose: "Ver em mapas de calor e em gravações da navegação onde o site confunde ou falha.",
		Data:    "O endereço da página, os cliques, a rolagem, os movimentos na tela, o conteúdo público da página, o navegador e o aparelho. O que se digita nos campos chega coberto.",
		Cookies: []Cookie{
			{Name: "_clck", Duration: NotPublished},
			{Name: "_clsk", Duration: NotPublished},
			{Name: "CLID", Duration: NotPublished, ThirdParty: true},
			{Name: "ANONCHK", Duration: NotPublished, ThirdParty: true},
			{Name: "MR", Duration: NotPublished, ThirdParty: true},
			{Name: "MUID", Duration: "13 meses", ThirdParty: true},
			{Name: "SM", Duration: NotPublished, ThirdParty: true},
		},
		PrivacyURL: "https://privacy.microsoft.com/pt-br/privacystatement",
	},
	on: func(c Config) bool { return c.ClarityProjectID != "" },
	check: func(c Config) []error {
		if clarityProjectID.MatchString(c.ClarityProjectID) {
			return nil
		}
		return []error{malformed("ClarityProjectID", c.ClarityProjectID, "a project ID, in small letters and digits")}
	},
	options: func(c Config) map[string]any { return map[string]any{"id": c.ClarityProjectID} },
	policy: map[string][]string{
		"script-src":  {"https://*.clarity.ms"},
		"img-src":     {"https://*.clarity.ms", "https://c.bing.com"},
		"connect-src": {"https://*.clarity.ms", "https://c.bing.com"},
	},
}
