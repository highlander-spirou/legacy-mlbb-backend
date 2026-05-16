package db

import (
	"database/sql"
	"embed"
	"errors"

	"github.com/rs/zerolog/log"

	"mlbb_backend/core/dto/yada"
)

var (
	ErrCreateTx   = errors.New("error creating transaction")
	ErrCreateStmt = errors.New("error creating statement")
)

//go:embed dml/*.sql
var dml embed.FS

func WithTransaction(db *sql.DB, fn func(tx *sql.Tx) error) (err error) {
	tx, err := db.Begin()
	if err != nil {
		return errors.Join(ErrCreateTx, err)
	}

	defer func() {
		// Handling unexpected errors
		if r := recover(); r != nil {
			_ = tx.Rollback()
			log.Info().Err(r.(error)).Msg("Unexpected errors, rollback the transaction")
			// Re-panic any critical panic from the function
			panic(r)
		}

		// Handling expected errors
		if err != nil {
			if rbErr := tx.Rollback(); rbErr != nil {
				log.Fatal().Err(rbErr).Msg("Failed to rollback the transaction")
			}
			switch {
			case errors.Is(err, ErrCreateTx), errors.Is(err, ErrCreateStmt):
				log.Fatal().Err(err).Msg("database/sql package internal failure")
			}
			return
		}

		if cmErr := tx.Commit(); cmErr != nil {
			log.Fatal().Err(cmErr).Msg("Failed to commit the transaction")
		}
	}()
	return fn(tx)
}

func (t *Tournament) CreateSeries(seriesId string, total int) error {
	return WithTransaction(
		t.db,
		func(tx *sql.Tx) error {
			if _, err := tx.Exec(
				`
INSERT INTO current_series (id, total) VALUES (?, ?)
`, seriesId, total,
			); err != nil {
				log.Error().Err(err)
				return err
			}
			return nil
		},
	)
}

func (t *Tournament) DeleteSeries() error {
	return WithTransaction(
		t.db, func(tx *sql.Tx) error {
			if _, err := tx.Exec(
				`
DELETE FROM current_series WHERE id IS NOT NULL
`,
			); err != nil {
				log.Error().Err(err).Msg("error deleting series")
				return errors.New("error deleting series")
			}

			return nil
		},
	)
}

/*func (t *Tournament) CreateMatch(gameOrder, leftId, rightId int, lineups [2]cjson.Lineup) error {
	return WithTransaction(
		t.db,
		func(tx *sql.Tx) error {
			if _, err := tx.Exec(
				`
INSERT INTO match_history (bo_id, game_order, left_id, right_id)
SELECT id, ?, ?, ?
FROM current_series
ORDER BY id
LIMIT 1
`, gameOrder, leftId, rightId,
			); err != nil {
				log.Error().Err(err).Msg("error adding new match_history")
				return err
			}

			for i, lineup := range lineups {
				if _, err := tx.Exec(
					`
INSERT INTO current_match (id, exp, jgl, mid, roam, gold)
VALUES (?, ?, ?, ?, ?, ?)
`, i+1, lineup.Exp, lineup.Jgl, lineup.Mid, lineup.Roam, lineup.Gold,
				); err != nil {
					log.Error().Err(err).Msg("error adding new current_match")
					return err
				}
			}

			return nil
		},
	)
}*/

func (t *Tournament) UpdateMatchHistoryDetails(winId int, battleid string, gametime int) (
	[]yada.CurrentSeriesScore, error,
) {
	result := make([]yada.CurrentSeriesScore, 0, 2)

	err := WithTransaction(
		t.db, func(tx *sql.Tx) error {

			rows, err := tx.Query("CALL update_and_get_wins(?, ?, ?)", winId, battleid, gametime)

			if err != nil {
				log.Error().Err(err).Msg("error updating match_history details")
				return err
			}

			defer rows.Close()
			for rows.Next() {
				var row yada.CurrentSeriesScore

				if err = rows.Scan(&row.TeamId, &row.Score); err != nil {
					return err
				}
				result = append(result, row)
			}

			return nil
		},
	)

	return result, err
}

