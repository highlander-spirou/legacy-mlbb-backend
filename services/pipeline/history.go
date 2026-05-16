package pipeline

import (
	"slices"
	"time"

	"mlbb_backend/core"
	"mlbb_backend/core/dto/cjson"
	"mlbb_backend/core/dto/protobuf"
	"mlbb_backend/static"
)

const (
	waitTime = time.Millisecond * 3000
)

type BestOfEnum = protobuf.GameUpdateMessage_Bestof_Enum

type History struct {
	Phase              string                    `json:"phase"`
	PicksByName        map[string]int64          `json:"picks_by_name"`
	Runes              map[string]map[string]int `json:"runes"`
	TeamData           [2]*camp                  `json:"team_data"`
	Players            map[string]*playerData    `json:"players"`
	BanData            *banData                  `json:"ban_data"`
	PickData           *pickData                 `json:"pick_data"`
	PostGame           *postGame                 `json:"post_game"`
	Clock              int                       `json:"clock"`
	IsPause            bool                      `json:"is_pause"`
	MapType            MapType                   `json:"map_type"`
	bestOf             map[BestOfEnum]bestOfValue
	isRuneSet          map[string]struct{}
	tortoiseTimer      int
	lordTimer          int
	eventLength        int
	swapStartTimeStamp time.Time
	namesOrderedByRow  [2][]string
}

type MapType struct {
	MapType int32  `json:"map_type"`
	Patch   string `json:"patch"`
	isSet   bool
}

type banData struct {
	inTransient bool
	Bans        [2][]int64 `json:"bans"`
	CurrentSide int        `json:"currentSide"`
}

type pickData struct {
	TempPicks         [2][]int64 `json:"tempPicks"`
	CurrentPickSide   int        `json:"currentPickSide"`
	CurrentPickLength int        `json:"currentPickLength"`
}

type postGame struct {
	Win int    `json:"win"`
	Mvp string `json:"mvp"`
}

type bestOfValue struct {
	name  string
	value int
}

func newHistory() (*History, error) {
	//namesOrderedByRow, err := db.GetDb().GetOrderedLineups()
	//if err != nil {
	//	return nil, err
	//}

	return &History{
		PicksByName: make(map[string]int64),
		Runes:       make(map[string]map[string]int),
		isRuneSet:   map[string]struct{}{},
		TeamData: [2]*camp{
			new(camp),
			new(camp),
		},
		Players:  make(map[string]*playerData),
		IsPause:  true,
		BanData:  new(banData),
		PickData: new(pickData),
		PostGame: new(postGame),
		//namesOrderedByRow: namesOrderedByRow,
		bestOf: newBestof(),
	}, nil
}

func newBestof() map[protobuf.GameUpdateMessage_Bestof_Enum]bestOfValue {
	return map[protobuf.GameUpdateMessage_Bestof_Enum]bestOfValue{
		protobuf.GameUpdateMessage_Bestof_DEALT:      {},
		protobuf.GameUpdateMessage_Bestof_TAKEN:      {},
		protobuf.GameUpdateMessage_Bestof_DEALT_MIN:  {},
		protobuf.GameUpdateMessage_Bestof_MONEY:      {},
		protobuf.GameUpdateMessage_Bestof_CONVERSION: {},
		protobuf.GameUpdateMessage_Bestof_KILL:       {},
		protobuf.GameUpdateMessage_Bestof_CC:         {},
	}
}

func (h *History) changePauseStatus(isPause bool) bool {
	if h.IsPause != isPause {
		h.IsPause = isPause
		return true
	}
	return false
}

func (h *History) changePhase(phase string) bool {
	if h.Phase != phase {
		h.Phase = phase
		return true
	}
	return false
}

func (h *History) changeRunes(name string, runes map[string]int) bool {
	if _, found := h.isRuneSet[name]; !found {
		h.Runes[name] = runes
		h.isRuneSet[name] = struct{}{}
		return true
	}
	return false
}

func (h *History) changePicksByName(name string, pick int64) bool {
	if lastPick, found := h.PicksByName[name]; found && lastPick == pick {
		return false
	} else {
		h.PicksByName[name] = pick
		return true
	}
}

