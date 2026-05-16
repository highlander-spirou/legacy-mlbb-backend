package protobuf

import (
	"github.com/rs/zerolog/log"
	"google.golang.org/protobuf/proto"
)

type BytesResult struct {
	value []byte
	err   error
}

// ErrorHandler is an optional callback.
type ErrorHandler func(error)

// Wrap converts a traditional ([]byte, error)
// into a monadic wrapper.
func Wrap(v []byte, err error) BytesResult {
	return BytesResult{
		value: v,
		err:   err,
	}
}

// HandleErr logs the error and optionally runs extra logic.
func (r BytesResult) HandleErr(handler ...ErrorHandler) BytesResult {
	if r.err != nil {
		// Generic behavior everywhere
		log.Error().Err(r.err).Msg("operation failed")

		// Optional niche behavior
		if len(handler) > 0 && handler[0] != nil {
			handler[0](r.err)
		}
	}

	return r
}

// Bytes unwraps the result.
func (r BytesResult) Bytes() ([]byte, bool) {
	if r.err != nil {
		return nil, true
	}
	return r.value, false
}

func marshal(cat Message_Category, payload isMessage_Payload) ([]byte, error) {
	return proto.Marshal(
		&Message{
			Category: cat,
			Payload:  payload,
		},
	)
}

func syncFactory(t SyncMessage_Enum) ([]byte, error) {
	return marshal(
		Message_SYNC, &Message_Sync{
			Sync: &SyncMessage{Type: t},
		},
	)
}

func gameUpdateFactory(t GameUpdateMessage_Enum, p isGameUpdateMessage_Payload) ([]byte, error) {
	return marshal(
		Message_GAME_UPDATE, &Message_GameUpdate{
			GameUpdate: &GameUpdateMessage{Type: t, Payload: p},
		},
	)
}

func controlFactory(t ControlMessage_Enum, p isControlMessage_Payload) ([]byte, error) {
	return marshal(
		Message_CONTROL, &Message_Control{
			Control: &ControlMessage{Type: t, Payload: p},
		},
	)
}

type payloadConstructor func(int64) isGameUpdateMessage_PlayerUpdate_Payload

var numericPayloadConstructors = map[GameUpdateMessage_PlayerUpdate_UpdateEnum]payloadConstructor{
	GameUpdateMessage_PlayerUpdate_DEALT: func(v int64) isGameUpdateMessage_PlayerUpdate_Payload {
		return &GameUpdateMessage_PlayerUpdate_Dealt{Dealt: v}
	},
	GameUpdateMessage_PlayerUpdate_TAKEN: func(v int64) isGameUpdateMessage_PlayerUpdate_Payload {
		return &GameUpdateMessage_PlayerUpdate_Taken{Taken: v}
	},
	GameUpdateMessage_PlayerUpdate_KILL: func(v int64) isGameUpdateMessage_PlayerUpdate_Payload {
		return &GameUpdateMessage_PlayerUpdate_Kill{Kill: v}
	},
	GameUpdateMessage_PlayerUpdate_DEATH: func(v int64) isGameUpdateMessage_PlayerUpdate_Payload {
		return &GameUpdateMessage_PlayerUpdate_Death{Death: v}
	},
	GameUpdateMessage_PlayerUpdate_ASSIST: func(v int64) isGameUpdateMessage_PlayerUpdate_Payload {
		return &GameUpdateMessage_PlayerUpdate_Assist{Assist: v}
	},
	GameUpdateMessage_PlayerUpdate_IMPORTANT_ITEM: func(v int64) isGameUpdateMessage_PlayerUpdate_Payload {
		return &GameUpdateMessage_PlayerUpdate_Important{Important: v}
	},
	GameUpdateMessage_PlayerUpdate_LEVEL: func(v int64) isGameUpdateMessage_PlayerUpdate_Payload {
		return &GameUpdateMessage_PlayerUpdate_Level{Level: int32(v)}
	},
}

