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

//
//type History struct {
//	Phase              string                    `json:"phase"`
//	PicksByName        map[string]int64          `json:"picksByName"`
//	Runes              map[string]map[string]int `json:"runes"`
//	IsRuneSet          map[string]struct{}       `json:"isRuneSet"`
//	TeamData           [2]*CampData              `json:"teamData"`
//	Players            map[string]*playerData    `json:"players"`
//	IsClockStart       bool                      `json:"isClockStart"`
//	BanData            *banData                  `json:"banData"`
//	PickData           *pickData                 `json:"pickData"`
//	TortoiseTimer      int                       `json:"tortoiseTimer"`
//	LordTimer          int                       `json:"lordTimer"`
//	EventLength        int                       `json:"eventLength"`
//	PostGame           *postGame                 `json:"postGame"`
//	SwapStartTimeStamp time.Time                 `json:"swapStartTimeStamp"`
//	NamesOrderedByRow  [2][]string               `json:"namesOrderedByRow"`
//	Clock              int                       `json:"clock"`
//}
//
//type CampData struct {
//	Score    int
//	Tower    int
//	Lord     int
//	Tortoise int
//	Money    int
//	BlueBuff int
//	RedBuff  int
//	IsWin    bool
//}
//
//type GoldMapWPassive struct {
//	minion     int
//	creeps     int
//	objectives int
//	kills      int
//	passive    int
//	other      int
//	total      int
//}
//
//// ConvertGoldmap converts GoldMap to GoldMapWPassive
//func ConvertGoldmap(data GoldMap, totalGold int) GoldMapWPassive {
//	passiveGold := totalGold - (data.Minion + data.Creeps + data.Objectives + data.Turrets + data.Equipment + data.Kills + data.Emblem)
//
//	return GoldMapWPassive{
//		total:      totalGold,
//		minion:     data.Minion,
//		creeps:     data.Creeps,
//		kills:      data.Kills,
//		objectives: data.Objectives + data.Turrets,
//		other:      data.Emblem + data.Equipment,
//		passive:    passiveGold,
//	}
//}
//
//type PlayerData struct {
//	goldMap  GoldMapWPassive
//	dmgDealt int
//	dmgTaken int
//	items    []int64
//	kill     int
//	death    int
//	assist   int
//	level    int
//}
