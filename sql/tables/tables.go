package tables

import (
	"embed"
)

//go:embed *.schema
var SCHEMA_FS embed.FS