func ComposeSyncMatchCreated() ([]byte, error) {
	return syncFactory(SyncMessage_MATCH_CREATED)
}

//func ComposeSeriesName(name string, total int) ([]byte, error) {
//	return syncFactory(
//		SyncMessage_SERIES_NAME, &SyncMessage_SeriesName_{
//			SeriesName: &SyncMessage_SeriesName{
//				Id:    name,
//				Total: int32(total),
//			},
//		},
//	)
//}
//
//func ComposePipelineStatusMsg(state SyncMessage_PipelineStatus_PipelineEnum) ([]byte, error) {
//	return syncFactory(
//		SyncMessage_PIPELINE_STATUS, &SyncMessage_PipelineStatus_{
//			PipelineStatus: &SyncMessage_PipelineStatus{State: state},
//		},
//	)
//}
//
//func ComposeNetworkStatusMsg(interval float64, latencies float64) ([]byte, error) {
//	return syncFactory(
//		SyncMessage_NETWORK_STATUS, &SyncMessage_NetworkStatus_{
//			NetworkStatus: &SyncMessage_NetworkStatus{Interval: interval, Latencies: latencies},
//		},
//	)
//}
//
//func ComposePauseGameMessage(state bool) ([]byte, error) {
//	return syncFactory(
//		SyncMessage_PAUSE_GAME, &SyncMessage_PauseGame_{
//			PauseGame: &SyncMessage_PauseGame{State: state},
//		},
//	)
//}
//
//func ComposeLineupMessage(lineups *SyncMessage_Lineups) ([]byte, error) {
//	return syncFactory(SyncMessage_LINEUPS, &SyncMessage_Lineups_{Lineups: lineups})
//}
//
//func ComposeMessageFromSeriesDetails(seriesDetails *SyncMessage_SeriesDetails) ([]byte, error) {
//	return syncFactory(SyncMessage_SERIES_DETAILS, &SyncMessage_SeriesDetails_{SeriesDetails: seriesDetails})
//}
//
//func ComposePositionMessage(names []string) ([]byte, error) {
//	return syncFactory(
//		SyncMessage_POSITIONS, &SyncMessage_Positions_{
//			Positions: &SyncMessage_Positions{Name: names},
//		},
//	)
//}
//
//func ComposeGameTimeMessage(gameTime int) ([]byte, error) {
//	return syncFactory(
//		SyncMessage_GAME_TIME, &SyncMessage_GameTime_{GameTime: &SyncMessage_GameTime{Time: int32(gameTime)}},
//	)
//}
//
//func ComposeWinSeriesMessage(data []yada.CurrentSeriesScore) ([]byte, error) {
//	dataList := make([]*SyncMessage_TeamScore, 0, 2)
//
//	for _, row := range data {
//		dataList = append(
//			dataList, &SyncMessage_TeamScore{
//				TeamId: int32(row.TeamId),
//				Score:  int32(row.Score),
//			},
//		)
//	}
//
//	return syncFactory(
//		SyncMessage_WIN_SERIES, &SyncMessage_WinSeries_{
//			WinSeries: &SyncMessage_WinSeries{
//				TeamScore: dataList,
//			},
//		},
//	)
//}

func ComposeRuneChange(name string, runes map[string]int) ([]byte, error) {
	pbValues := make(map[string]int64, len(runes))
	for k, v := range runes {
		pbValues[k] = int64(v)
	}
	return gameUpdateFactory(
		GameUpdateMessage_RUNE, &GameUpdateMessage_RuneMap_{
			RuneMap: &GameUpdateMessage_RuneMap{
				Name: name, Runes: &GameUpdateMessage_RuneInnerMap{Values: pbValues},
			},
		},
	)
}

