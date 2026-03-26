package protobuf

import (
	"github.com/rs/zerolog/log"
	"google.golang.org/protobuf/proto"
)

func marshal(cat Message_Category, payload isMessage_Payload) ([]byte, error) {
	return proto.Marshal(
		&Message{
			Category: cat,
			Payload:  payload,
		},
	)
}

func syncFactory(t SyncMessage_Enum, p isSyncMessage_Payload) ([]byte, error) {
	return marshal(
		Message_SYNC, &Message_Sync{
			Sync: &SyncMessage{Type: t, Payload: p},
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

func ComposePipelineStatusMsg(state SyncMessage_PipelineStatus_PipelineEnum) ([]byte, error) {
	return syncFactory(
		SyncMessage_PIPELINE_STATUS, &SyncMessage_PipelineStatus_{
			PipelineStatus: &SyncMessage_PipelineStatus{State: state},
		},
	)
}

func ComposeNetworkStatusMsg(interval float64) ([]byte, error) {
	return syncFactory(
		SyncMessage_NETWORK_STATUS, &SyncMessage_NetworkStatus_{
			NetworkStatus: &SyncMessage_NetworkStatus{Interval: interval},
		},
	)
}

func ComposePauseGameMessage(state bool) ([]byte, error) {
	return syncFactory(
		SyncMessage_PAUSE_GAME, &SyncMessage_PauseGame_{
			PauseGame: &SyncMessage_PauseGame{State: state},
		},
	)
}

func ComposeLineupMessage(lineups *SyncMessage_Lineups) ([]byte, error) {
	return syncFactory(SyncMessage_LINEUPS, &SyncMessage_Lineups_{Lineups: lineups})
}

func ComposeMessageFromSeriesDetails(seriesDetails *SyncMessage_SeriesDetails) ([]byte, error) {
	return syncFactory(SyncMessage_SERIES_DETAILS, &SyncMessage_SeriesDetails_{SeriesDetails: seriesDetails})
}

func ComposePositionMessage(names []string) ([]byte, error) {
	return syncFactory(
		SyncMessage_POSITIONS, &SyncMessage_Positions_{
			Positions: &SyncMessage_Positions{Name: names},
		},
	)
}

func ComposeGameTimeMessage(gameTime int) ([]byte, error) {
	return syncFactory(
		SyncMessage_GAME_TIME, &SyncMessage_GameTime_{GameTime: &SyncMessage_GameTime{Time: int32(gameTime)}},
	)
}

func ComposeWinSeriesMessage(one, two int) ([]byte, error) {
	return syncFactory(
		SyncMessage_WIN_SERIES, &SyncMessage_WinSeries_{
			WinSeries: &SyncMessage_WinSeries{
				One: int32(one),
				Two: int32(two),
			},
		},
	)
}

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

func ComposeStartBanMessage(turn int) ([]byte, error) {
	return gameUpdateFactory(
		GameUpdateMessage_START_BAN, &GameUpdateMessage_StartBan_{
			StartBan: &GameUpdateMessage_StartBan{Turn: int32(turn)},
		},
	)
}

func ComposeOnBanMessage(side int, ids []int64) ([]byte, error) {
	return gameUpdateFactory(
		GameUpdateMessage_ON_BAN, &GameUpdateMessage_OnBan_{
			OnBan: &GameUpdateMessage_OnBan{Side: int32(side), Ids: ids},
		},
	)
}

func ComposeStartPickMessage(turn int) ([]byte, error) {
	return gameUpdateFactory(
		GameUpdateMessage_START_PICK, &GameUpdateMessage_StartPick_{
			StartPick: &GameUpdateMessage_StartPick{Turn: int32(turn)},
		},
	)
}

func ComposeOnPickMessage(side int, ids []int64) ([]byte, error) {
	return gameUpdateFactory(
		GameUpdateMessage_ON_PICK, &GameUpdateMessage_OnPick_{
			OnPick: &GameUpdateMessage_OnPick{Side: int32(side), Ids: ids},
		},
	)
}

func ComposePickByNameChange(name string, pick int64) ([]byte, error) {
	return gameUpdateFactory(
		GameUpdateMessage_ADJUST_PICK, &GameUpdateMessage_AdjustPick_{
			AdjustPick: &GameUpdateMessage_AdjustPick{Name: name, Pick: pick},
		},
	)
}

func ComposePickSwapMessage(side int, original int, destination int) ([]byte, error) {
	return gameUpdateFactory(
		GameUpdateMessage_PICK_SWAP, &GameUpdateMessage_AdjustPickV2_{
			AdjustPickV2: &GameUpdateMessage_AdjustPickV2{
				Side: int32(side), Original: int32(original), Destination: int32(destination),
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
