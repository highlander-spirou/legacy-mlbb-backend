package db

import (
	"database/sql"

	"github.com/rs/zerolog/log"
)

func verifyFkConstraint(db *sql.DB) error {
	var data int
	if err := db.QueryRow(`PRAGMA foreign_keys`).Scan(&data); err != nil {
		return err
	}
	if data < 1 {
		log.Fatal().Msg("pragma foreign_keys not supported")
	}

	return nil
}

func createTableChampionArchive(db *sql.DB) error {
	_, err := db.Exec(
		`
CREATE TABLE IF NOT EXISTS champion_archive
(
    id   INTEGER PRIMARY KEY,
    name TEXT UNIQUE
);
`,
	)
	return err
}

func createTableBanPickStat(db *sql.DB) error {
	_, err := db.Exec(
		`
CREATE TABLE IF NOT EXISTS banpickstats
(
    id    INTEGER PRIMARY KEY,
    picks INTEGER DEFAULT 0,
    bans  INTEGER DEFAULT 0,
    wins  INTEGER DEFAULT 0
);
`,
	)
	return err
}

func createTableTeamInfo(db *sql.DB) error {
	_, err := db.Exec(
		`
CREATE TABLE IF NOT EXISTS team_info
(
    alias     TEXT PRIMARY KEY,
    full_name TEXT,
    country   TEXT NOT NULL,
    coach     TEXT
)
`,
	)
	return err
}

func createTableCurrentSeries(db *sql.DB) error {
	_, err := db.Exec(
		`
CREATE TABLE IF NOT EXISTS current_series
(
  id          INTEGER PRIMARY KEY,
  name        TEXT,
  total       INTEGER,
  team_1_name TEXT UNIQUE NOT NULL,
  team_2_name TEXT UNIQUE NOT NULL,
  team_1_wins INTEGER DEFAULT 0,
  team_2_wins INTEGER DEFAULT 0,

  CONSTRAINT fk_team_1
    FOREIGN KEY (team_1_name)
      REFERENCES team_info (alias)
      ON UPDATE CASCADE
      ON DELETE RESTRICT,

  CONSTRAINT fk_team_2
    FOREIGN KEY (team_2_name)
      REFERENCES team_info (alias)
      ON UPDATE CASCADE
      ON DELETE RESTRICT
)
`,
	)
	return err
}

func createCurrentSeriesTrigger(db *sql.DB) error {
	_, err := db.Exec(
		`
CREATE TRIGGER IF NOT EXISTS check_series_count_after_insert
  AFTER INSERT
  ON current_series
  WHEN (SELECT COUNT(*)
        FROM current_series) >= 2
BEGIN
  SELECT RAISE(ABORT, 'Maximum series count (1) reached');
END
`,
	)
	return err
}

func createTableCurrentMatch(db *sql.DB) error {
	_, err := db.Exec(
		`
CREATE TABLE IF NOT EXISTS current_match
(
  id    INTEGER PRIMARY KEY,
  alias TEXT NOT NULL,
  exp   TEXT DEFAULT '',
  jgl   TEXT DEFAULT '',
  mid   TEXT DEFAULT '',
  roam  TEXT DEFAULT '',
  gold  TEXT DEFAULT '',

  CONSTRAINT fk_match_alias
    FOREIGN KEY (alias)
      REFERENCES team_info (alias)
      ON UPDATE CASCADE
      ON DELETE RESTRICT
)
`,
	)
	return err
}

func createCurrentMatchTrigger(db *sql.DB) error {
	_, err := db.Exec(
		`
CREATE TRIGGER IF NOT EXISTS check_match_count_after_insert
  AFTER INSERT
  ON current_match
  WHEN (SELECT COUNT(*)
        FROM current_match) > 2
BEGIN
  SELECT RAISE(ABORT, 'Maximum team count (2) reached');
END
`,
	)
	return err
}

func createTableHistory(db *sql.DB) error {
	_, err := db.Exec(
		`
CREATE TABLE IF NOT EXISTS match_history
(
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    match_id    TEXT UNIQUE,
    battle_id   TEXT UNIQUE,
    series_id   TEXT,
    match_order INT,
    win_team    TEXT,
    duration    INT
)
`,
	)
	return err
}

func createLineup(db *sql.DB) error {
	_, err := db.Exec(
		`
CREATE TABLE IF NOT EXISTS lineups
(
    id     string PRIMARY KEY,
    team   string NOT NULL,
    lineup string UNIQUE
)
`,
	)
	return err
}

func createStateTable(db *sql.DB) error {
	_, err := db.Exec(
		`
CREATE TABLE IF NOT EXISTS states
(
  id             INTEGER PRIMARY KEY AUTOINCREMENT,
  page           INTEGER,
  bottom_panel   INTEGER,
  side_panel     INTEGER,
  matchup        INTEGER,
  last_pick      INTEGER,
  last_pick_swap INTEGER,
  last_pick_id   TEXT,
  show_banpick   INTEGER,
  combat_dmg     INTEGER,
  best_ofs       TEXT
)
`,
	)
	return err
}

func createPositionsTable(db *sql.DB) error {
	_, err := db.Exec(
		`
CREATE TABLE IF NOT EXISTS positions
(
    id   INTEGER PRIMARY KEY,
    name TEXT
)`,
	)
	return err
}
