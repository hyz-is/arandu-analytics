package unit_test

import (
	"testing"

	"github.com/hyz-is/arandu-analytics"
)

func TestMicrosoftClarity(t *testing.T) {
	holdDestination(t, destinationCase{
		key: "microsoft_clarity", category: analytics.Measurement, field: "ClarityProjectID",
		variables: map[string]string{"CLARITY_PROJECT_ID": "abcdefghij"},
		malformed: map[string]string{"CLARITY_PROJECT_ID": "https://clarity.microsoft.com/projects/view/abc"},
		origins: map[string][]string{
			"script-src":  {"https://*.clarity.ms"},
			"img-src":     {"https://*.clarity.ms", "https://c.bing.com"},
			"connect-src": {"https://*.clarity.ms", "https://c.bing.com"},
		},
	})
}
