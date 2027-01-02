// Package migrations embeds the SQL migrations so that tests apply the same
// files as production.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
