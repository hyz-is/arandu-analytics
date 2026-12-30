package unit_test

import (
	"testing"

	"github.com/hyz-is/arandu-analytics"
)

func TestGoogleAnalytics(t *testing.T) {
	holdDestination(t, destinationCase{
		key: "google_analytics", variables: map[string]string{"GOOGLE_ANALYTICS_ID": "G-TEST1234"},
		category: analytics.Measurement, field: "GoogleAnalyticsID", malformed: map[string]string{"GOOGLE_ANALYTICS_ID": "UA-12345-1"},
		origins: map[string][]string{
			"script-src":  {"https://www.googletagmanager.com"},
			"img-src":     {"https://www.googletagmanager.com", "https://*.google-analytics.com"},
			"connect-src": {"https://www.googletagmanager.com", "https://*.google-analytics.com", "https://*.google.com"},
		},
	})
}
