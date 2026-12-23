// Package notice carries progress messages from domain packages to whatever
// presents them. Domain code reports what happened and never styles or prints;
// internal/notice/render turns a Notice into terminal output, and cmd connects
// the two with SetSink.
package notice

import "fmt"

// Kind says what a Notice means. How each kind looks is up to the renderer.
type Kind int

const (
	Plain      Kind = iota // unadorned text; empty text is a blank line
	Info                   // neutral status
	Success                // an operation finished
	Error                  // an operation failed
	Warning                // finished, but something needs attention
	Download               // a download or install is starting
	Bundle                 // package bundle status
	Skipped                // work deliberately not done
	Missing                // something could not be found
	Item                   // list entry under the previous notice
	ItemOK                 // success of one step in a series
	ItemFailed             // failure of one step in a series
	Busy                   // still working; repeated until the next notice

	// Diagnostic is for the user, not the output stream. `bluefin-cli init`
	// writes a script to stdout that the shell evaluates, so diagnostics must
	// never go there.
	Diagnostic
)

// Notice is one message from a domain package.
type Notice struct {
	Kind Kind
	Text string
}

var sink = func(Notice) {}

// SetSink sets the function that receives every notice and returns the
// previous one. Until it is called, notices are discarded. Call it during
// startup, before any work that emits.
func SetSink(fn func(Notice)) (previous func(Notice)) {
	previous = sink
	sink = fn
	return previous
}

// Emit reports a notice with a fmt.Sprintf-formatted text.
func Emit(kind Kind, format string, args ...any) {
	sink(Notice{Kind: kind, Text: fmt.Sprintf(format, args...)})
}
