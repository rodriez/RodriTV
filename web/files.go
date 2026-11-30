// Package web holds the page, assets and HTML templates of RodriTV Web.
package web

import "embed"

// Files contains the static and template folders, embedded in the executable.
//
//go:embed static template
var Files embed.FS