func (t *Tournament) UpdateBanNumber(bans []int) error {
	return WithTransaction(
		t.db, func(tx *sql.Tx) error {
			query, err := dml.ReadFile("dml/update-ban.sql")
			if err != nil {
				log.Error().Err(err).Msg("error reading dml/update-ban.sql")
				return err
			}
			stmt, err := tx.Prepare(string(query))

			for _, ban := range bans {
				if _, err := stmt.Exec(ban); err != nil {
					log.Error().Err(err).Int("id", ban).Msg("error updating ban")
					return err
				}
			}

			return nil
		},
	)
}

func (t *Tournament) UpdatePickNumber(picks []int) error {
	return WithTransaction(
		t.db, func(tx *sql.Tx) error {
			query, err := dml.ReadFile("dml/update-pick.sql")
			if err != nil {
				log.Error().Err(err).Msg("error reading dml/update-pick.sql")
				return err
			}
			stmt, err := tx.Prepare(string(query))

			for _, pick := range picks {
				if _, err := stmt.Exec(pick); err != nil {
					log.Error().Err(err).Int("id", pick).Msg("error updating pick")
					return err
				}
			}

			return nil
		},
	)
}

func (t *Tournament) UpdateWinNumber(wins []int) error {
	return WithTransaction(
		t.db, func(tx *sql.Tx) error {
			query, err := dml.ReadFile("dml/update-win.sql")
			if err != nil {
				log.Error().Err(err).Msg("error reading dml/update-win.sql")
				return err
			}
			stmt, err := tx.Prepare(string(query))

			for _, win := range wins {
				if _, err := stmt.Exec(win); err != nil {
					log.Error().Err(err).Int("id", win).Msg("error updating win")
					return err
				}
			}

			return nil
		},
	)
}

func (t *Tournament) QueueBattleId(battleid string) error {
	return WithTransaction(
		t.db, func(tx *sql.Tx) error {
			if _, err := tx.Exec(
				`
INSERT INTO datalake.queues(battleid) VALUES (?)
`, battleid,
			); err != nil {
				log.Error().Err(err).Str("battleid", battleid).Msg("error queue new match for analytics")
				return err
			}

			return nil
		},
	)
}

