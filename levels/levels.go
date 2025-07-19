// Package levels embeds the level files.
package levels

import "embed"

//go:embed *.json
var FS embed.FS
