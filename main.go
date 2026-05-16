package main

import (
	"net/http"

	"github.com/rs/zerolog/log"

	"mlbb_backend/api"
	"mlbb_backend/core/config"
	"mlbb_backend/platform/db"
	"mlbb_backend/platform/ws"
	current_match "mlbb_backend/services/current-match"
	"mlbb_backend/services/pipeline"
	"mlbb_backend/services/syncer"
)

func main() {
	tournamentDb := db.NewTournament()

	wsManager := ws.NewManager()
	pipelineManager := pipeline.NewManager(wsManager, tournamentDb)

	syncEngine := syncer.NewEngine(wsManager)

	syncEngine.RegisterCommon(syncer.SyncSeriesName(tournamentDb))

	//syncEngine.RegisterCommon(
	//	syncer.SyncPage(), syncer.SyncBottomPanel(), syncer.SyncSidePanel(), syncer.SyncPause(pipelineManager),
	//	syncer.SyncMatchupPanel(), syncer.SyncLastPick(), syncer.SyncPosition(), syncer.SyncShowBanpick(),
	//	syncer.SyncBestOfData(pipelineManager), syncer.SyncBestOfSelection(), syncer.SyncPipelineStatus(pipelineManager),
	//	syncer.SyncCurrentMatch(), syncer.SyncSeriesDetails(), syncer.SyncCombatDmg(),
	//)
	//syncEngine.RegisterControl()
	//syncEngine.RegisterStream()
	//
	wsManager.InjectSyncer(syncEngine)

	currentMatchSrv := current_match.NewService(tournamentDb, wsManager)

	server := api.NewHttpServer(wsManager, pipelineManager, tournamentDb, currentMatchSrv)

	log.Info().Msg("Starting server at http://localhost:" + config.GetConfig().Port)
	if err := http.ListenAndServe(":"+config.GetConfig().Port, server); err != nil {
		log.Fatal().Err(err).Msg("Server failed")
	}
}
