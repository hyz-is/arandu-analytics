package unit_test

import (
	"testing"

	"github.com/hyz-is/arandu-analytics"
)

func TestMetaPixel(t *testing.T) {
	holdDestination(t, destinationCase{
		key: "meta_pixel", category: analytics.Advertising, field: "MetaPixelID",
		variables: map[string]string{"META_PIXEL_ID": "123456789012345"},
		malformed: map[string]string{"META_PIXEL_ID": "pixel-1"},
		origins: map[string][]string{
			"script-src":  {"https://connect.facebook.net"},
			"img-src":     {"https://www.facebook.com"},
			"connect-src": {"https://www.facebook.com", "https://connect.facebook.net"},
		},
	})
}