func ComposePlayerUpdateInt(name string, data int, enum GameUpdateMessage_PlayerUpdate_UpdateEnum) ([]byte, error) {
	constuct, ok := numericPayloadConstructors[enum]
	if !ok {
		log.Fatal().Msg("unknown GameUpdateMessage")
	}
	return gameUpdateFactory(
		GameUpdateMessage_PLAYER_DATA, &GameUpdateMessage_PlayerUpdate_{
			PlayerUpdate: &GameUpdateMessage_PlayerUpdate{Type: enum, Name: name, Payload: constuct(int64(data))},
		},
	)
}

func ComposePlayerUpdateGold(name string, data *GameUpdateMessage_GoldMap) ([]byte, error) {
	return gameUpdateFactory(
		GameUpdateMessage_PLAYER_DATA, &GameUpdateMessage_PlayerUpdate_{
			PlayerUpdate: &GameUpdateMessage_PlayerUpdate{
				Type: GameUpdateMessage_PlayerUpdate_GOLD, Name: name,
				Payload: &GameUpdateMessage_PlayerUpdate_Gold{Gold: data},
			},
		},
	)
}

func ComposePlayerUpdateItems(name string, data *GameUpdateMessage_Items) ([]byte, error) {
	return gameUpdateFactory(
		GameUpdateMessage_PLAYER_DATA, &GameUpdateMessage_PlayerUpdate_{
			PlayerUpdate: &GameUpdateMessage_PlayerUpdate{
				Type: GameUpdateMessage_PlayerUpdate_ITEMS, Name: name,
				Payload: &GameUpdateMessage_PlayerUpdate_Items{Items: data},
			},
		},
	)
}

func ComposeTeamDataChange(side int, key string, value int) ([]byte, error) {
	return gameUpdateFactory(
		GameUpdateMessage_TEAM_DATA, &GameUpdateMessage_TeamDataChange_{
			TeamDataChange: &GameUpdateMessage_TeamDataChange{
				Type: TeamDataChangeEnumMap[key], Data: int32(value), Side: int32(side),
			},
		},
	)
}

func ComposeKillBossMessage(name string, steal bool, side int) ([]byte, error) {
	return gameUpdateFactory(
		GameUpdateMessage_BOSS_KILL, &GameUpdateMessage_KillBoss_{
			KillBoss: &GameUpdateMessage_KillBoss{Name: name, Steal: steal, Side: int32(side)},
		},
	)
}

func ComposeStateChangeMessage(state string) ([]byte, error) {
	return gameUpdateFactory(
		GameUpdateMessage_STATE_CHANGE, &GameUpdateMessage_StateChange_{
			StateChange: &GameUpdateMessage_StateChange{State: state},
		},
	)
}

func ComposeBanSnapshot(snapshot *GameUpdateMessage_BanSnapshot) ([]byte, error) {
	return gameUpdateFactory(
		GameUpdateMessage_BAN_SNAPSHOT, &GameUpdateMessage_BanSnapshot_{
			BanSnapshot: snapshot,
		},
	)
}

func ComposePickByNameChange(data map[string]int64, side int) ([]byte, error) {
	picksByName := make([]*GameUpdateMessage_PickByName, len(data))
	i := 0
	for k, v := range data {
		picksByName[i] = &GameUpdateMessage_PickByName{
			Name: k,
			Pick: v,
		}
		i++
	}

	return gameUpdateFactory(
		GameUpdateMessage_ADJUST_PICK, &GameUpdateMessage_AdjustPick_{
			AdjustPick: &GameUpdateMessage_AdjustPick{
				Side:  int32(side),
				Picks: picksByName,
			},
		},
	)
}

func ComposeBestOf(enum GameUpdateMessage_Bestof_Enum, name string, value int) *GameUpdateMessage_Bestof {
	return &GameUpdateMessage_Bestof{
		Enum:  enum,
		Name:  name,
		Value: int32(value),
	}
}

func ComposeUpdateBestOfMessage(bestofs []*GameUpdateMessage_Bestof) ([]byte, error) {
	return gameUpdateFactory(
		GameUpdateMessage_BEST_OF, &GameUpdateMessage_Bestof_{
			Bestof: &GameUpdateMessage_UpdateBestof{
				Bestof: bestofs,
			},
		},
	)
}

