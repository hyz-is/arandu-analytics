package unit_test

import (
	"testing"

	"github.com/hyz-is/arandu-analytics"
)

func TestGoogleAds(t *testing.T) {
	const tag, services, click, pages, search, brazil = "https://www.googletagmanager.com", "https://www.googleadservices.com",
		"https://googleads.g.doubleclick.net", "https://pagead2.googlesyndication.com", "https://www.google.com", "https://www.google.com.br"
	c := destinationCase{
		key: "google_ads", category: analytics.Advertising, field: "GoogleAds.ID",
		variables: map[string]string{"GOOGLE_ADS_ID": "AW-123456789", "GOOGLE_ADS_LABEL_PURCHASE": "AbC-D_efG-h12"},
		malformed: map[string]string{"GOOGLE_ADS_ID": "123456789"},
		origins: map[string][]string{
			"script-src":  {tag, services, search},
			"img-src":     {tag, services, click, pages, search, brazil},
			"connect-src": {tag, services, click, pages, search, brazil, "https://ad.doubleclick.net"},
			"frame-src":   {tag},
		},
	}
	holdDestination(t, c)

	// A label with no account is a deployment half configured.
	c.malformed = map[string]string{"GOOGLE_ADS_LABEL_PURCHASE": "AbC-D_efG-h12"}
	holdDestination(t, c)
	c.malformed, c.field = map[string]string{"GOOGLE_ADS_ID": "AW-123456789", "GOOGLE_ADS_LABEL_CONTACT": "AW-1/abc"}, "GoogleAds.Labels"
	holdDestination(t, c)
}
