package ezjson

type StreamResponse struct {
	Code    int        `json:"code"`
	Message string     `json:"message"`
	Data    StreamData `json:"data"`
}

type StreamData struct {
	State            string       `json:"state"`
	Paused           bool         `json:"paused"`
	BanpickPaused    bool         `json:"banpick_paused"`
	StateTime        int          `json:"state_left_time"`
	Gametime         int          `json:"game_time"`
	Camplist         []Camp       `json:"camp_list"`
	TortoiseLeftTime int          `json:"tortoise_left_time"`
	LordLeftTime     int          `json:"lord_left_time"`
	Events           []IncreEvent `json:"incre_event_list"`
	MapType          int32        `json:"play_mode_id"`
	GamePatch        string       `json:"game_patch"`
}

type Camp struct {
	CampId   int      `json:"campid"`
	Players  []Player `json:"player_list"`
	BanList  []int64  `json:"ban_hero_list"`
	Score    int      `json:"score"`
	Lord     int      `json:"kill_lord"`
	Tower    int      `json:"kill_tower"`
	Money    int      `json:"total_money"`
	Tortoise int      `json:"kill_tortoise"`
}

type GoldMap struct {
	Minion     int `json:"1"`
	Creeps     int `json:"2"`
	Objectives int `json:"3"`
	Turrets    int `json:"4"`
	Equipment  int `json:"5"`
	Kills      int `json:"6"`
	Emblem     int `json:"7"`
}

type RuneMap struct {
	First  int `json:"1"`
	Second int `json:"2"`
	Third  int `json:"3"`
}

type Player struct {
	Name      string  `json:"name"`
	Banning   bool    `json:"banning"`
	Picking   bool    `json:"picking"`
	BanChamp  int     `json:"ban_heroid"`
	PickChamp int64   `json:"heroid"`
	Level     int     `json:"level"`
	Gold      int     `json:"gold"`
	Kill      int     `json:"kill_num"`
	Dead      int     `json:"dead_num"`
	Assist    int     `json:"assist_num"`
	Items     []int64 `json:"equip_list"`
	GoldMap   GoldMap `json:"gold_map"`
	DmgDealt  int     `json:"total_damage"`
	DmgTaken  int     `json:"total_hurt"`
	RuneId    int     `json:"rune_id"`
	RuneMap   RuneMap `json:"rune_map"`
	SkillId   int     `json:"skillid"`
}

type IncreEvent struct {
	EventType string `json:"event_type"`
	CampID    int    `json:"campid"`
	GameTime  int    `json:"game_time"`

	// Hero-related
	HeroID int `json:"heroid,omitempty"`

	// Kill hero fields
	KillerID   int64  `json:"killer_id,omitempty"`
	KillerCamp int    `json:"killer_camp,omitempty"`
	KillerName string `json:"killer_name,omitempty"`

	KilledID   int64  `json:"killed_id,omitempty"`
	KilledCamp int    `json:"killed_camp,omitempty"`
	KilledName string `json:"killed_name,omitempty"`

	Assister []int64 `json:"assister,omitempty"`

	// Boss / objective fields
	BossName   string   `json:"boss_name,omitempty"`
	TowerName  string   `json:"tower_name,omitempty"`
	ExtraParam []string `json:"extra_param,omitempty"`
}

type PostResponse struct {
	Code    int      `json:"code"`
	Message string   `json:"message"`
	Data    PostData `json:"data"`
}

type PostData struct {
	GameTime int          `json:"game_time"`
	Players  []PostPlayer `json:"hero_list"`
	Camps    []PostCamp   `json:"camp_list"`
	Win      int          `json:"win_camp"`
	Events   []PostEvent  `json:"event_list"`
}

type PostPlayer struct {
	Name         string `json:"name"`
	ChampPick    int    `json:"heroid"`
	CampId       int    `json:"campid"`
	DamageEffect int    `json:"damage_effect"`
	Money        int    `json:"total_money"`
	Heal         int    `json:"total_heal_other"`
	DmgDealt     int    `json:"total_damage"`
	DmgTaken     int    `json:"total_hurt"`
	Kill         int    `json:"kill_num"`
	Dead         int    `json:"dead_num"`
	Assist       int    `json:"assist_num"`
	Items        []int  `json:"equip_list"`
	SkillId      int    `json:"skillid"`
	Mvp          bool   `json:"mvp"`
	CrowdControl int    `json:"control_time_ms"`
	Level        int    `json:"level"`
	MoneyPerMin  int    `json:"min_money"`
	DmgPerMin    int    `json:"min_damage"`
	Rune         int    `json:"runeid"`
}

type PostCamp struct {
	Campid        int   `json:"campid"`
	Lord          int   `json:"kill_lord"`
	Tortoise      int   `json:"kill_tortoise"`
	Tower         int   `json:"kill_tower"`
	Crab          int   `json:"crab_kill_num"`
	BlueBuff      int   `json:"blue_buff_num"`
	RedBuff       int   `json:"red_buff_num"`
	Money         int   `json:"total_money"`
	TotalDmgDealt int   `json:"total_damage"`
	BanList       []int `json:"ban_hero_list"`
	PickList      []int `json:"pick_hero_list"`
}

type PostEvent struct {
	EventType string   `json:"event_type"`
	Killer    string   `json:"killer_name,omitempty"`
	Assister  []int    `json:"assister,omitempty"`
	Extra     []string `json:"extra_param,omitempty"`
}

type BattleId struct {
	Battleid   string `json:"battleid"`
	Reporttime string `json:"reporttime"`
}

type BattleIdList struct {
	Code    int        `json:"code"`
	Message string     `json:"message"`
	Result  []BattleId `json:"result"`
}
