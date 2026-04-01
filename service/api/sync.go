package api

import (
	"net/http"
)

type syncRouter struct {
	deps *deps
}

func loadSyncRouter(deps *deps) http.Handler {
	router := &syncRouter{deps: deps}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /mvp", router.getMvpData)
	mux.HandleFunc("GET /data", router.getData)

	return mux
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
