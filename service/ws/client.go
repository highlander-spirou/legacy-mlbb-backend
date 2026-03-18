package ws

import (
	"errors"
	"time"

	"github.com/gorilla/websocket"
	"github.com/rs/zerolog/log"
	"google.golang.org/protobuf/proto"

	"mlbb_backend/core/interfaces/protobuf"
)

type ClientType string

// TODO: migrate this to protobuf
const (
	CLIENT_STREAM  ClientType = "stream"
	CLIENT_CONTROL ClientType = "control"
)

func ParseClientType(s string) (ClientType, error) {
	var validClientTypes = map[string]ClientType{
		"stream":  CLIENT_STREAM,
		"control": CLIENT_CONTROL,
	}
	if clientType, exists := validClientTypes[s]; exists {
		return clientType, nil
	}
	return "", errors.New("invalid client type")
}

type client struct {
	id         string
	clientType ClientType
	conn       *websocket.Conn
	send       chan []byte // send is a channel that enable Hub to sends protobuf messages to client
	deregister func(*client)
}

func newClient(clientId string, clientType ClientType, conn *websocket.Conn, deregister func(*client)) *client {
	return &client{
		id:         clientId,
		clientType: clientType,
		send:       make(chan []byte, 32), // allow up to 32 queued message
		conn:       conn,
		deregister: deregister,
	}
}

func (c *client) writePump() {
	defer func() {
		c.conn.WriteMessage(websocket.CloseMessage, []byte{})
		c.conn.Close()
	}()

	for message := range c.send {
		c.conn.SetWriteDeadline(time.Now().Add(time.Second * 15))
		if err := c.conn.WriteMessage(websocket.BinaryMessage, message); err != nil {
			log.Error().Err(err).Msgf("error writing message to client %v", message)
			return
		}
	}
}

func (c *client) readPump(msgCh chan<- clientMessage) {
	defer func() {
		c.conn.Close()
		c.deregister(c)
	}()

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("error: %v", err)
			}
			break
		}

		var msg protobuf.Message
		if err := proto.Unmarshal(message, &msg); err != nil {
			log.Fatal().Err(err).Msg("failed to unmarshal protobuf message from client")
		}

		msgCh <- clientMessage{
			ClientId: c.id,
			Payload:  &msg,
		}
	}
}
