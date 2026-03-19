package ezjson

type BanpickSyncDTO struct {
	Time      int        `json:"time"`
	Phase     string     `json:"phase"`
	BanTurn   int        `json:"ban_turn"`
	Bans      [2][]int64 `json:"bans"`
	PickTurn  int        `json:"pick_turn"`
	TempPicks [2][]int64 `json:"picks"`
}

type TeamData struct {
	Score    int `json:"score"`
	Tower    int `json:"tower"`
	Lord     int `json:"lord"`
	Tortoise int `json:"tortoise"`
	Money    int `json:"money"`
}

type IngameSyncDTO struct {
	Time        int                       `json:"time"`
	Phase       string                    `json:"phase"`
	Runes       map[string]map[string]int `json:"runes"`
	PicksByName map[string]int64          `json:"picks_by_name"`
	TeamData    [2]TeamData               `json:"team_data"`
}
