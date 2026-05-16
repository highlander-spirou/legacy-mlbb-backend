package db

import (
	"github.com/rs/zerolog/log"

	"mlbb_backend/core/dto/cjson"
)

func (t *Tournament) GetSeriesName() (string, int, error) {
	var id string
	var total int
	row := t.db.QueryRow(`SELECT id, total FROM current_series LIMIT 1`)
	if err := row.Scan(&id, &total); err != nil {
		log.Error().Err(err).Msg("Failed to get series name")
		return id, total, err
	}

	return id, total, nil
}

func (t *Tournament) GetAllTeamFullDetails() (cjson.AllTeamInfoDTO, error) {
	result := make(cjson.AllTeamInfoDTO, 0)
	rows, err := t.db.Query(
		`
SELECT team_id, alias, full_name, coach, country FROM catalog.team_info
JOIN catalog.season s on team_info.season_id = s.id
WHERE s.active IS TRUE
`,
	)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	for rows.Next() {
		var row cjson.FullTeamInfoDTO
		if err := rows.Scan(&row.Id, &row.Alias, &row.FullName, &row.Coach, &row.Country); err != nil {
			log.Error().Err(err).Msg("Failed to scan row")
			return result, err
		}
		result = append(result, row)
	}

	return result, nil
}

func (t *Tournament) GetPlayersByTeam(teamId int) (cjson.PlayerIgnList, error) {
	result := make(cjson.PlayerIgnList, 0)

	rows, err := t.db.Query(
		`
SELECT pi.player_id, pi.ign
FROM catalog.player_ign pi
       JOIN catalog.team_ids ti on pi.team_id = ti.id
       JOIN catalog.season s on pi.season_id = s.id
WHERE ti.id = ?
  AND s.active = 1
`, teamId,
	)

	if err != nil {
		log.Error().Err(err).Msg("Failed to get players")
		return result, err
	}

	defer rows.Close()
	for rows.Next() {
		var row cjson.PlayerIgn
		if err := rows.Scan(&row.Id, &row.Ign); err != nil {
			log.Error().Err(err).Msg("Failed to scan row")
			return result, err
		}
		result = append(result, row)
	}

	return result, nil
}

func (t *Tournament) GetCurrentMatchParticipants() ([2]cjson.Lineup, error) {
	result := [2]cjson.Lineup{}

	rows, err := t.db.Query(`SELECT id, exp, jgl, mid, gold, roam FROM current_match`)

	if err != nil {
		return result, err
	}

	defer rows.Close()
	for rows.Next() {
		var id int
		var row cjson.Lineup
		if err := rows.Scan(&id, &row.Exp, &row.Jgl, &row.Mid, &row.Gold, &row.Roam); err != nil {
			log.Error().Err(err).Msg("Failed to scan lineup row")
			return result, err
		}

		result[id-1] = row
	}

	return result, nil
}

// TODO: implement this
func (t *Tournament) GetCurrentMatchDetails() (cjson.CurrentMatchDetailsDTO, error) {
	panic("implement me")
}

//func (t *Tournament) GetAllCurrentDetails() (cjson.AllTeamInfoDTO, error) {
//
//}

