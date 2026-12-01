// Package video holds the notice videos that RodriTV Core broadcasts instead of
// a signal.
package video

import "embed"

// Files contains one folder of segments per notice video, embedded in the
// executable.
//
//go:embed buscando-senal
var Files embed.FS
