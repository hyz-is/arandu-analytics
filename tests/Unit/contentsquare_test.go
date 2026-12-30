package unit_test

import (
	"testing"

	"github.com/hyz-is/arandu-analytics"
)

func TestContentsquare(t *testing.T) {
	holdDestination(t, destinationCase{
		key: "contentsquare", category: analytics.Measurement, field: "ContentsquareTagID",
		variables: map[string]string{"CONTENTSQUARE_TAG_ID": "abcdef1234567"},
		malformed: map[string]string{"CONTENTSQUARE_TAG_ID": "https://t.contentsquare.net/uxa/abcdef1234567.js"},
		origins: map[string][]string{
			"script-src":  {"https://*.contentsquare.net"},
			"connect-src": {"https://*.contentsquare.net", "https://*.contentsquare.com"},
		},
	})
}
