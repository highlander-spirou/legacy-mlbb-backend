package syncer

import (
	"github.com/rs/zerolog/log"

	"mlbb_backend/core"
)

// SyncTask is an interface for sync function
type SyncTask func() ([]byte, error)

type Engine struct {
	ws           core.Websocket
	commonTasks  []SyncTask
	controlTasks []SyncTask
	streamTasks  []SyncTask
}

func NewEngine(ws core.Websocket) *Engine {
	return &Engine{
		ws: ws,
	}
}

func (e *Engine) RegisterCommon(tasks ...SyncTask) {
	e.commonTasks = append(e.commonTasks, tasks...)
}
func (e *Engine) RegisterControl(tasks ...SyncTask) {
	e.controlTasks = append(e.controlTasks, tasks...)
}
func (e *Engine) RegisterStream(tasks ...SyncTask) {
	e.streamTasks = append(e.streamTasks, tasks...)
}

func (e *Engine) RunInitialSync(clientId, clientType string) error {

	var tasks []SyncTask

	// append basic task (common in both client type)
	tasks = append(tasks, e.commonTasks...)

	switch clientType {
	case "stream":
		tasks = append(tasks, e.streamTasks...)
	case "control":
		tasks = append(tasks, e.controlTasks...)
	}

	for _, task := range tasks {
		msgByte, err := task()
		if err != nil {
			log.Error().Err(err).Msg("Failed to sync")
			continue
		}
		e.ws.Direct(clientId, msgByte)
	}

	return nil
}
