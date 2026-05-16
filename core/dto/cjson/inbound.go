package cjson

type CreateSeriesDTO struct {
	Id    string `json:"id" validate:"required"`
	Total int    `json:"total" validate:"required"`
}

type Lineup struct {
	Exp  int `json:"exp"`
	Jgl  int `json:"jgl"`
	Mid  int `json:"mid"`
	Roam int `json:"roam"`
	Gold int `json:"gold"`
}

type CreateMatchDTO struct {
	GameOrder int       `json:"gameOrder" validate:"required,gt=0,lt=8"`
	LeftId    int       `json:"leftId" validate:"required"`
	RightId   int       `json:"rightId" validate:"required"`
	Lineups   [2]Lineup `json:"lineups" validate:"required"`
}

/*
type CreateLineupDTO struct {
	Id     string `json:"id"`
	Team   string `json:"team"`
	Lineup Lineup `json:"lineup"`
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
*/
