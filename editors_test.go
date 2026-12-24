package goterm

import "os"

// The editors under test. $GOVI_BIN and $NVI_BIN override them. Without
// GOVI_BIN the harness takes the development build in ~/bin, and on a machine
// without one (m6-mini) the installed govi.
var (
	goviPath = editorPath("GOVI_BIN", "/Users/claude/bin/govi", "/usr/local/bin/govi")
	nviPath  = editorPath("NVI_BIN", "/Users/claude/src/nvi/build.unix/vi")
)

func editorPath(env string, paths ...string) string {
	if p := os.Getenv(env); p != "" {
		return p
	}
	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return paths[0]
}