type camp struct {
	Score    int  `json:"score"`
	Tower    int  `json:"tower"`
	Lord     int  `json:"lord"`
	Tortoise int  `json:"tortoise"`
	Money    int  `json:"money"`
	BlueBuff int  `json:"blueBuff"`
	RedBuff  int  `json:"redBuff"`
	IsWin    bool `json:"isWin"`
}

func (c *camp) updateTeamValue(old cjson.Camp) []string {
	var changes = make([]string, 0)

	if old.Money > c.Money {
		c.Money = old.Money
		changes = append(changes, "money")
	}
	if old.Tower > c.Tower {
		c.Tower = old.Tower
		changes = append(changes, "tower")
	}
	if old.Lord > c.Lord {
		c.Lord = old.Lord
		changes = append(changes, "lord")
	}
	if old.Tortoise > c.Tortoise {
		c.Tortoise = old.Tortoise
		changes = append(changes, "tortoise")
	}
	if old.Score > c.Score {
		c.Score = old.Score
		changes = append(changes, "score")
	}
	return changes
}

type goldMap struct {
	Minion     int `json:"minion"`
	Creeps     int `json:"creeps"`
	Objectives int `json:"objectives"`
	Kills      int `json:"kills"`
	Passive    int `json:"passive"`
	Other      int `json:"other"`
	Total      int `json:"total"`
}

// convertGoldmap converts goldMap from game server
func convertGoldmap(data cjson.GoldMap, totalGold int) goldMap {
	passiveGold := totalGold - (data.Minion + data.Creeps + data.Objectives + data.Turrets + data.Equipment + data.Kills + data.Emblem)

	return goldMap{
		Total:      totalGold,
		Minion:     data.Minion,
		Creeps:     data.Creeps,
		Kills:      data.Kills,
		Objectives: data.Objectives + data.Turrets,
		Other:      data.Emblem + data.Equipment,
		Passive:    passiveGold,
	}
}

func (g *goldMap) toProto() *protobuf.GameUpdateMessage_GoldMap {
	return &protobuf.GameUpdateMessage_GoldMap{
		Minion:     int64(g.Minion),
		Creeps:     int64(g.Creeps),
		Objectives: int64(g.Objectives),
		Kills:      int64(g.Kills),
		Passive:    int64(g.Passive),
		Other:      int64(g.Other),
		Total:      int64(g.Total),
	}
}

type playerData struct {
	GoldMap  goldMap `json:"goldMap"`
	DmgDealt int     `json:"dmgDealt"`
	DmgTaken int     `json:"dmgTaken"`
	Items    []int64 `json:"items"`
	Kill     int     `json:"kill"`
	Death    int     `json:"death"`
	Assist   int     `json:"assist"`
	Level    int     `json:"level"`
}

type playerDataChange struct {
	updateType protobuf.GameUpdateMessage_PlayerUpdate_UpdateEnum
	intValue   int
	hasValue   bool
}

var incrementalNumericFields = []protobuf.GameUpdateMessage_PlayerUpdate_UpdateEnum{
	protobuf.GameUpdateMessage_PlayerUpdate_DEALT,
	protobuf.GameUpdateMessage_PlayerUpdate_TAKEN,
	protobuf.GameUpdateMessage_PlayerUpdate_KILL,
	protobuf.GameUpdateMessage_PlayerUpdate_DEATH,
	protobuf.GameUpdateMessage_PlayerUpdate_ASSIST,
	protobuf.GameUpdateMessage_PlayerUpdate_IMPORTANT_ITEM,
	protobuf.GameUpdateMessage_PlayerUpdate_LEVEL,
}

