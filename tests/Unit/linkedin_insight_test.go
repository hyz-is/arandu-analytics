package unit_test

import (
	"testing"

	"github.com/hyz-is/arandu-analytics"
)

func TestLinkedInInsight(t *testing.T) {
	c := destinationCase{
		key: "linkedin_insight", category: analytics.Advertising, field: "LinkedIn.PartnerID",
		variables: map[string]string{"LINKEDIN_PARTNER_ID": "123456", "LINKEDIN_CONVERSION_CONTACT": "7890123"},
		malformed: map[string]string{"LINKEDIN_CONVERSION_CONTACT": "7890123"},
		origins: map[string][]string{
			"script-src":  {"https://snap.licdn.com"},
			"img-src":     {"https://px.ads.linkedin.com", "https://px4.ads.linkedin.com"},
			"connect-src": {"https://px.ads.linkedin.com", "https://px4.ads.linkedin.com"},
		},
	}
	holdDestination(t, c)
	c.field, c.malformed = "LinkedIn.Conversions", map[string]string{"LINKEDIN_PARTNER_ID": "123456", "LINKEDIN_CONVERSION_CONTACT": "abc"}
	holdDestination(t, c)
}
