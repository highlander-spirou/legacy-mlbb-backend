package pipeline

import (
	"encoding/json"
	"errors"

	"mlbb_backend/core"
	"mlbb_backend/core/dto/protobuf"
	"mlbb_backend/platform/db"
)

type Manager struct {
	pipeline *pipeline
	ws       core.Websocket
	db       *db.Tournament
}

func NewManager(wsManager core.Websocket, db *db.Tournament) *Manager {
	m := &Manager{
		pipeline: nil,
		ws:       wsManager,
		db:       db,
	}

	return m
}

func (m *Manager) NewPipeline() error {
	if m.pipeline == nil {
		if p, err := newPipeline(m.ws, m.db); err != nil {
			return err
		} else {
			m.pipeline = p
		}
		return nil
	}
	return errors.New("pipeline already exists")
}

func (m *Manager) StartPipeline(battleid string) error {
	if m.pipeline == nil {
		return errors.New("pipeline is not created")
	}
	return m.pipeline.start(battleid)
}

func (m *Manager) InteruptPipeline() error {
	if m.pipeline == nil {
		return errors.New("pipeline is not created")
	}
	return m.pipeline.interruptFetcher()
}

func (m *Manager) ReRun() error {
	if m.pipeline == nil {
		return errors.New("pipeline is not created")
	}
	return m.pipeline.rerun()
}

func (m *Manager) DeletePipeline() error {
	if m.pipeline == nil {
		return errors.New("pipeline is not created")
	}

	m.pipeline.cleanUp()
	m.pipeline = nil
	msgByte, err := protobuf.ComposePipelineStatusMsg(protobuf.SyncMessage_PipelineStatus_NOT_READY)
	if err != nil {
		return err
	}
	m.ws.Broadcast(msgByte)
	return nil
}

func (m *Manager) GetStatus() protobuf.SyncMessage_PipelineStatus_PipelineEnum {
	if m.pipeline == nil {
		return protobuf.SyncMessage_PipelineStatus_NOT_READY
	} else {
		return protobuf.SyncMessage_PipelineStatus_PipelineEnum(m.pipeline.state.Load())
	}
}

func (m *Manager) GetPauseStatus() bool {
	if m.pipeline == nil {
		return true
	}
	if m.GetStatus() != protobuf.SyncMessage_PipelineStatus_RUNNING {
		return true
	}

	return m.pipeline.history.IsPause
}

func (m *Manager) GetMvpName() (string, bool) {
	if m.pipeline == nil {
		return "", false
	}

	return m.pipeline.history.PostGame.Mvp, m.pipeline.history.PostGame.Mvp != ""
}

func (m *Manager) GetBestOfData() ([]*protobuf.GameUpdateMessage_Bestof, error) {
	if m.pipeline == nil {
		return nil, errors.New("pipeline is not created")
	}

	return m.pipeline.extractBestOf(), nil
}

func (m *Manager) GetHistory() ([]byte, error) {
	if m.pipeline == nil {
		return nil, errors.New("pipeline is not created")
	}

	data, err := json.Marshal(m.pipeline.history)
	if err != nil {
		return nil, err
	}

	return data, nil
}
