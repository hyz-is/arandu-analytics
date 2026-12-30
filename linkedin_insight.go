package analytics

import (
	"fmt"
	"regexp"
)

// LinkedIn is the account of LinkedIn's Insight Tag and the conversion each
// event is.
type LinkedIn struct {
	// PartnerID is the Insight Tag's own number.
	PartnerID string
	// Conversions are the conversion IDs by event name. An event without one is
	// not told to LinkedIn.
	Conversions map[string]string
}

var linkedinNumber = regexp.MustCompile(`^[0-9]{4,12}$`)

// linkedinInsight is LinkedIn's Insight Tag.
var linkedinInsight = destination{
	tool: Tool{
		Key: "linkedin_insight", Name: "LinkedIn Insight Tag", Category: Advertising,
		Company: "LinkedIn Corporation", Country: "Estados Unidos",
		Purpose: "Medir os anúncios no LinkedIn, conhecer o perfil profissional do público em números agrupados e mostrar anúncios a quem já visitou o site.",
		Data:    "O endereço da página, de onde veio a visita, os cliques nos botões, o navegador, o aparelho, o endereço IP da conexão e o evento.",
		Cookies: []Cookie{
			{Name: "li_fat_id", Duration: "30 dias"},
			{Name: "li_giant", Duration: "7 dias"},
			{Name: "ln_or", Duration: "1 dia"},
			{Name: "oribili_user_guid", Duration: "1 ano"},
			{Name: "oribi_cookie_test", Duration: "a visita"},
			{Name: "ar_debug", Duration: "a visita"},
			{Name: "li_adsId", Duration: NotPublished},
			{Name: "li_sugr", Duration: "90 dias", ThirdParty: true},
			{Name: "bcookie", Duration: "1 ano", ThirdParty: true},
			{Name: "lidc", Duration: "24 horas", ThirdParty: true},
			{Name: "UserMatchHistory", Duration: "30 dias", ThirdParty: true},
			{Name: "AnalyticsSyncHistory", Duration: "30 dias", ThirdParty: true},
		},
		PrivacyURL: "https://www.linkedin.com/legal/privacy-policy",
	},
	on: func(c Config) bool { return c.LinkedIn.PartnerID != "" || len(c.LinkedIn.Conversions) > 0 },
	check: func(c Config) []error {
		var errs []error
		if !linkedinNumber.MatchString(c.LinkedIn.PartnerID) {
			errs = append(errs, malformed("LinkedIn.PartnerID", c.LinkedIn.PartnerID, "a partner ID, which is all digits"))
		}
		for name, id := range c.LinkedIn.Conversions {
			if !linkedinNumber.MatchString(id) {
				errs = append(errs, malformed("LinkedIn.Conversions", id, "a conversion ID, which is all digits"))
			}
			if err := (Event{Name: name, Currency: "BRL", Order: "x", Item: "x"}).Validate(); err != nil {
				errs = append(errs, fmt.Errorf("LinkedIn.Conversions: %w", err))
			}
		}
		return errs
	},
	options: func(c Config) map[string]any {
		return map[string]any{"id": c.LinkedIn.PartnerID, "conversions": c.LinkedIn.Conversions}
	},
	policy: map[string][]string{
		"script-src":  {"https://snap.licdn.com"},
		"img-src":     {"https://px.ads.linkedin.com", "https://px4.ads.linkedin.com"},
		"connect-src": {"https://px.ads.linkedin.com", "https://px4.ads.linkedin.com"},
	},
}
