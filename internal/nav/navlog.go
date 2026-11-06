package nav

import (
	"fmt"
	"os"
	"sync"
	"time"
)

// The diagnostics of the index go to the file the MAYOI_NAV_LOG variable
// names, when it is set: the walk's every decision, the taggers it builds
// and the counts it ends with. A silent empty index leaves its reasoning
// behind, one line at a time.

var (
	navLogMu   sync.Mutex
	navLogFile *os.File
	navLogOnce sync.Once
)

// navLogf writes one line of diagnostics, when MAYOI_NAV_LOG names a file.
func navLogf(format string, args ...any) {
	path := os.Getenv("MAYOI_NAV_LOG")
	if path == "" {
		return
	}
	navLogOnce.Do(func() {
		f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if err == nil {
			navLogFile = f
		}
	})
	if navLogFile == nil {
		return
	}
	navLogMu.Lock()
	defer navLogMu.Unlock()
	fmt.Fprintf(navLogFile, "%s %s\n", time.Now().Format("15:04:05.000"), fmt.Sprintf(format, args...))
}
