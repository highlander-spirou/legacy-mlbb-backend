package pipeline

import (
	"context"
	"errors"
	"sync/atomic"

	"github.com/rs/zerolog/log"

	"mlbb_backend/core"
	"mlbb_backend/core/dto/protobuf"
	"mlbb_backend/platform/db"
)

type pipeline struct {
	ws    core.Websocket
	db    *db.Tournament
	state atomic.Int32

	tracker         *errorRateTracker
	history         *History
	intervalControl *intervalControl

	pipelineCtx    context.Context
	pipelineCancel context.CancelFunc
	fetcherCtx     context.Context
	fetcherCancel  context.CancelFunc

	dataCh      chan []byte
	toleranceCh chan struct{}
	recorder    *Recorder

	battleid string
}

func newPipeline(ws core.Websocket, db *db.Tournament) (*pipeline, error) {
	historyData, err := newHistory()
	if err != nil {
		return nil, err
	}

	toleranceCh := make(chan struct{})
	dataCh := make(chan []byte)

	p := &pipeline{
		ws:              ws,
		db:              db,
		state:           atomic.Int32{},
		tracker:         newErrorRateTracker(toleranceCh),
		history:         historyData,
		intervalControl: newIntervalControl(),
		dataCh:          dataCh,
		toleranceCh:     toleranceCh,
	}

	p.changeState(protobuf.SyncMessage_PipelineStatus_IDLE)

	return p, nil
}

func (p *pipeline) changeState(state protobuf.SyncMessage_PipelineStatus_PipelineEnum) {
	p.state.Store(int32(state))
	msgByte, err := protobuf.ComposePipelineStatusMsg(state)
	if err != nil {
		log.Fatal().Err(err).Msg("error marshalling pipeline status")
		return
	}
	p.ws.Broadcast(msgByte)
}

func (p *pipeline) start(battleid string) error {
	if p.state.Load() != int32(protobuf.SyncMessage_PipelineStatus_IDLE) {
		return errors.New("pipeline state invalid")
	}

	if battleid == "" {
		return errors.New("battleid can not be empty")
	}

	p.battleid = battleid

	// TODO: check if battle id against database to prevent update post game data
	p.pipelineCtx, p.pipelineCancel = context.WithCancel(context.Background())
	p.fetcherCtx, p.fetcherCancel = context.WithCancel(context.Background())

	go p.fetcher()
	go p.processData()
	go p.tracker.start(p.pipelineCtx)
	p.recorder = NewRecorder()
	p.changeState(protobuf.SyncMessage_PipelineStatus_RUNNING)

	return nil
}

func (p *pipeline) interruptFetcher() error {
	if protobuf.SyncMessage_PipelineStatus_PipelineEnum(p.state.Load()) == protobuf.SyncMessage_PipelineStatus_RUNNING {
		if p.fetcherCancel != nil {
			p.fetcherCancel()
			p.changeState(protobuf.SyncMessage_PipelineStatus_DEGRADED)
			p.fetcherCtx, p.fetcherCancel = nil, nil
			return nil
		} else {
			return errors.New("cancel function invalid")
		}
	}

	return errors.New("pipeline state invalid")
}

func (p *pipeline) rerun() error {
	if protobuf.SyncMessage_PipelineStatus_PipelineEnum(p.state.Load()) == protobuf.SyncMessage_PipelineStatus_DEGRADED {
		p.fetcherCtx, p.fetcherCancel = context.WithCancel(context.Background())
		go p.fetcher()
		p.changeState(protobuf.SyncMessage_PipelineStatus_RUNNING)
		return nil
	}
	return errors.New("pipeline state invalid")
}

func (p *pipeline) cleanUp() {
	if p.pipelineCancel != nil {
		p.pipelineCancel()
	}
	if p.fetcherCancel != nil {
		p.fetcherCancel()
	}
	p.changeState(protobuf.SyncMessage_PipelineStatus_DONE)
}

func (p *pipeline) monitorTolerance() {
	select {
	case <-p.toleranceCh:
		log.Info().Msg("tolerance channel full")
		if p.fetcherCancel != nil {
			p.fetcherCancel()
		}
	}
}
