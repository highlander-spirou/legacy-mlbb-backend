package pipeline

import (
	"slices"
	"time"

	"mlbb_backend/core"
	"mlbb_backend/core/interfaces/ezjson"
	"mlbb_backend/core/interfaces/protobuf"
	"mlbb_backend/service/db"
	"mlbb_backend/static"
)

const (
	waitTime = time.Millisecond * 3000
)

type history struct {
	phase              string
	picksByName        map[string]int64
	runes              map[string]map[string]int
	isRuneSet          map[string]struct{}
	teamData           [2]*camp
	players            map[string]*playerData
	isClockStart       bool
	banData            *banData
	pickData           *pickData
	tortoiseTimer      int
	lordTimer          int
	eventLength        int
	postGame           *postGame
	swapStartTimeStamp time.Time
	namesOrderedByRow  [2][]string
	clock              int
	bestOf             map[protobuf.GameUpdateMessage_Bestof_Enum]bestOfValue
}

type banData struct {
	turn           int
	bans           [2][]int64
	currentBanName string
	pickTurnRef    int
}

type pickData struct {
	turn      int
	tempPicks [2][]int64
}

type postGame struct {
	win      int
	gameTime int
	mvp      string
}

type bestOfValue struct {
	name  string
	value int
}

func newHistory() (*history, error) {
	namesOrderedByRow, err := db.GetDb().GetOrderedLineups()
	if err != nil {
		return nil, err
	}

	return &history{
		picksByName: make(map[string]int64),
		runes:       make(map[string]map[string]int),
		isRuneSet:   map[string]struct{}{},
		teamData: [2]*camp{
			new(camp),
			new(camp),
		},
		players:           make(map[string]*playerData),
		isClockStart:      true,
		banData:           new(banData),
		pickData:          new(pickData),
		postGame:          new(postGame),
		namesOrderedByRow: namesOrderedByRow,
		bestOf:            newBestof(),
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

func (h *history) changePauseStatus(isPause bool) bool {
	if h.isClockStart != isPause {
		h.isClockStart = isPause
		return true
	}
	return false
}

func (h *history) changePhase(phase string) bool {
	if h.phase != phase {
		h.phase = phase
		return true
	}
	return false
}

func (h *history) changeRunes(name string, runes map[string]int) bool {
	if _, found := h.isRuneSet[name]; !found {
		h.runes[name] = runes
		h.isRuneSet[name] = struct{}{}
		return true
	}
	return false
}

func (h *history) changePicksByName(name string, pick int64) bool {
	if lastPick, found := h.picksByName[name]; found && lastPick == pick {
		return false
	} else {
		h.picksByName[name] = pick
		return true
	}
}

type camp struct {
	Score    int
	Tower    int
	Lord     int
	Tortoise int
	Money    int
	BlueBuff int
	RedBuff  int
	IsWin    bool
}

func (c *camp) updateTeamValue(old ezjson.Camp) []string {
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
	minion     int
	creeps     int
	objectives int
	kills      int
	passive    int
	other      int
	total      int
}

// convertGoldmap converts goldMap from game server
func convertGoldmap(data ezjson.GoldMap, totalGold int) goldMap {
	passiveGold := totalGold - (data.Minion + data.Creeps + data.Objectives + data.Turrets + data.Equipment + data.Kills + data.Emblem)

	return goldMap{
		total:      totalGold,
		minion:     data.Minion,
		creeps:     data.Creeps,
		kills:      data.Kills,
		objectives: data.Objectives + data.Turrets,
		other:      data.Emblem + data.Equipment,
		passive:    passiveGold,
	}
}

func (g *goldMap) toProto() *protobuf.GameUpdateMessage_GoldMap {
	return &protobuf.GameUpdateMessage_GoldMap{
		Minion:     int64(g.minion),
		Creeps:     int64(g.creeps),
		Objectives: int64(g.objectives),
		Kills:      int64(g.kills),
		Passive:    int64(g.passive),
		Other:      int64(g.other),
		Total:      int64(g.total),
	}
}

type playerData struct {
	goldMap  goldMap
	dmgDealt int
	dmgTaken int
	items    []int64
	kill     int
	death    int
	assist   int
	level    int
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

func (p *playerData) updataValues(incoming ezjson.Player) []playerDataChange {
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

func (p *playerData) updateIncrementalFields(incoming ezjson.Player) []playerDataChange {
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

	update(&p.kill, incoming.Kill, protobuf.GameUpdateMessage_PlayerUpdate_KILL)
	update(&p.death, incoming.Dead, protobuf.GameUpdateMessage_PlayerUpdate_DEATH)
	update(&p.assist, incoming.Assist, protobuf.GameUpdateMessage_PlayerUpdate_ASSIST)
	update(&p.dmgDealt, incoming.DmgDealt, protobuf.GameUpdateMessage_PlayerUpdate_DEALT)
	update(&p.dmgTaken, incoming.DmgTaken, protobuf.GameUpdateMessage_PlayerUpdate_TAKEN)
	update(&p.level, incoming.Level, protobuf.GameUpdateMessage_PlayerUpdate_LEVEL)

	return changes
}

func (p *playerData) updateGold(incoming ezjson.Player) bool {
	if incoming.Gold > p.goldMap.total {
		p.goldMap = convertGoldmap(incoming.GoldMap, incoming.Gold)
		return true
	}
	return false
}

func (p *playerData) updateItems(incoming ezjson.Player) ([]int64, bool) {
	diff := core.Diff(p.items, incoming.Items)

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

	p.items = incoming.Items
	return importantNewItems, true
}

func convertItemToProto(data []int64) *protobuf.GameUpdateMessage_Items {
	return &protobuf.GameUpdateMessage_Items{
		Items: data,
	}
}

func (h *history) detectStartBan(banning string) bool {
	if banning != h.banData.currentBanName || h.banData.pickTurnRef != h.pickData.turn {
		h.banData.turn++
		h.banData.currentBanName = banning
		h.banData.pickTurnRef = h.pickData.turn
		return true
	}
	return false
}

func (p *pickData) setTurn(incoming int) bool {
	if incoming != p.turn {
		p.turn = incoming
		return true
	}
	return false
}

func (b *banData) setBanList(blue, red []int64) (int, []int64) {
	isChanged := 0
	var campChanged []int64

	if !slices.Equal(b.bans[0], blue) {
		isChanged = 1
		b.bans[0] = blue
		campChanged = b.bans[0]
	}

	if !slices.Equal(b.bans[1], red) {
		isChanged = 2
		b.bans[1] = red
		campChanged = b.bans[1]
	}

	return isChanged, campChanged
}

func (p *pickData) setTempPicks(blue, red []int64) (bool, int, []int64) {
	var campChanged int
	var isChange = false
	var changes []int64

	blueDiffs := core.Diff(p.tempPicks[0], blue)
	redDiffs := core.Diff(p.tempPicks[1], red)

	if len(blueDiffs) != 0 {
		p.tempPicks[0] = slices.Concat(p.tempPicks[0], blueDiffs)
		isChange = true
		campChanged = 1
		changes = blueDiffs
	}

	if len(redDiffs) != 0 {
		p.tempPicks[1] = slices.Concat(p.tempPicks[1], redDiffs)
		isChange = true
		campChanged = 2
		changes = redDiffs
	}

	return isChange, campChanged, changes
}

func (h *history) updateTortoiseTimer(incoming int) bool {
	if incoming < h.tortoiseTimer {
		h.tortoiseTimer = incoming
		return h.tortoiseTimer == 0
	}

	if h.tortoiseTimer == 0 && incoming > h.tortoiseTimer {
		h.tortoiseTimer = incoming
	}

	return false
}

func (h *history) updateLordTimer(incoming int) bool {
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
func (h *history) updateKillEvent(data ezjson.StreamData) (bool, string, string, bool, int) {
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

func (h *history) checkAdjustTimestamp() bool {
	if h.swapStartTimeStamp.IsZero() {
		h.swapStartTimeStamp = time.Now()
		return false
	} else {
		if time.Since(h.swapStartTimeStamp) >= waitTime {
			return true
		}
	}

	return false
}

func (h *history) updateSwaps(data ezjson.Camp, side int) (bool, [][2]int) {
	incoming := picksOrderByNames(data.Players, h.namesOrderedByRow[side])

	swaps := changedPositions(h.pickData.tempPicks[side], incoming)
	if len(swaps) > 0 {
		h.pickData.tempPicks[side] = incoming
		return true, swaps
	}

	return false, nil
}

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

func picksOrderByNames(items []ezjson.Player, names []string) []int64 {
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

type History struct {
	Phase              string                    `json:"phase"`
	PicksByName        map[string]int64          `json:"picksByName"`
	Runes              map[string]map[string]int `json:"runes"`
	IsRuneSet          map[string]struct{}       `json:"isRuneSet"`
	TeamData           [2]*camp                  `json:"teamData"`
	Players            map[string]*playerData    `json:"players"`
	IsClockStart       bool                      `json:"isClockStart"`
	BanData            *banData                  `json:"banData"`
	PickData           *pickData                 `json:"pickData"`
	TortoiseTimer      int                       `json:"tortoiseTimer"`
	LordTimer          int                       `json:"lordTimer"`
	EventLength        int                       `json:"eventLength"`
	PostGame           *postGame                 `json:"postGame"`
	SwapStartTimeStamp time.Time                 `json:"swapStartTimeStamp"`
	NamesOrderedByRow  [2][]string               `json:"namesOrderedByRow"`
	Clock              int                       `json:"clock"`
}
