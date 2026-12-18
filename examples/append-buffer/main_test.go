package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/slashdevops/heredoc"
)

func Example() {
	main()
	// Output:
	// ┌───────────────────────────┐
	// │  status service           │
	// └───────────────────────────┘
	// path:   /healthz
	// status: ok
}

// TestRenderStatusAllocatesNothing shows the point of the example: rendering
// into a buffer with room costs no allocation.
func TestRenderStatusAllocatesNothing(t *testing.T) {
	buf := make([]byte, 0, 1024)
	if n := testing.AllocsPerRun(100, func() { buf = renderStatus(buf[:0], "/healthz") }); n != 0 {
		t.Errorf("renderStatus allocates %v times, want 0", n)
	}
}

// BenchmarkRenderStatus measures the body alone: 0 allocations.
func BenchmarkRenderStatus(b *testing.B) {
	buf := make([]byte, 0, 1024)
	b.ReportAllocs()
	for b.Loop() {
		buf = renderStatus(buf[:0], "/healthz")
	}
}

// BenchmarkRenderStatusString is the same body built with heredoc.Doc and
// string concatenation, for comparison.
func BenchmarkRenderStatusString(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		_ = heredoc.Doc(banner) + "path:   " + "/healthz" + "\nstatus: ok\n"
	}
}

// BenchmarkStatusHandler measures a whole request through the handler; its
// allocations come from net/http headers, not from the text.
func BenchmarkStatusHandler(b *testing.B) {
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	b.ReportAllocs()
	for b.Loop() {
		statusHandler(httptest.NewRecorder(), req)
	}
}
