package ws

import (
	"slices"
	"sync"

	"github.com/rs/zerolog/log"

	"mlbb_backend/core/interfaces/protobuf"
)

type clientMessage struct {
	ClientId string
	Payload  *protobuf.Message
}

type hub struct {
	mu             sync.Mutex
	clients        map[string]*client
	streamClients  []string
	controlClients []string
	msgCh          chan clientMessage
}

func newHub() *hub {
	h := &hub{
		clients: make(map[string]*client),
		msgCh:   make(chan clientMessage, 20),
	}

	return h
}

func (h *hub) register(c *client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.clients[c.id] = c
	switch c.clientType {
	case CLIENT_STREAM:
		h.streamClients = append(h.streamClients, c.id)
	case CLIENT_CONTROL:
		h.controlClients = append(h.controlClients, c.id)
	default:
		log.Fatal().Msgf("invalid client type %v", c.clientType)
	}
}

func (h *hub) deregister(c *client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.clients[c.id]; ok {
		delete(h.clients, c.id)
		close(c.send)
		if c.clientType == CLIENT_STREAM {
			slices.DeleteFunc(h.streamClients, func(s string) bool { return s == c.id })
		}
		if c.clientType == CLIENT_CONTROL {
			slices.DeleteFunc(h.controlClients, func(s string) bool { return s == c.id })
		}
	}
}
