package ezjson

import (
	"mlbb_backend/core/interfaces"
)

type CreateSeriesDTO struct {
	Name    string `json:"name"`
	TeamOne string `json:"TeamOne"`
	TeamTwo string `json:"TeamTwo"`
	Matches int    `json:"matches"`
}

type CreateMatchDTO struct {
	Match   string                     `json:"match_name"`
	Order   [2]string                  `json:"order"`
	Current int                        `json:"current"`
	Names   [2]interfaces.NamesByRoles `json:"names"`
}

type CreateLineupDTO struct {
	Id     string                  `json:"id"`
	Team   string                  `json:"team"`
	Lineup interfaces.NamesByRoles `json:"lineup"`
}

//easyjson:json
type LineupListDTO []CreateLineupDTO

type BanPickStatDTO struct {
	Id    int    `json:"id"`
	Picks int    `json:"picks"`
	Bans  int    `json:"bans"`
	Wins  int    `json:"wins"`
	Total int    `json:"total"`
	Name  string `json:"name"`
}

type ChangeLastPickDTO struct {
	State bool `json:"state"`
	Swap  bool `json:"swap"`
}
