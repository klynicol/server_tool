package nginx

import "embed"

//go:embed *.tmpl
var Defs embed.FS
