package db

import (
	"database/sql"
	"sync"

	"mlbb_backend/core/config"

	"github.com/rs/zerolog/log"
	_ "modernc.org/sqlite"
)

type Db struct {
	db *sql.DB
}

func newDbService(cfg *config.Config) *Db {

	db, err := sql.Open("sqlite", cfg.DbPath+"/data.db")

	if err != nil {
		log.Fatal().Err(err).Msg("failed to open db")
	}

	if err := optimizeDb(db); err != nil {
		log.Fatal().Err(err).Msg("failed to optimize db")
	}

	if err := createTableChampionArchive(db); err != nil {
		log.Fatal().Err(err).Msg("failed to create table champion_archive")
	}

	if err := createTableBanPickStat(db); err != nil {
		log.Fatal().Err(err).Msg("failed to create table banpickstats")
	}

	if err := createTableTeamInfo(db); err != nil {
		log.Fatal().Err(err).Msg("failed to create table team_info")
	}

	if err := createTableCurrentSeries(db); err != nil {
		log.Fatal().Err(err).Msg("failed to create table current_series")
	}

	if err := createTableCurrentMatch(db); err != nil {
		log.Fatal().Err(err).Msg("failed to create table current_match")
	}

	if err := createTableHistory(db); err != nil {
		log.Fatal().Err(err).Msg("failed to create table match_history")
	}

	if err := createLineup(db); err != nil {
		log.Fatal().Err(err).Msg("failed to create lineup table")
	}

	if err := createStateTable(db); err != nil {
		log.Fatal().Err(err).Msg("failed to create state table")
	}

	if err := createPositionsTable(db); err != nil {
		log.Fatal().Err(err).Msg("failed to create positions table")
	}

	return &Db{
		db: db,
	}
}

var (
	instance *Db
	once     sync.Once
)

func GetDb() *Db {
	once.Do(func() {
		instance = newDbService(config.GetConfig())
	})
	return instance
}
