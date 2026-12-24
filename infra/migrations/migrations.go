// Package migrations embeds the goose migrations so the API binary can apply
// them.
package migrations

import "embed"

// FS holds the goose migration files.
//
//go:embed *.sql
var FS embed.FS
