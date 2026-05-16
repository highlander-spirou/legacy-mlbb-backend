package ws

import (
	"errors"
	"net/http"
	"slices"

	"github.com/gorilla/websocket"
	"github.com/rs/zerolog/log"

	"mlbb_backend/core"
	"mlbb_backend/core/config"
)

type Manager struct {
	Upgrader *websocket.Upgrader
	hub      *hub
	syncer   core.Syncer
}

func NewManager() *Manager {
	upgrader := &websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			origin := r.Header.Get("Origin")
			return origin != "" && slices.Contains(config.GetConfig().AllowedOrigins, origin)
		},
	}

	return &Manager{
		Upgrader: upgrader,
		hub:      newHub(),
	}
}

func (m *Manager) InjectSyncer(syncer core.Syncer) {
	m.syncer = syncer
}

func (m *Manager) ServeWs(w http.ResponseWriter, r *http.Request) error {
	clientId := r.URL.Query().Get("id")
	if clientId == "" {
		err := errors.New("clientId is empty")
		log.Error().Err(err)
		return err
	}
	clientType, err := ParseClientType(r.URL.Query().Get("type"))
	if err != nil {
		log.Error().Err(err)
		return err
	}

	conn, err := m.Upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Error().Err(err).Msg("failed to establish websocket connection")
		return err
	}

	c := newClient(clientId, clientType, conn, m.hub.deregister)

	m.hub.register(c)

	go c.writePump()
	go c.readPump(m.hub.msgCh)

	err = m.syncer.RunInitialSync(clientId, string(clientType))
	if err != nil {
		return err
	}
	log.Debug().Str("clientId", clientId).Str("type", string(clientType)).Msg("client connected")
	return nil
}
