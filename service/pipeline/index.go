package pipeline

import (
	"errors"

	"mlbb_backend/core"
	"mlbb_backend/core/interfaces/ezjson"
	"mlbb_backend/core/interfaces/protobuf"
)

type Manager struct {
	pipeline *pipeline
	ws       core.Websocket
}

func NewManager(wsManager core.Websocket) *Manager {
	m := &Manager{
		pipeline: nil,
		ws:       wsManager,
	}

	return m
}

func (m *Manager) NewPipeline() error {
	if m.pipeline == nil {
		if p, err := newPipeline(m.ws); err != nil {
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

	return m.pipeline.history.isClockStart
}

func (m *Manager) GetMvpName() (string, bool) {
	if m.pipeline == nil {
		return "", false
	}

	return m.pipeline.history.postGame.mvp, m.pipeline.history.postGame.mvp != ""
}

func (m *Manager) GetBanpickSync() (ezjson.BanpickSyncDTO, error) {
	if m.pipeline == nil {
		return ezjson.BanpickSyncDTO{}, errors.New("pipeline is not created")
	}
	return ezjson.BanpickSyncDTO{
		Time:      m.pipeline.history.clock,
		Phase:     m.pipeline.history.phase,
		BanTurn:   m.pipeline.history.banData.turn,
		Bans:      m.pipeline.history.banData.bans,
		PickTurn:  m.pipeline.history.pickData.turn,
		TempPicks: m.pipeline.history.pickData.tempPicks,
	}, nil
}

func (m *Manager) GetIngameSync() (ezjson.IngameSyncDTO, error) {
	if m.pipeline == nil {
		return ezjson.IngameSyncDTO{}, errors.New("pipeline is not created")
	}
	return ezjson.IngameSyncDTO{
		Time:        m.pipeline.history.clock,
		Phase:       m.pipeline.history.phase,
		Runes:       m.pipeline.history.runes,
		PicksByName: m.pipeline.history.picksByName,
		TeamData: [2]ezjson.TeamData{
			{
				Score:    m.pipeline.history.teamData[0].Score,
				Tower:    m.pipeline.history.teamData[0].Tower,
				Lord:     m.pipeline.history.teamData[0].Lord,
				Tortoise: m.pipeline.history.teamData[0].Tortoise,
				Money:    m.pipeline.history.teamData[0].Money,
			},
			{
				Score:    m.pipeline.history.teamData[1].Score,
				Tower:    m.pipeline.history.teamData[1].Tower,
				Lord:     m.pipeline.history.teamData[1].Lord,
				Tortoise: m.pipeline.history.teamData[1].Tortoise,
				Money:    m.pipeline.history.teamData[1].Money,
			},
		},
	}, nil
}

func (m *Manager) GetBestOfData() ([]*protobuf.GameUpdateMessage_Bestof, error) {
	if m.pipeline == nil {
		return nil, errors.New("pipeline is not created")
	}

	return m.pipeline.extractBestOf(), nil
}