func ComposeMapTypeMessage(mapType int32, patch string) ([]byte, error) {
	return gameUpdateFactory(
		GameUpdateMessage_MAP_TYPE, &GameUpdateMessage_MapType_{
			MapType: &GameUpdateMessage_MapType{Type: mapType, Patch: patch},
		},
	)
}

func ComposePickSnapshot(picks [2][]int64, side, length int32) ([]byte, error) {
	intArray := make([]*GameUpdateMessage_IntArray, len(picks))
	for i, v := range picks {
		intArray[i] = &GameUpdateMessage_IntArray{
			Values: v,
		}
	}

	return gameUpdateFactory(
		GameUpdateMessage_PICK_SNAPSHOT, &GameUpdateMessage_PickSnapshot_{
			PickSnapshot: &GameUpdateMessage_PickSnapshot{
				Side:       side,
				PickLength: length,
				Picks:      intArray,
			},
		},
	)
}

func ComposeSidePanelMessage(enum ControlMessage_ChangeSidePanel_PanelEnum) ([]byte, error) {
	return controlFactory(
		ControlMessage_SIDE_PANEL, &ControlMessage_ChangeSidePanel_{
			ChangeSidePanel: &ControlMessage_ChangeSidePanel{Panel: enum},
		},
	)
}

func ComposeBottomPanelMessage(enum ControlMessage_ChangeBottomPanel_PanelEnum) ([]byte, error) {
	return controlFactory(
		ControlMessage_BOTTOM_PANEL, &ControlMessage_ChangeBottomPanel_{
			ChangeBottomPanel: &ControlMessage_ChangeBottomPanel{Panel: enum},
		},
	)
}

func ComposePageMessage(page int) ([]byte, error) {
	return controlFactory(
		ControlMessage_CHANGE_PAGE, &ControlMessage_ChangePage_{
			ChangePage: &ControlMessage_ChangePage{Page: ControlMessage_ChangePage_PageEnum(page)},
		},
	)
}

func ComposeChangeMatchupPanel(id int) ([]byte, error) {
	return controlFactory(
		ControlMessage_MATCHUP_PANEL, &ControlMessage_ChangeMatchupPanel_{
			ChangeMatchupPanel: &ControlMessage_ChangeMatchupPanel{Panel: ControlMessage_ChangeMatchupPanel_PanelEnum(id)},
		},
	)
}

func ComposeLastPickMessage(state bool, swap bool) ([]byte, error) {
	return controlFactory(
		ControlMessage_LAST_PICK, &ControlMessage_LastPick_{
			LastPick: &ControlMessage_LastPick{LastPick: state, Swap: swap},
		},
	)
}

func ComposeShowBanpickPageMessage(show bool) ([]byte, error) {
	return controlFactory(
		ControlMessage_SHOW_BANPICK, &ControlMessage_ShowBanPick{
			ShowBanPick: &ControlMessage_ShowBanpick{Show: show},
		},
	)
}

func ComposeSelectBestOfMessage(ids []int32) ([]byte, error) {
	idsEnum := make([]GameUpdateMessage_Bestof_Enum, len(ids))
	for i, id := range ids {
		idsEnum[i] = GameUpdateMessage_Bestof_Enum(id)
	}

	return controlFactory(
		ControlMessage_BEST_OF, &ControlMessage_SelectBestOf_{
			SelectBestOf: &ControlMessage_SelectBestOf{
				Bestof: idsEnum,
			},
		},
	)
}

func ComposeCombatDmgMessage(state bool) ([]byte, error) {
	return controlFactory(
		ControlMessage_COMBAT_DMG, &ControlMessage_CombatDmg_{
			CombatDmg: &ControlMessage_CombatDmg{State: state},
		},
	)
}
