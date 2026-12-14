// Package walletdb embeds the wallet service's SQL migrations.
package walletdb

import "embed"

//go:embed migrations/*.up.sql
var Migrations embed.FS
