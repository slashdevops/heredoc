// Command append-buffer shows heredoc.AppendDoc on a hot path: an HTTP
// handler renders its response into a pooled buffer, so serving a request
// allocates nothing for the text.
//
//	go run ./examples/append-buffer
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"

	"github.com/slashdevops/heredoc"
)

// banner is the raw literal; AppendDoc dedents it into the buffer on every
// request without allocating a string for it.
const banner = `
	┌───────────────────────────┐
	│  status service           │
	└───────────────────────────┘
`

// buffers holds reusable response buffers. A *[]byte, not a []byte, so
// that Put does not allocate.
var buffers = sync.Pool{New: func() any {
	b := make([]byte, 0, 1024)
	return &b
}}

func statusHandler(w http.ResponseWriter, r *http.Request) {
	bp := buffers.Get().(*[]byte)
	defer buffers.Put(bp)

	buf := renderStatus((*bp)[:0], r.URL.Path)

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Length", strconv.Itoa(len(buf)))
	w.Write(buf)

	*bp = buf // keep the grown buffer for the next request
}

// renderStatus appends the response body to buf. With a buffer that has
// room, it allocates nothing.
func renderStatus(buf []byte, path string) []byte {
	buf = heredoc.AppendDoc(buf, banner)
	buf = append(buf, "path:   "...)
	buf = append(buf, path...)
	buf = append(buf, "\nstatus: ok\n"...)

	return buf
}

func main() {
	// httptest runs the handler in process, so the example needs no port.
	rec := httptest.NewRecorder()
	statusHandler(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))

	fmt.Print(rec.Body.String())
}