func (p *playerData) updataValues(incoming cjson.Player) []playerDataChange {
	changes := make([]playerDataChange, 0)
	changes = slices.Concat(p.updateIncrementalFields(incoming), changes)
	if p.updateGold(incoming) {
		changes = append(
			changes, playerDataChange{
				updateType: protobuf.GameUpdateMessage_PlayerUpdate_GOLD,
				hasValue:   false,
			},
		)
	}
	if importantItems, itemsChanged := p.updateItems(incoming); itemsChanged {
		changes = append(
			changes, playerDataChange{
				updateType: protobuf.GameUpdateMessage_PlayerUpdate_ITEMS,
				hasValue:   false,
			},
		)

		for _, item := range importantItems {
			changes = append(
				changes, playerDataChange{
					updateType: protobuf.GameUpdateMessage_PlayerUpdate_IMPORTANT_ITEM,
					intValue:   int(item),
					hasValue:   true,
				},
			)
		}
	}

	return changes
}

func (p *playerData) updateIncrementalFields(incoming cjson.Player) []playerDataChange {
	changes := make([]playerDataChange, 0)

	update := func(current *int, incoming int, changeType protobuf.GameUpdateMessage_PlayerUpdate_UpdateEnum) {
		if incoming > *current {
			*current = incoming
			changes = append(
				changes, playerDataChange{
					updateType: changeType,
					intValue:   incoming,
					hasValue:   true,
				},
			)
		}
	}

	update(&p.Kill, incoming.Kill, protobuf.GameUpdateMessage_PlayerUpdate_KILL)
	update(&p.Death, incoming.Dead, protobuf.GameUpdateMessage_PlayerUpdate_DEATH)
	update(&p.Assist, incoming.Assist, protobuf.GameUpdateMessage_PlayerUpdate_ASSIST)
	update(&p.DmgDealt, incoming.DmgDealt, protobuf.GameUpdateMessage_PlayerUpdate_DEALT)
	update(&p.DmgTaken, incoming.DmgTaken, protobuf.GameUpdateMessage_PlayerUpdate_TAKEN)
	update(&p.Level, incoming.Level, protobuf.GameUpdateMessage_PlayerUpdate_LEVEL)

	return changes
}

func (p *playerData) updateGold(incoming cjson.Player) bool {
	if incoming.Gold > p.GoldMap.Total {
		p.GoldMap = convertGoldmap(incoming.GoldMap, incoming.Gold)
		return true
	}
	return false
}

func (p *playerData) updateItems(incoming cjson.Player) ([]int64, bool) {
	diff := core.Diff(p.Items, incoming.Items)

	if len(diff) == 0 {
		return nil, false
	}

	criticalSet := static.LoadImportantItems()

	var importantNewItems []int64
	for _, itemID := range diff {
		if _, isCritical := criticalSet[itemID]; isCritical {
			importantNewItems = append(importantNewItems, itemID)
		}
	}

	p.Items = incoming.Items
	return importantNewItems, true
}

func convertItemToProto(data []int64) *protobuf.GameUpdateMessage_Items {
	return &protobuf.GameUpdateMessage_Items{
		Items: data,
	}
}

func (b *banData) updateBanSide(incoming int) bool {
	if incoming != b.CurrentSide {
		b.CurrentSide = incoming
		return true
	}
	return false
}

func (b *banData) updateBanList(index int, incomming []int64) bool {
	if !slices.Equal(b.Bans[index], incomming) {
		b.Bans[index] = incomming
		return true
	}
	return false
}

func (b *banData) toSnapshot() *protobuf.GameUpdateMessage_BanSnapshot {
	return &protobuf.GameUpdateMessage_BanSnapshot{
		Side:     int32(b.CurrentSide),
		BlueBans: b.Bans[0],
		RedBans:  b.Bans[1],
	}
}

func (p *pickData) updatePickLength(side int, newLen int) bool {
	if side == 0 && p.CurrentPickLength != 0 {
		p.CurrentPickLength = 0
		return true
	}

	if p.CurrentPickSide != side || p.CurrentPickLength != newLen {
		p.CurrentPickSide = side
		p.CurrentPickLength = newLen
		return true
	}

	return false
}

