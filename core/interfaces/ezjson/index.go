package ezjson

import (
	"mlbb_backend/core/interfaces"
)

type CreateSeriesDTO struct {
	Name    string `json:"name" validate:"required"`
	TeamOne string `json:"TeamOne" validate:"required"`
	TeamTwo string `json:"TeamTwo" validate:"required"`
	Matches int    `json:"matches" validate:"min=1,max=7"`
}

type CreateMatchDTO struct {
	Match   string                     `json:"match_name" validate:"required"`
	Order   [2]string                  `json:"order" validate:"dive,required"`
	Current int                        `json:"current" validate:"required,gt=0,lt=8"`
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
