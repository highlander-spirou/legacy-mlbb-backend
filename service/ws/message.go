package ws

import (
	"github.com/rs/zerolog/log"
)

type Message struct {
	ClientId string
	Payload  []byte
}

func (m *Manager) Direct(id string, msg []byte) {
	c, ok := m.hub.clients[id]
	if !ok {
		log.Fatal().Str("clientId", id).Msg("client not found")
	}
	c.send <- msg
}

func (m *Manager) Broadcast(msg []byte) {
	for _, c := range m.hub.clients {
		c.send <- msg
	}
}

func (m *Manager) DirectGroup(clientType string, msg []byte) {
	var list []string

	switch ClientType(clientType) {
	case CLIENT_STREAM:
		list = m.hub.streamClients
	case CLIENT_CONTROL:
		list = m.hub.controlClients
	default:
		log.Fatal().Str("clientType", clientType).Msg("unknown client type")
	}

	for _, clientId := range list {
		if c, ok := m.hub.clients[clientId]; ok {
			/*
				This should be non blocking, since this is an asynchronous action. If one of the client fails,
				this should fall back to the default case rather than blocks the caller indefinitely
			*/
			select {
			case c.send <- msg:
			default:
				log.Warn().Str("clientId", clientId).Msg("cannot send ws message to client")
			}
		}
	}
}
