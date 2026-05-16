package pipeline

import (
	"context"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/rs/zerolog/log"

	"mlbb_backend/core/config"
	"mlbb_backend/core/dto/protobuf"
	"mlbb_backend/core/request"
)

func (p *pipeline) fetcher() {
	defer func() {
		if err := recover(); err != nil {
			log.Fatal().Err(err.(error)).Msg("fetcher start panic")
		} else {
			p.intervalControl.shortEwma.reset(0)
			p.intervalControl.currentInterval = 0
			msgByte, err := protobuf.ComposeNetworkStatusMsg(
				p.intervalControl.currentInterval, p.intervalControl.shortEwma.value,
			)
			if err != nil {
				log.Error().Err(err).Msg("failed to compose network status message")
			}
			p.ws.DirectGroup("control", msgByte)
		}
	}()

	dropCount := 0
	ticker := time.NewTicker(defaultInterval * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-p.fetcherCtx.Done():
			return
		case <-ticker.C:
			start := time.Now()
			body, err := fetchRealtimeData(p.battleid, p.fetcherCtx)
			if err != nil {
				if errors.Is(err, context.Canceled) {
					log.Debug().Msg("fetcher goroutine is closing due to context canceled")
					return
				}

				log.Error().Err(err).Msg("error fetching data")
				p.tracker.addError()
			}
			select {
			case p.dataCh <- body:
			default:
				dropCount++
				log.Debug().Int("drop_count", dropCount).Msg("response is dropped because analytics channel is blocked")
			}

			latency := time.Since(start)
			latencyMs := float64(latency.Milliseconds())
			if p.intervalControl.tryUpdateInterval(latencyMs) {
				ticker.Reset(time.Duration(p.intervalControl.currentInterval) * time.Millisecond)
				msgByte, err := protobuf.ComposeNetworkStatusMsg(
					p.intervalControl.currentInterval, p.intervalControl.shortEwma.value,
				)
				if err != nil {
					log.Error().Err(err).Msg("failed to compose network status message")
				}
				p.ws.DirectGroup("control", msgByte)
			}
		}
	}
}

func fetchRealtimeData(battleid string, ctx context.Context) ([]byte, error) {
	cfg := config.GetConfig()
	client := request.GetInstance()
	resp, err := client.Get(cfg.GameServerUrl+"/battledata", map[string]string{"battleid": battleid}, ctx)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("error with status code " + resp.Status)
	}

	return io.ReadAll(resp.Body)
}

func fetchEndData(battleid string) ([]byte, error) {
	ctx := context.Background()
	cfg := config.GetConfig()
	client := request.GetInstance()
	resp, err := client.Get(cfg.GameServerUrl+"/postdata", map[string]string{"battleid": battleid}, ctx)

	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("error with status code " + resp.Status)
	}
	return io.ReadAll(resp.Body)
}
