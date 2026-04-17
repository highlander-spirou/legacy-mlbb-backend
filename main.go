package main

import (
	"net/http"

	"github.com/rs/zerolog/log"

	"mlbb_backend/core/config"
	"mlbb_backend/service/api"
	"mlbb_backend/service/db"
	"mlbb_backend/service/pipeline"
	"mlbb_backend/service/syncer"
	"mlbb_backend/service/ws"
)

func main() {
	db.GetDb()
	cfg := config.GetConfig()
	wsManager := ws.NewManager()
	pipelineManager := pipeline.NewManager(wsManager)

	syncEngine := syncer.NewEngine(wsManager)
	syncEngine.RegisterCommon(
		syncer.SyncPage(), syncer.SyncBottomPanel(), syncer.SyncSidePanel(), syncer.SyncPause(pipelineManager),
		syncer.SyncMatchupPanel(), syncer.SyncLastPick(), syncer.SyncPosition(), syncer.SyncShowBanpick(),
		syncer.SyncBestOfData(pipelineManager), syncer.SyncBestOfSelection(), syncer.SyncPipelineStatus(pipelineManager),
		syncer.SyncCurrentMatch(), syncer.SyncSeriesDetails(), syncer.SyncCombatDmg(),
	)
	syncEngine.RegisterControl()
	syncEngine.RegisterStream()

	wsManager.InjectSyncer(syncEngine)

	server := api.NewHttpServer(wsManager, pipelineManager)

	log.Info().Msg("Starting server at http://localhost:" + cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, server); err != nil {
		log.Fatal().Err(err).Msg("Server failed")
	}
}
