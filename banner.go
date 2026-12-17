package logo

import (
	_ "embed"
	"strings"
)

//go:embed banner.txt
var bannerTemplate string

func renderBanner(template string) string {
	if template == "" {
		template = bannerTemplate
	}
	return strings.ReplaceAll(template, "{{VERSION}}", Version)
}
