package pipeline

import (
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/rs/zerolog/log"

	"mlbb_backend/core/config"
)

type Recorder struct {
	db *sql.DB
}

func NewRecorder() *Recorder {
	host := "127.0.0.1"
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s)/%s?parseTime=true", config.GetConfig().DbUser, config.GetConfig().DbPassword, host, "datalake",
	)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal().Msgf("Error opening %s: %v", "datalake", err)
	}

	if err := db.Ping(); err != nil {
		log.Fatal().Msgf("Could not ping %s: %v", "datalake", err)
	}

	return &Recorder{
		db: db,
	}
}

func (r *Recorder) AddRecord(battleid string, data any) {
	if dataByte, err := json.Marshal(data); err != nil {
		log.Err(err).Msg("Error marshalling recording data")
	} else {
		if _, err := r.db.Exec(
			`
INSERT INTO raw_events(battleid, payload) VALUES (?, ?)
`, battleid, string(dataByte),
		); err != nil {
			log.Err(err).Msg("Error inserting recording")
		}
	}
}
