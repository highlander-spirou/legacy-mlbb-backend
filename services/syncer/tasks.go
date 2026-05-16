package syncer

import (
	"mlbb_backend/core/dto/protobuf"
	"mlbb_backend/platform/db"
)

func SyncSeriesName(db *db.Tournament) SyncTask {
	return func() ([]byte, error) {
		seriesId, total, err := db.GetSeriesName()
		if err != nil {
			return nil, err
		}
		return protobuf.ComposeSeriesName(seriesId, total)
	}
}

/*func SyncPage() SyncTask {
	return func() ([]byte, error) {
		page, err := db.GetDb().GetPage()
		if err != nil {
			return nil, err
		}
		return protobuf.ComposePageMessage(page)
	}
}

func SyncBottomPanel() SyncTask {
	return func() ([]byte, error) {
		id, err := db.GetDb().GetBottomPanel()
		if err != nil {
			return nil, err
		}
		return protobuf.ComposeBottomPanelMessage(protobuf.ControlMessage_ChangeBottomPanel_PanelEnum(id))
	}
}

func SyncSidePanel() SyncTask {
	return func() ([]byte, error) {
		id, err := db.GetDb().GetSidePanel()
		if err != nil {
			return nil, err
		}
		return protobuf.ComposeSidePanelMessage(protobuf.ControlMessage_ChangeSidePanel_PanelEnum(id))
	}
}

func SyncCombatDmg() SyncTask {
	return func() ([]byte, error) {
		state, err := db.GetDb().GetCombatDmg()
		if err != nil {
			return nil, err
		}
		return protobuf.ComposeCombatDmgMessage(state)
	}
}

func SyncPause(p core.Pipeline) SyncTask {
	return func() ([]byte, error) {
		return protobuf.ComposePauseGameMessage(p.GetPauseStatus())
	}
}

func SyncPipelineStatus(p core.Pipeline) SyncTask {
	return func() ([]byte, error) {
		return protobuf.ComposePipelineStatusMsg(p.GetStatus())
	}
}

// TODO: test empty
func SyncCurrentMatch() SyncTask {
	return func() ([]byte, error) {
		lineups, err := db.GetDb().GetCurrentMatch()
		if err != nil {
			return nil, err
		}
		return protobuf.ComposeLineupMessage(lineups)
	}
}

func SyncMatchupPanel() SyncTask {
	return func() ([]byte, error) {
		matchups, err := db.GetDb().GetMatchupPanel()
		if err != nil {
			return nil, err
		}
		return protobuf.ComposeChangeMatchupPanel(matchups)
	}
}

func SyncSeriesDetails() SyncTask {
	return func() ([]byte, error) {
		seriesDetails, err := db.GetDb().QuerySeriesDetails()
		if err != nil {
			return nil, err
		}
		return protobuf.ComposeMessageFromSeriesDetails(seriesDetails)
	}
}

func SyncLastPick() SyncTask {
	return func() ([]byte, error) {
		state, swap, err := db.GetDb().GetLastPick()
		if err != nil {
			return nil, err
		}
		return protobuf.ComposeLastPickMessage(state, swap)
	}
}

func SyncPosition() SyncTask {
	return func() ([]byte, error) {
		positions, err := db.GetDb().GetPosition()
		if err != nil {
			return nil, err
		}
		return protobuf.ComposePositionMessage(positions)
	}
}

func SyncShowBanpick() SyncTask {
	return func() ([]byte, error) {
		show, err := db.GetDb().GetShowBanpick()
		if err != nil {
			return nil, err
		}
		return protobuf.ComposeShowBanpickPageMessage(show)
	}
}

func SyncBestOfData(p core.Pipeline) SyncTask {
	return func() ([]byte, error) {
		bestofs, err := p.GetBestOfData()
		if err != nil {
			return nil, err
		}
		return protobuf.ComposeUpdateBestOfMessage(bestofs)
	}
}

func SyncBestOfSelection() SyncTask {
	return func() ([]byte, error) {
		data, err := db.GetDb().GetBestOfSelection()
		if err != nil {
			return nil, err
		}
		return protobuf.ComposeSelectBestOfMessage(data)
	}
}*/
