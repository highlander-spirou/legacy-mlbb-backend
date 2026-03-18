package api

import (
	"fmt"
	"io"
	"net/http"

	"github.com/rs/zerolog/log"
)

type testRouter struct {
	deps *deps
}

func (t *testRouter) loadDeps(deps *deps) {
	t.deps = deps
}

func loadTestRouter(deps *deps) http.Handler {
	test := &testRouter{}
	test.loadDeps(deps)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /error", test.logError)

	return mux
}

func (t *testRouter) logError(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	bodyBytes, err := io.ReadAll(r.Body)

	if err != nil {
		log.Error().Err(err).Msg("error reading body")
		return
	}
	fmt.Printf("Request Body: %s", string(bodyBytes))
}
