package db

import "database/sql"

func optimizeDb(db *sql.DB) error {
	_, err := db.Exec(
		`
PRAGMA journal_mode = WAL;
PRAGMA synchronous = OFF;
PRAGMA temp_store = MEMORY;
PRAGMA foreign_keys = OFF;        
`,
	)
	return err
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
    id            TEXT PRIMARY KEY,
    total         INTEGER,
    match_num     INTEGER DEFAULT 0,
    team_1_name   TEXT UNIQUE,
    team_2_name   TEXT UNIQUE,
    team_1_wins   INTEGER DEFAULT 0,
    team_2_wins   INTEGER DEFAULT 0
)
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
    alias TEXT NOT NULL UNIQUE,
    exp   TEXT,
    jgl   TEXT,
    mid   TEXT,
    roam  TEXT,
    gold  TEXT
)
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
    show_banpick   INTEGER,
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