// TODO: sync the ban turn based on the number of bans each team has
//
//	func (h *History) detectStartBan(banning string) bool {
//		if banning != h.BanData.currentBanName || h.BanData.pickTurnRef != h.PickData.Turn {
//			h.BanData.Turn++
//			h.BanData.currentBanName = banning
//			h.BanData.pickTurnRef = h.PickData.Turn
//			return true
//		}
//		return false
//	}
//
//	func (p *pickData) setTurn(incoming int) bool {
//		if incoming != p.Turn {
//			p.Turn = incoming
//			return true
//		}
//		return false
//	}
//
//	func (b *banData) setBanList(blue, red []int64) (int, []int64) {
//		isChanged := 0
//		var campChanged []int64
//
//		if !slices.Equal(b.Bans[0], blue) {
//			isChanged = 1
//			b.Bans[0] = blue
//			campChanged = b.Bans[0]
//		}
//
//		if !slices.Equal(b.Bans[1], red) {
//			isChanged = 2
//			b.Bans[1] = red
//			campChanged = b.Bans[1]
//		}
//
//		return isChanged, campChanged
//	}
func (p *pickData) setTempPicks(blue, red []int64) bool {
	var isChange = false

	blueDiffs := core.Diff(p.TempPicks[0], blue)
	redDiffs := core.Diff(p.TempPicks[1], red)

	if len(blueDiffs) != 0 {
		p.TempPicks[0] = slices.Concat(p.TempPicks[0], blueDiffs)
		isChange = true
	}

	if len(redDiffs) != 0 {
		p.TempPicks[1] = slices.Concat(p.TempPicks[1], redDiffs)
		isChange = true
	}

	return isChange
}

func (h *History) updateTortoiseTimer(incoming int) bool {
	if incoming < h.tortoiseTimer {
		h.tortoiseTimer = incoming
		return h.tortoiseTimer == 0
	}

	if h.tortoiseTimer == 0 && incoming > h.tortoiseTimer {
		h.tortoiseTimer = incoming
	}

	return false
}

func (h *History) updateLordTimer(incoming int) bool {
	if incoming < h.lordTimer {
		h.lordTimer = incoming
		return h.lordTimer == 0
	}

	if h.lordTimer == 0 && incoming > h.lordTimer {
		h.lordTimer = incoming
	}

	return false
}

// updateKillEvent returns event indicator (ok), boss type (lord or tortoise), killer name, is steal, side
func (h *History) updateKillEvent(data cjson.StreamData) (bool, string, string, bool, int) {
	if len(data.Events) <= 0 || len(data.Events) == h.eventLength {
		return false, "", "", false, 0
	}
	h.eventLength = len(data.Events)
	latestEvent := data.Events[len(data.Events)-1]
	if latestEvent.EventType == "kill_boss" {
		return true, latestEvent.BossName, latestEvent.KillerName, len(latestEvent.ExtraParam) > 0, latestEvent.CampID
	}

	return false, "", "", false, 0
}

func (h *History) checkAdjustTimestamp() bool {
	if h.swapStartTimeStamp.IsZero() {
		h.swapStartTimeStamp = time.Now().Add(waitTime)
		return false
	} else {
		if time.Since(h.swapStartTimeStamp) >= waitTime {
			return true
		}
	}

	return false
}

//func (h *History) updateSwaps(data cjson.Camp, side int) (bool, [][2]int) {
//	incoming := picksOrderByNames(data.Players, h.namesOrderedByRow[side])
//
//	swaps := changedPositions(h.PickData.TempPicks[side], incoming)
//	if len(swaps) > 0 {
//		h.PickData.TempPicks[side] = incoming
//		return true, swaps
//	}
//
//	return false, nil
//}

func changedPositions[T comparable](oldSlice, newSlice []T) [][2]int {
	newIndex := make(map[T]int, len(newSlice))
	for i, v := range newSlice {
		newIndex[v] = i
	}

	changes := make([][2]int, 0)

	for oldIdx, v := range oldSlice {
		if newIdx, ok := newIndex[v]; ok && newIdx != oldIdx {
			changes = append(changes, [2]int{oldIdx, newIdx})
		}
	}

	return changes
}

func picksOrderByNames(items []cjson.Player, names []string) []int64 {
	m := make(map[string]int64, len(items))
	for _, it := range items {
		m[it.Name] = it.PickChamp
	}

	result := make([]int64, 0, len(names))
	for _, n := range names {
		result = append(result, m[n])
	}

	return result
}