/*func (db *Db) CreateSeries(seriesName string, teamAlias [2]string, matches int) error {
	return db.WithTransaction(
		func(tx *sql.Tx) error {
			if _, err := tx.Exec(
				`
INSERT INTO current_series(id, name, total, team_1_name, team_2_name)
VALUES (1, ?, ?, ?, ?)
ON CONFLICT (id) DO UPDATE
  SET name        = excluded.name,
      total       = excluded.total,
      team_1_name = excluded.team_1_name,
      team_2_name = excluded.team_2_name
`,
				seriesName, matches, teamAlias[0], teamAlias[1],
			); err != nil {
				log.Error().Err(err).Msg("Failed to insert series")
				var sqlErr *sqlite.Error
				if errors.As(err, &sqlErr) {
					if sqlErr.Code() == 787 {
						return errors.New("team name not found in team_info table")
					}
				}
				return err
			}

			if _, err := tx.Exec(
				`
INSERT INTO current_match(id, alias) VALUES (1, ?), (2, ?)
`, teamAlias[0], teamAlias[1],
			); err != nil {
				log.Error().Err(err).Msg("Failed to create series")
			}

			log.Debug().
				Str("seriesName", seriesName).
				Strs("teamAlias", teamAlias[:]).
				Int("matches", matches).
				Msg("Create series")

			return nil
		},
	)
}

func (db *Db) DeleteSeries() error {
	if _, err := db.db.Exec("DELETE FROM current_series WHERE id = 1"); err != nil {
		return err
	}
	return nil
}

func (db *Db) CreateMatch(
	matchName string, teamOrder [2]string, currentMatch int, names [2]cjson.Lineup,
) error {
	return db.WithTransaction(
		func(tx *sql.Tx) error {

			if _, err := tx.Exec(
				`
INSERT INTO match_history(match_id, match_order, series_id)
SELECT ?, ?, name FROM current_series LIMIT 1
		`, matchName, currentMatch,
			); err != nil {
				log.Error().Err(err).Msg("Failed to insert match")
				return err
			}

			stmt, err := tx.Prepare(
				`
INSERT INTO current_match (id, alias, exp, jgl, mid, roam, gold)
VALUES (?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(id)
  DO UPDATE
  SET alias = excluded.alias,
      exp   = excluded.exp,
      jgl   = excluded.jgl,
      mid   = excluded.mid,
      roam  = excluded.roam,
      gold  = excluded.gold
`,
			)

			if err != nil {
				return err
			}

			for i, name := range names {
				if _, err := stmt.Exec(i+1, teamOrder[i], name.Exp, name.Jgl, name.Mid, name.Roam, name.Gold); err != nil {
					log.Error().Err(err).Msg("Failed to insert name")
					return err
				}
			}

			namesList := []string{
				names[0].Exp,
				names[0].Jgl,
				names[0].Mid,
				names[0].Roam,
				names[0].Gold,
				names[1].Exp,
				names[1].Jgl,
				names[1].Mid,
				names[1].Roam,
				names[1].Gold,
			}

			stmt1, err := tx.Prepare(
				`
INSERT INTO positions(id, name)
VALUES (?, ?)
ON CONFLICT(id) DO UPDATE
  SET name = excluded.name
`,
			)
			if err != nil {
				return err
			}
			for i, name := range namesList {
				if _, err := stmt1.Exec(i, name); err != nil {
					return err
				}
			}

			log.Debug().
				Strs("teamOrder", teamOrder[:]).
				Int("currentMatch", currentMatch).
				Interface("names", names).
				Msg("Create match")

			return nil
		},
	)
}

func (db *Db) UpdateBattleId(id string) error {
	return db.WithTransaction(
		func(tx *sql.Tx) error {
			if _, err := tx.Exec(
				`
UPDATE match_history SET battle_id = ?
WHERE id = (
    SELECT MAX(mh.id) FROM match_history as mh
    WHERE mh.series_id = (
        SELECT id FROM current_series LIMIT 1
    )
)
		`, id,
			); err != nil {
				log.Error().Err(err).Msg("Failed to update battle id")
				return err
			}

			log.Debug().
				Str("id", id).
				Msg("Update battle id")

			return nil
		},
	)
}

func (db *Db) UpdateBanCount(ids []int) error {
	return db.WithTransaction(
		func(tx *sql.Tx) error {
			stmt, err := tx.Prepare(
				`
INSERT INTO banpickstats(id, bans) VALUES (?, 1)
		`,
			)

			if err != nil {
				return err
			}

			for _, id := range ids {
				if _, err := stmt.Exec(id); err != nil {
					log.Error().Err(err).Interface("id", ids[:]).Msg("Failed to update ban count")
					return err
				}
			}

			return nil
		},
	)
}

func (db *Db) UpdatePickCount(ids []int, isWin bool) error {
	return db.WithTransaction(
		func(tx *sql.Tx) error {
			stmt, err := tx.Prepare(
				`
INSERT INTO banpickstats(id, picks) VALUES (?, 1)
		`,
			)

			stmt2, err := tx.Prepare(
				`
INSERT INTO banpickstats(id, wins) VALUES (?, 1)
		`,
			)

			if err != nil {
				return err
			}

			for _, id := range ids {
				if _, err := stmt.Exec(id); err != nil {
					log.Error().Err(err).Interface("id", ids[:]).Msg("Failed to update pick count")
					return err
				}
				if isWin {
					if _, err := stmt2.Exec(id); err != nil {
						log.Error().Err(err).Interface("id", ids[:]).Msg("Failed to update win count")
						return err
					}
				}
			}

			return nil
		},
	)
}

func (db *Db) UpdateMatchHistoryDuration(duration int) error {
	return db.WithTransaction(
		func(tx *sql.Tx) error {
			if _, err := tx.Exec(
				`
UPDATE match_history SET duration = ?
WHERE series_id = (SELECT id FROM current_series LIMIT 1)
`, duration,
			); err != nil {
				log.Error().Err(err).Msg("Failed to update team info")
				return err
			}
			return nil
		},
	)
}

func (db *Db) UpdateWinLoseCurrentSeries(winAlias string) error {
	return db.WithTransaction(
		func(tx *sql.Tx) error {
			if _, err := tx.Exec(
				`
UPDATE current_series
SET
		team_1_wins = CASE
			WHEN ? = team_1_name THEN team_1_wins + 1
			ELSE team_1_wins
		END,
		team_2_wins = CASE
			WHEN ? = team_2_name THEN team_2_wins + 1
			ELSE team_2_wins
		END
		`, winAlias,
			); err != nil {
				log.Error().Err(err).Msg("Failed to update win/lose current series")
				return err
			}
			return nil
		},
	)
}

func (db *Db) CreateLineup(id string, team string, lineup string) error {
	return db.WithTransaction(
		func(tx *sql.Tx) error {
			if _, err := tx.Exec(
				`
INSERT INTO lineups(id, team, lineup) VALUES (?, ?, ?)
`, id, team, lineup,
			); err != nil {
				log.Error().Err(err).Msg("Failed to insert lineup")
				return err
			}
			return nil
		},
	)
}

func (db *Db) UpdatePageState(page int) error {
	return db.WithTransaction(
		func(tx *sql.Tx) error {
			if _, err := tx.Exec(
				`
INSERT INTO states(id, page) VALUES (1, ?)
ON CONFLICT (id) DO UPDATE SET page = excluded.page
`, page,
			); err != nil {
				log.Error().Err(err).Msg("Failed to update page state")
				return err
			}
			return nil
		},
	)
}

func (db *Db) UpdateBottomPanelState(id int) error {
	return db.WithTransaction(
		func(tx *sql.Tx) error {
			if _, err := tx.Exec(
				`
INSERT INTO  states(id, bottom_panel) VALUES (1, ?)
ON CONFLICT (id) DO UPDATE SET bottom_panel = excluded.bottom_panel
`, id,
			); err != nil {
				log.Error().Err(err).Msg("Failed to update bottom_panel state")
				return err
			}
			return nil
		},
	)
}

func (db *Db) UpdateSidePanelState(id int) error {
	return db.WithTransaction(
		func(tx *sql.Tx) error {
			if _, err := tx.Exec(
				`
INSERT INTO  states(id, side_panel) VALUES (1, ?)
ON CONFLICT (id) DO UPDATE SET side_panel = excluded.side_panel
`, id,
			); err != nil {
				log.Error().Err(err).Msg("Failed to update side_panel state")
				return err
			}
			return nil
		},
	)
}

func (db *Db) UpdateMatchupPanelState(id int) error {
	return db.WithTransaction(
		func(tx *sql.Tx) error {
			if _, err := tx.Exec(
				`
INSERT INTO  states(id, matchup) VALUES (1, ?)
ON CONFLICT (id) DO UPDATE SET matchup = excluded.matchup
`, id,
			); err != nil {
				log.Error().Err(err).Msg("Failed to update matchup panel state")
				return err
			}

			return nil
		},
	)
}

func (db *Db) UpdateLastPick(state bool, swap bool) error {
	return db.WithTransaction(
		func(tx *sql.Tx) error {
			if _, err := tx.Exec(
				`
INSERT INTO  states(id, last_pick, last_pick_swap) VALUES (1, ?, ?)
ON CONFLICT (id) DO UPDATE SET last_pick = excluded.last_pick, last_pick_swap = excluded.last_pick_swap
`, core.BoolToInt(state), core.BoolToInt(swap),
			); err != nil {
				log.Error().Err(err).Msg("Failed to update last pick")
				return err
			}
			return nil
		},
	)
}

func (db *Db) UpdatePosition(names []string) error {
	return db.WithTransaction(
		func(tx *sql.Tx) error {
			if len(names) == 0 {
				return errors.New("no position names provided")
			}

			stmt, err := tx.Prepare(
				`
INSERT INTO positions(id, name)
VALUES (?, ?)
ON CONFLICT(id) DO UPDATE
  SET name = excluded.name
`,
			)

			if err != nil {
				return err
			}

			for i, name := range names {
				if _, err := stmt.Exec(i, name); err != nil {
					log.Error().Err(err).Str("name", name).Msg("Failed to update position")
					return err
				}
			}

			return nil
		},
	)
}

func (db *Db) UpdateShowBanPick(show bool) error {
	return db.WithTransaction(
		func(tx *sql.Tx) error {
			if _, err := tx.Exec(
				`
INSERT INTO  states(id, show_banpick) VALUES (1, ?)
ON CONFLICT (id) DO UPDATE SET show_banpick = excluded.show_banpick
`, show,
			); err != nil {
				log.Error().Err(err).Msg("Failed to update show ban pick")
				return err
			}

			return nil
		},
	)
}

func (db *Db) UpdateBestOf(data []int32) error {
	return db.WithTransaction(
		func(tx *sql.Tx) error {

			sData, err := json.Marshal(data)
			if err != nil {
				return err
			}

			if _, err := tx.Exec(
				`
INSERT INTO  states(id, best_ofs) VALUES (1, ?)
ON CONFLICT (id) DO UPDATE SET best_ofs = excluded.best_ofs
`, sData,
			); err != nil {
				return err
			}

			return nil
		},
	)
}

func (db *Db) DeleteMatch() error {
	return db.WithTransaction(
		func(tx *sql.Tx) error {
			if _, err := tx.Exec(`DELETE FROM current_match WHERE id IS NOT null`); err != nil {
				return err
			}
			return nil
		},
	)
}

func (db *Db) UpdateBanPickRate(bans, picks []int) error {
	return db.WithTransaction(
		func(tx *sql.Tx) error {
			stmt, err := tx.Prepare(
				`
INSERT INTO banpickstats(id, bans) VALUES (?, 1)
ON CONFLICT(id) DO UPDATE SET bans = bans + 1
`,
			)
			if err != nil {
				return errors.Join(errors.New("error prepare insert ban statement"), err)
			}
			stmt1, err := tx.Prepare(
				`
INSERT INTO banpickstats(id, picks) VALUES (?, 1)
ON CONFLICT(id) DO UPDATE SET picks = picks + 1
`,
			)
			if err != nil {
				return errors.Join(errors.New("error prepare insert pick statement"), err)
			}

			for _, ban := range bans {
				if _, err := stmt.Exec(ban); err != nil {
					log.Error().Err(err).Int("ban_id", ban).Msg("Failed to insert ban")
					return errors.Join(errors.New("error executing ban statement"), err)
				}
			}

			for _, pick := range picks {
				if _, err := stmt1.Exec(pick); err != nil {
					log.Error().Err(err).Int("pick_id", pick).Msg("Failed to insert pick")
					return errors.Join(errors.New("error executing pick statement"), err)
				}
			}

			return nil
		},
	)
}

func (db *Db) UpdateWinRate(wins []int) error {
	return db.WithTransaction(
		func(tx *sql.Tx) error {
			stmt, err := tx.Prepare(
				`
INSERT INTO banpickstats(id, wins) VALUES (?, 1)
ON CONFLICT(id) DO UPDATE SET wins = wins + 1
`,
			)
			if err != nil {
				return errors.Join(errors.New("error prepare insert win statement"), err)
			}

			for _, win := range wins {
				if _, err := stmt.Exec(win); err != nil {
					log.Error().Err(err).Int("win_id", win).Msg("Failed to insert win")
					return errors.Join(errors.New("error executing wins statement"), err)
				}
			}

			return nil
		},
	)
}

func (db *Db) UpdateWinTeam(index int) (int, int, error) {
	var team1Wins, team2Wins int

	err := db.WithTransaction(
		func(tx *sql.Tx) error {
			return tx.QueryRow(
				`
UPDATE current_series
SET team_1_wins = team_1_wins +
                  (team_1_name = (SELECT alias FROM current_match WHERE id = ?)),
    team_2_wins = team_2_wins +
                  (team_2_name = (SELECT alias FROM current_match WHERE id = ?))
RETURNING team_1_wins, team_2_wins
		`, index, index,
			).Scan(&team1Wins, &team2Wins)
		},
	)

	return team1Wins, team2Wins, err
}

func (db *Db) UpdateLastPickId(data string) error {
	return db.WithTransaction(
		func(tx *sql.Tx) error {
			if _, err := tx.Exec(
				`
INSERT INTO states(id, last_pick_id) VALUES (1, ?)
ON CONFLICT (id) DO UPDATE SET last_pick_id = excluded.last_pick_id
`, data,
			); err != nil {
				log.Error().Err(err).Msg("Failed to update last pick id")
				return err
			}
			return nil
		},
	)
}

func (db *Db) UpdateCombatDmg(state bool) error {
	return db.WithTransaction(
		func(tx *sql.Tx) error {
			if _, err := tx.Exec(
				`
INSERT INTO states(id, combat_dmg) VALUES (1, ?)
ON CONFLICT (id) DO UPDATE SET combat_dmg = excluded.combat_dmg
`, state,
			); err != nil {
				log.Error().Err(err).Msg("Failed to update combat dmg")
				return err
			}
			return nil
		},
	)
}
*/
