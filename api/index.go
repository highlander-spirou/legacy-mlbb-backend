package api

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/rs/cors"
	"github.com/rs/zerolog/log"

	"mlbb_backend/core"
	"mlbb_backend/core/config"
	"mlbb_backend/platform/db"
	current_match "mlbb_backend/services/current-match"
)

const (
	fallbackImg = "image.png"
)

func writeJson(w http.ResponseWriter, status int, msg any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	response := map[string]any{
		"msg": msg,
	}
	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, err.Error(), 500)
	}
}

func serveWs(ws core.Websocket) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := ws.ServeWs(w, r); err != nil {
			writeJson(w, http.StatusInternalServerError, err.Error())
		}
	}
}

type deps struct {
	pipeline core.Pipeline
	ws       core.Websocket
	db       *db.Tournament
}

func NewHttpServer(
	ws core.Websocket, pipline core.Pipeline, db *db.Tournament, currentMatchSrv *current_match.Service,
) http.Handler {
	d := &deps{pipeline: pipline, ws: ws, db: db}

	mux := http.NewServeMux()

	c := cors.New(
		cors.Options{
			AllowedOrigins:   config.GetConfig().AllowedOrigins,
			AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE"},
			AllowedHeaders:   []string{"*"},
			AllowCredentials: true,
		},
	)

	mux.Handle("/api/img/", http.StripPrefix("/api/img", loadImageRouters()))
	mux.Handle("/api/control/", http.StripPrefix("/api/control", loadControlRouter(d)))
	mux.Handle("/api/data/", http.StripPrefix("/api/data", loadDataRouter(d)))
	mux.Handle("/api/sync/", http.StripPrefix("/api/sync", loadSyncRouter(d)))
	mux.Handle("/api/test/", http.StripPrefix("/api/test", loadTestRouter(d)))
	mux.Handle("/api/current-match/", http.StripPrefix("/api/current-match", loadCurrentMatchRouter(currentMatchSrv)))

	mux.HandleFunc("/ws", serveWs(ws))

	cfg := config.GetConfig()
	if cfg.StaticPath != "" {
		fs := http.FileServer(http.Dir(cfg.StaticPath))
		mux.Handle("/", serveStatic(fs))
		log.Info().Msgf("Serving static files from %s", cfg.StaticPath)
	}

	return c.Handler(mux)
}

func serveStatic(fs http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/ws") ||
			strings.HasPrefix(r.URL.Path, "/api") {
			http.NotFound(w, r)
			return
		}

		cfg := config.GetConfig()
		// Check if file exists
		if _, err := os.Stat(filepath.Join(cfg.StaticPath, r.URL.Path)); os.IsNotExist(err) {
			// Serve index.html for all other routes
			http.ServeFile(w, r, filepath.Join(cfg.StaticPath, "index.html"))
			return
		}

		// Serve the static file
		fs.ServeHTTP(w, r)
	}
}

func serveImg(w http.ResponseWriter, r *http.Request, dir string, ext string, param string) {
	decoded, err := url.PathUnescape(param)
	if err != nil {
		log.Error().Err(err).Msgf("Failed to unescape %s", param)
	}
	filePath := filepath.Join(config.GetConfig().ImgPath, dir, decoded+"."+ext)
	if core.FileExist(filePath) {
		http.ServeFile(w, r, filePath)
	} else {
		log.Error().Msgf("File %s not exist", filePath)
		http.ServeFile(w, r, filepath.Join(config.GetConfig().ImgPath, fallbackImg))
	}
}

func imgHandler(dir string, ext string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		imgId := r.PathValue("id")
		serveImg(w, r, dir, ext, imgId)
	}
}

func loadImageRouters() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /player/{id}", imgHandler("hinhplayer", "png"))
	mux.HandleFunc("GET /runes/{id}", imgHandler("hinhrune", "webp"))
	mux.HandleFunc("GET /spell/{id}", imgHandler("hinhspell", "png"))
	mux.HandleFunc("GET /item/{id}", imgHandler("hinhtrangbi", "png"))
	mux.HandleFunc("GET /champ-ban/{id}", imgHandler("hinhtuong/ban", "png"))
	mux.HandleFunc("GET /champ-end/{id}", imgHandler("hinhtuong/end", "png"))
	mux.HandleFunc("GET /champ-item/{id}", imgHandler("hinhtuong/item", "png"))
	mux.HandleFunc("GET /champ-lastpick/{id}", imgHandler("hinhtuong/last-pick", "png"))
	mux.HandleFunc("GET /champ-mvp/{id}", imgHandler("hinhtuong/mvp", "png"))
	mux.HandleFunc("GET /champ-pick/{id}", imgHandler("hinhtuong/pick", "png"))
	mux.HandleFunc("GET /champ-waiting/{id}", imgHandler("hinhtuong/waiting", "png"))
	mux.HandleFunc("GET /teamicon/{id}", imgHandler("teamicon", "png"))
	mux.HandleFunc("GET /flag/{id}", imgHandler("flags", "png"))

	return mux
}
