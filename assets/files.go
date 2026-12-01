// Package assets holds the files embedded in the executables that are not part
// of a web page, such as the notice videos that RodriTV Core broadcasts instead
// of a signal.
package assets

import "embed"

// Files contains the video folder, with one folder of segments per notice
// video, embedded in the executable.
//
//go:embed video
var Files embed.FS
