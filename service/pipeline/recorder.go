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

func NewRecorder(battleid string) *Recorder {
	db, err := sql.Open(
		"sqlite",
		fmt.Sprintf(
			"%s/%s.db?_pragma=journal_mode(WAL)&_pragma=synchronous(OFF)&_pragma=temp_store(MEMORY)",
			config.GetConfig().DbPath,
			battleid,
		),
	)
	if err != nil {
		log.Fatal().Err(err).Msg("Error creating recorder")
	}
	if _, err := db.Exec(
		`
CREATE TABLE recordings (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  value TEXT
)
`,
	); err != nil {
		log.Fatal().Err(err).Msg("Error creating recordings tables")
	}
	return &Recorder{db: db}
}

func (r *Recorder) AddRecord(data any) {
	if dataByte, err := json.Marshal(data); err != nil {
		log.Err(err).Msg("Error marshalling recording data")
	} else {
		if _, err := r.db.Exec(
			`
INSERT INTO recordings(value) VALUES (?)
`, string(dataByte),
		); err != nil {
			log.Err(err).Msg("Error inserting recording")
		}
	}
}
