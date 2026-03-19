package pipeline

import (
	"context"
	"errors"
	"sync/atomic"

	"github.com/rs/zerolog/log"

	"mlbb_backend/core"
	"mlbb_backend/core/interfaces/protobuf"
)

//type pipeline struct {
//	ws    core.Websocket
//	state atomic.Int32 // state must be an atomic value
//
//	tracker   *errorRateTracker
//	fetcher   *fetcher
//	analytics *analytics
//	cancels   map[string]context.CancelFunc
//
//	flowCh      chan []byte   // channel to transfer body from fetcher to analytics
//	toleranceCh chan struct{} // notify tolerance exceeded, from errorRateTracker to pipeline
//	doneCh      chan struct{} // notify game has ended, from analytics to pipeline. This channel is owned by analytics (analytics goroutine closes the channel)
//	baseCtx     context.Context
//}
//

//

//
//func (p *pipeline) interruptFetcher() error {
//	if p.state.Load() != int32(protobuf.PipelineEnum_STATE_RUNNING) {
//		return errors.New("pipeline is not running")
//	}
//
//	if cancel, exists := p.cancels["fetcher"]; exists && cancel != nil {
//		cancel()
//	} else {
//		log.Fatal().Msg("fetcher is not running")
//	}
//	p.cancels["fetcher"] = nil
//	p.changeState(protobuf.PipelineEnum_STATE_DEGRADED)
//
//	return nil
//}
//
///*
//disrupt triggers when tolerence channel being put (due to error tracker being fulled). If it happens,
//stop the fetcher goroutine and change the state to STATE_DEGRADED. Also, send event to notify all subscribers
//*/
//func (p *pipeline) disrupt() {
//	log.Debug().Msg("disrupt goroutine running")
//	defer func() {
//		log.Debug().Msg("disrupt goroutine closing")
//	}()
//
//	for range p.toleranceCh {
//		log.Debug().Msg("tolerance reached, fetcher goroutine is closing")
//		p.interruptFetcher()
//	}
//}
//
//func (p *pipeline) rerun() error {
//	if p.state.Load() != int32(protobuf.PipelineEnum_STATE_DEGRADED) {
//		return errors.New("pipeline state invalid")
//	}
//
//	p.tracker.reset()
//	fetcherCtx, fetcherCancel := context.WithCancel(p.baseCtx)
//	p.cancels["fetcher"] = fetcherCancel
//	go p.fetcher.start(fetcherCtx)
//
//	p.changeState(protobuf.PipelineEnum_STATE_RUNNING)
//	return nil
//}
//
///*
//done triggers when "end" state has been reaches, emitted by analytics.
//*/
//func (p *pipeline) done() {
//	log.Debug().Msg("done goroutine running")
//	defer func() {
//		log.Debug().Msg("done goroutine closes")
//	}()
//	for range p.doneCh {
//		for key := range p.cancels {
//			p.cancels[key]()
//			p.cancels[key] = nil
//		}
//		p.changeState(protobuf.PipelineEnum_STATE_DONE)
//		return
//	}
//}
//
//func (p *pipeline) cleanUp() {
//	for key, cancel := range p.cancels {
//		if cancel != nil {
//			cancel()
//		}
//		p.cancels[key] = nil
//	}
//
//	close(p.toleranceCh)
//	close(p.flowCh)
//
//	p.changeState(protobuf.PipelineEnum_STATE_NOT_READY)
//}
//

type pipeline struct {
	ws    core.Websocket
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

	battleid string
}

func newPipeline(ws core.Websocket) (*pipeline, error) {
	historyData, err := newHistory()
	if err != nil {
		return nil, err
	}

	toleranceCh := make(chan struct{})
	dataCh := make(chan []byte)

	p := &pipeline{
		ws:              ws,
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

// TODO: monitor the toleranceCh to stops the fetcher on error accumulates
