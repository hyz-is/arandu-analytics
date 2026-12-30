package analytics

import "regexp"

var microsoftTag = regexp.MustCompile(`^[0-9]{6,12}$`)

// microsoftUET is Microsoft Advertising's Universal Event Tracking.
var microsoftUET = destination{
	tool: Tool{
		Key: "microsoft_uet", Name: "Microsoft Ads (UET)", Category: Advertising,
		Company: "Microsoft Corporation", Country: "Estados Unidos",
		Purpose: "Medir os anúncios no Bing e na rede da Microsoft e mostrar anúncios a quem já visitou o site.",
		Data:    "O endereço e o título da página, de onde veio a visita, o idioma, o tamanho da tela, o navegador, o endereço IP da conexão, o evento e o valor quando é uma compra.",
		Cookies: []Cookie{
			{Name: "_uetsid", Duration: "1 dia"},
			{Name: "_uetvid", Duration: "13 meses"},
			{Name: "_uetmsclkid", Duration: "90 dias"},
			{Name: "_uetclxid", Duration: "90 dias"},
			{Name: "_uetsid_exp", Duration: "1 dia"},
			{Name: "_uetvid_exp", Duration: "13 meses"},
			{Name: "MUID", Duration: "13 meses", ThirdParty: true},
			{Name: "MR", Duration: NotPublished, ThirdParty: true},
			{Name: "MSPTC", Duration: NotPublished, ThirdParty: true},
		},
		PrivacyURL: "https://privacy.microsoft.com/pt-br/privacystatement",
	},
	on: func(c Config) bool { return c.MicrosoftUETID != "" },
	check: func(c Config) []error {
		if microsoftTag.MatchString(c.MicrosoftUETID) {
			return nil
		}
		return []error{malformed("MicrosoftUETID", c.MicrosoftUETID, "a UET tag ID, which is all digits")}
	},
	options: func(c Config) map[string]any { return map[string]any{"id": c.MicrosoftUETID} },
	policy: map[string][]string{
		"script-src":  {"https://bat.bing.com", "https://bat.bing.net"},
		"img-src":     {"https://bat.bing.com", "https://bat.bing.net"},
		"connect-src": {"https://bat.bing.com", "https://bat.bing.net"},
	},
}