/*func (db *Db) GetAllLineups() (cjson.LineupListDTO, error) {
	var data cjson.LineupListDTO
	rows, err := db.db.Query(`SELECT id, team, lineup FROM lineups ORDER BY id`)

	if err != nil {
		return data, err
	}

	defer rows.Close()

	for rows.Next() {
		var row cjson.CreateLineupDTO
		var sLineup string
		if err := rows.Scan(&row.Id, &row.Team, &sLineup); err != nil {
			log.Error().Err(err).Msg("Failed to scan row")
			return data, err
		}
		if err := easyjson.Unmarshal([]byte(sLineup), &row.Lineup); err != nil {
			log.Error().Err(err).Msg("Failed to unmarshal lineup")
			return data, err
		}
		data = append(data, row)
	}

	return data, nil
}

func (db *Db) GetAllTeamInfos() ([]string, error) {

	data := make([]string, 0)

	rows, err := db.db.Query(`SELECT alias FROM team_info`)
	if err != nil {
		return data, err
	}
	defer rows.Close()
	for rows.Next() {
		var row string
		if err := rows.Scan(&row); err != nil {
			log.Error().Err(err).Msg("Failed to scan row")
			return data, err
		}
		data = append(data, row)
	}

	return data, nil
}

func (db *Db) GetCurrentMatch() (*protobuf.SyncMessage_Lineups, error) {
	data := &protobuf.SyncMessage_Lineups{Lineup: make([]*protobuf.SyncMessage_Lineup, 0)}

	rows, err := db.db.Query(`SELECT mid, exp, jgl, gold, roam, alias FROM current_match ORDER BY id`)
	if err != nil {
		log.Error().Err(err).Msg("Failed to get current match")
		return data, err
	}

	defer rows.Close()
	for rows.Next() {
		var line protobuf.SyncMessage_Lineup
		if err := rows.Scan(&line.Mid, &line.Exp, &line.Jgl, &line.Gold, &line.Roam, &line.Team); err != nil {
			log.Error().Err(err).Msg("Failed to scan row")
			return data, err
		}

		data.Lineup = append(data.Lineup, &line)
	}
	return data, nil
}

func (db *Db) GetPage() (int, error) {
	var data int
	row := db.db.QueryRow(`SELECT page FROM states LIMIT 1`)
	err := row.Scan(&data)
	if err != nil {
		return 0, err
	}
	return data, nil
}

func (db *Db) GetLastpickId() (string, error) {
	var data string
	row := db.db.QueryRow(`SELECT last_pick_id FROM states LIMIT 1`)
	err := row.Scan(&data)
	if err != nil {
		return data, err
	}
	return data, nil
}

func (db *Db) GetBottomPanel() (int, error) {
	var data int
	row := db.db.QueryRow(`SELECT bottom_panel FROM states LIMIT 1`)
	err := row.Scan(&data)
	if err != nil {
		return 0, err
	}
	return data, nil
}

func (db *Db) GetSidePanel() (int, error) {
	var data int
	row := db.db.QueryRow(`SELECT side_panel FROM states LIMIT 1`)
	err := row.Scan(&data)
	if err != nil {
		return 0, err
	}
	return data, nil
}

func (db *Db) GetCombatDmg() (bool, error) {
	var data bool
	row := db.db.QueryRow(`SELECT combat_dmg FROM states LIMIT 1`)
	err := row.Scan(&data)
	if err != nil {
		return false, err
	}
	return data, nil
}

func (db *Db) GetMatchupPanel() (int, error) {
	var data int
	row := db.db.QueryRow(`SELECT matchup FROM states LIMIT 1`)
	err := row.Scan(&data)
	if err != nil {
		return 0, err
	}
	return data, nil
}

func (db *Db) QueryBanPickStat(id int) (cjson.BanPickStatDTO, error) {
	var data cjson.BanPickStatDTO
	if err := db.db.QueryRow(
		`
SELECT t1.id,
       t1.name,
       t3.total_games,
       coalesce(t2.bans, 0)  as bans,
       coalesce(t2.picks, 0) as picks,
       coalesce(t2.wins, 0)  as wins
FROM champion_archive as t1
         LEFT JOIN banpickstats as t2
                   ON t1.id = t2.id
         CROSS JOIN (SELECT COUNT(*) AS total_games FROM match_history) as t3
WHERE t1.id = ?
`, id,
	).Scan(&data.Id, &data.Name, &data.Total, &data.Bans, &data.Picks, &data.Wins); err != nil {
		return data, err
	}

	return data, nil
}

func (db *Db) QuerySeriesDetails() (*protobuf.SyncMessage_SeriesDetails, error) {
	var data = new(protobuf.SyncMessage_SeriesDetails)
	var teamOneCoach sql.NullString
	var teamTwoCoach sql.NullString
	if err := db.db.QueryRow(
		`
WITH team_map AS (SELECT team_1_name AS alias,
                         team_1_wins AS wins
                  FROM current_series
                  UNION ALL
                  SELECT team_2_name AS alias,
                         team_2_wins AS wins
                  FROM current_series)

SELECT cs.total,
       cs.match_num,
       t1.wins,
       t2.wins,

       ti1.coach,
       ti2.coach,

       ti1.full_name,
       ti2.full_name

FROM current_series cs
       LEFT JOIN current_match cm1 ON cm1.id = 1
       LEFT JOIN team_map t1 ON t1.alias = cm1.alias
       LEFT JOIN team_info ti1 ON ti1.alias = cm1.alias

       LEFT JOIN current_match cm2 ON cm2.id = 2
       LEFT JOIN team_map t2 ON t2.alias = cm2.alias
       LEFT JOIN team_info ti2 ON ti2.alias = cm2.alias
`,
	).Scan(
		&data.Total, &data.MatchNum, &data.TeamOneWins, &data.TeamTwoWins, &teamOneCoach, &teamTwoCoach,
		&data.TeamOneFull, &data.TeamTwoFull,
	); err != nil {
		return nil, err
	}

	if teamOneCoach.Valid {
		data.TeamOneCoach = teamOneCoach.String
	}

	if teamTwoCoach.Valid {
		data.TeamTwoCoach = teamTwoCoach.String
	}

	return data, nil
}

func (db *Db) GetLastPick() (bool, bool, error) {
	var state int
	var swap int
	row := db.db.QueryRow(`SELECT last_pick, last_pick_swap FROM states LIMIT 1`)
	err := row.Scan(&state, &swap)
	if err != nil {
		return false, false, err
	}
	return state != 0, swap != 0, nil
}

func (db *Db) GetPosition() ([]string, error) {
	rows, err := db.db.Query(
		`
		SELECT name
		FROM positions
		ORDER BY id
	`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		names = append(names, name)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return names, nil
}

func (db *Db) GetOrderedLineups() ([2][]string, error) {
	var data [2][]string

	rows, err := db.db.Query(
		`
SELECT gold, roam, mid, jgl, exp from current_match ORDER BY id
`,
	)

	if err != nil {
		return data, err
	}

	defer rows.Close()

	index := 0

	for rows.Next() {
		var gold, roam, mid, jgl, exp string
		if err := rows.Scan(&gold, &roam, &mid, &jgl, &exp); err != nil {
			return data, err
		}
		data[index] = []string{gold, roam, mid, jgl, exp}
		index++
	}

	if err := rows.Err(); err != nil {
		return data, err
	}

	return data, nil
}

func (db *Db) GetShowBanpick() (bool, error) {
	var data int

	row := db.db.QueryRow(`SELECT show_banpick FROM states LIMIT 1`)
	err := row.Scan(&data)
	if err != nil {
		return false, err
	}
	return data == 1, nil
}

func (db *Db) GetBestOfSelection() ([]int32, error) {
	var data string
	var result []int32
	row := db.db.QueryRow(`SELECT best_ofs FROM states LIMIT 1`)

	if err := row.Scan(&data); err != nil {
		return nil, err
	}

	if err := json.Unmarshal([]byte(data), &result); err != nil {
		return nil, err
	}

	return result, nil
}
*/
