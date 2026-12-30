package analytics

import (
	"net/http"
	"sort"
	"strings"

	hhttp "github.com/arandu-io/hesape/http"
)

// policyHeader is the header the policy travels in.
const policyHeader = "Content-Security-Policy"

// Headers is the middleware that lets the pages load the tools that are on. It
// adds their origins to the policy of the answer as the answer is written, so
// it does not matter whether the policy was set before or after this ran.
//
// The private area keeps the policy it had. The policy is the same for a
// visitor who accepted and for one who did not: what keeps a tool out before
// the choice is that the page never asks for it, and a policy that followed the
// cookie would refuse the tools on the very page where the visitor accepts.
func (a *Analytics) Headers() hhttp.Middleware {
	return func(next http.Handler) http.Handler {
		if !a.On() {
			return next
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if a.Private(r.URL.Path) {
				next.ServeHTTP(w, r)
				return
			}
			next.ServeHTTP(&policyWriter{ResponseWriter: w, widen: a.Policy}, r)
		})
	}
}

// Policy is policy with the origins of the tools that are on, each once.
//
// A directive the policy does not have is governed by default-src, so it is
// written with default-src's own sources beside the new ones: naming only the
// new ones would take from the page what it could already load. A directive
// that says 'none' is left as it is -- somebody closed it on purpose -- and
// 'unsafe-inline' and 'unsafe-eval' are never added.
func (a *Analytics) Policy(policy string) string {
	order := []string{}
	directives := map[string][]string{}
	for _, part := range strings.Split(policy, ";") {
		fields := strings.Fields(part)
		if len(fields) == 0 {
			continue
		}
		if _, repeated := directives[fields[0]]; repeated {
			continue // a browser reads the first and ignores the rest
		}
		order = append(order, fields[0])
		directives[fields[0]] = fields[1:]
	}

	names := make([]string, 0, len(a.policy))
	for name := range a.policy {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		current, exists := directives[name]
		if !exists {
			fallback, governed := directives["default-src"]
			if !governed {
				continue // nothing restricts it
			}
			current = append([]string(nil), fallback...)
		}
		if contains(current, "'none'") {
			continue
		}
		for _, source := range a.policy[name] {
			if !contains(current, source) {
				current = append(current, source)
			}
		}
		if !exists {
			order = append(order, name)
		}
		directives[name] = current
	}

	out := make([]string, 0, len(order))
	for _, name := range order {
		out = append(out, strings.TrimSpace(name+" "+strings.Join(directives[name], " ")))
	}
	return strings.Join(out, "; ")
}

// policyWriter rewrites the policy as the header leaves.
type policyWriter struct {
	http.ResponseWriter
	widen func(string) string
	wrote bool
}

func (w *policyWriter) WriteHeader(status int) {
	// An informational answer is not the answer: the header is still open.
	if !w.wrote && status >= http.StatusOK {
		w.wrote = true
		if policy := w.Header().Get(policyHeader); policy != "" {
			w.Header().Set(policyHeader, w.widen(policy))
		}
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *policyWriter) Write(body []byte) (int, error) {
	if !w.wrote {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(body)
}

// Flush sends what was written so far, header included.
func (w *policyWriter) Flush() {
	if !w.wrote {
		w.WriteHeader(http.StatusOK)
	}
	_ = http.NewResponseController(w.ResponseWriter).Flush()
}

// Unwrap lets http.ResponseController reach the writer underneath.
func (w *policyWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }
