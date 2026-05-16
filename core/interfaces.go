package core

import (
	"database/sql"
	"net/http"

	"mlbb_backend/core/dto/protobuf"
)

type Db interface {
	WithTransaction(fn func(tx *sql.Tx) error) error
	GetDb() *sql.DB
}

type Pipeline interface {
	NewPipeline() error
	StartPipeline(battleid string) error
	ReRun() error
	DeletePipeline() error
	InteruptPipeline() error
	GetStatus() protobuf.SyncMessage_PipelineStatus_PipelineEnum
	GetPauseStatus() bool
	GetMvpName() (string, bool)
	GetBestOfData() ([]*protobuf.GameUpdateMessage_Bestof, error)
	GetHistory() ([]byte, error)
}

type Websocket interface {
	ServeWs(w http.ResponseWriter, r *http.Request) error
	Broadcast(msg []byte)
	DirectGroup(clientType string, msg []byte)
	Direct(clientId string, msg []byte)
	InjectSyncer(syncer Syncer)
}

type Syncer interface {
	RunInitialSync(clientId, clientType string) error
}
