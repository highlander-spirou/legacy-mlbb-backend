package api

import (
	"net/http"

	"github.com/mailru/easyjson"
	"github.com/rs/zerolog/log"
)

type syncRouter struct {
	deps *deps
}

func loadSyncRouter(deps *deps) http.Handler {
	router := &syncRouter{deps: deps}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /banpick", router.syncBanPickLayout)
	mux.HandleFunc("GET /ingame", router.syncIngame)
	mux.HandleFunc("GET /mvp", router.getMvpData)
	mux.HandleFunc("GET /data", router.getData)

	return mux
}

func (router *syncRouter) syncBanPickLayout(w http.ResponseWriter, r *http.Request) {
	data, err := router.deps.pipeline.GetBanpickSync()
	if err != nil {
		writeJson(w, http.StatusInternalServerError, err.Error())
		return
	}

	if _, _, err := easyjson.MarshalToHTTPResponseWriter(data, w); err != nil {
		log.Error().Err(err).Msg("failed to marshal lineups")
		writeJson(w, http.StatusInternalServerError, err.Error())
		return
	}
}

func (router *syncRouter) syncIngame(w http.ResponseWriter, r *http.Request) {
	data, err := router.deps.pipeline.GetIngameSync()
	if err != nil {
		writeJson(w, http.StatusInternalServerError, err.Error())
		return
	}
	if _, _, err := easyjson.MarshalToHTTPResponseWriter(data, w); err != nil {
		log.Error().Err(err).Msg("failed to marshal lineups")
		writeJson(w, http.StatusInternalServerError, err.Error())
		return
	}
}

func (router *syncRouter) getMvpData(w http.ResponseWriter, r *http.Request) {
	if name, ok := router.deps.pipeline.GetMvpName(); ok {
		w.Write([]byte(name))
		return
	}

	writeJson(w, http.StatusBadRequest, "mvp not found")
}

func (router *syncRouter) getData(w http.ResponseWriter, r *http.Request) {
	if data, err := router.deps.pipeline.GetHistory(); err != nil {
		writeJson(w, http.StatusBadRequest, err.Error())
		return
	} else {
		w.Write(data)
	}
}
