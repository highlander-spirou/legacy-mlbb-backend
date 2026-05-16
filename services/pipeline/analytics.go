package pipeline

import (
	"fmt"
	"slices"
	"time"

	"github.com/mailru/easyjson"
	"github.com/rs/zerolog/log"

	"mlbb_backend/core"
	"mlbb_backend/core/config"
	"mlbb_backend/core/dto/cjson"
	"mlbb_backend/core/dto/protobuf"
)

func (p *pipeline) processData() {
	defer func() {
		if r := recover(); r != nil {
			p.changeState(protobuf.SyncMessage_PipelineStatus_FAILED)
			p.pipelineCancel()
		}
	}()

	for {
		select {
		case <-p.pipelineCtx.Done():
			return
		case resp, ok := <-p.dataCh:
			if !ok {
				return
			}
			var streamResponse cjson.StreamResponse
			if err := easyjson.Unmarshal(resp, &streamResponse); err != nil {
				log.Error().Err(err).Str("body", string(resp)).Msg("error unmarshalling stream response")
				p.tracker.addError()
				return
			}

			if !filterBrokenResponse(streamResponse) {
				p.tracker.addError()
				continue
			}

			p.recorder.AddRecord(p.battleid, streamResponse.Data)

			p.setMapType(streamResponse.Data.MapType, streamResponse.Data.GamePatch)
			if p.filterPaused(streamResponse.Data) {
				continue
			}
			if isStateChange := p.history.changePhase(streamResponse.Data.State); isStateChange {
				if msgByte, err := protobuf.ComposeStateChangeMessage(streamResponse.Data.State); err != nil {
					log.Fatal().Err(err).Msg("error composing state change message")
				} else {
					p.ws.DirectGroup("stream", msgByte)
				}
			}
			switch streamResponse.Data.State {
			case "ban":
				camps := extractTeamStruct(streamResponse.Data)
				p.monitorBanSide(camps)
				p.monitorBanList(camps)
				p.history.Clock = streamResponse.Data.StateTime
			case "pick":
				camps := extractTeamStruct(streamResponse.Data)
				p.resetBanName()
				p.monitorPicking(camps)
				p.doWhenPick(camps)
				p.history.Clock = streamResponse.Data.StateTime
			case "adjust":
				p.handleAdjust(streamResponse.Data)
				p.history.Clock = streamResponse.Data.StateTime
			case "loading":
			case "play":
				p.handlePlay(streamResponse.Data)
				p.history.Clock = streamResponse.Data.Gametime
			case "end":
				p.handleEndStream()
			}
		}
	}
}

/*
filterBrokenResponse filter internal gameState error, i.e, wrong battleid, wrong argument ...
that response with successful status.
*/
func filterBrokenResponse(data cjson.StreamResponse) bool {
	status := data.Code == 0 && data.Message == "success"
	if !status {
		log.Error().Str("scope", "filterBrokenResponse").Msg(data.Message)
	}
	return status
}

func (p *pipeline) setMapType(mapType int32, patch string) {
	if !p.history.MapType.isSet {
		p.history.MapType.MapType = mapType
		p.history.MapType.Patch = patch
		p.history.MapType.isSet = true
		if msgByte, err := protobuf.ComposeMapTypeMessage(mapType, patch); err != nil {
			log.Fatal().Err(err).Msg("error marshalling map type")
		} else {
			p.ws.DirectGroup("stream", msgByte)
		}
	}
}

func (p *pipeline) filterPaused(data cjson.StreamData) bool {
	isPaused := data.BanpickPaused || data.Paused

	if p.history.changePauseStatus(isPaused) {
		msgByte, err := protobuf.ComposePauseGameMessage(isPaused)
		if err != nil {
			log.Fatal().Err(err).Msg("error composing pause message")
		}
		p.ws.Broadcast(msgByte)
	}

	return isPaused
}

type CampArray = [2]cjson.Camp

func extractTeamStruct(item cjson.StreamData) CampArray {
	var camps CampArray

	if blueIndex := slices.IndexFunc(
		item.Camplist, func(i cjson.Camp) bool {
			return i.CampId == 1
		},
	); blueIndex < 0 {
		log.Fatal().Msg("blue camp not found")
	} else {
		camps[0] = item.Camplist[blueIndex]
	}

	if redIndex := slices.IndexFunc(
		item.Camplist, func(i cjson.Camp) bool {
			return i.CampId == 2
		},
	); redIndex < 0 {
		log.Fatal().Msg("red camp not found")
	} else {
		camps[1] = item.Camplist[redIndex]
	}

	return camps
}

func (p *pipeline) monitorBanSide(camps CampArray) {
	side := 0

	for i, campData := range camps {
		banIdx := slices.IndexFunc(
			campData.Players, func(x cjson.Player) bool {
				return x.Banning
			},
		)

		if banIdx >= 0 {
			side = i + 1
		}
	}

	if p.history.BanData.updateBanSide(side) {
		if msgByte, err := protobuf.ComposeBanSnapshot(p.history.BanData.toSnapshot()); err != nil {
			log.Fatal().Err(err).Msg("error composing ban snapshot")
		} else {
			p.ws.DirectGroup("stream", msgByte)
		}
	}
}

func (p *pipeline) monitorBanList(camps CampArray) {
	for i, campData := range camps {
		if p.history.BanData.updateBanList(i, campData.BanList) {
			if msgByte, err := protobuf.ComposeBanSnapshot(p.history.BanData.toSnapshot()); err != nil {
				log.Fatal().Err(err).Msg("error composing ban snapshot")
			} else {
				p.ws.DirectGroup("stream", msgByte)
			}
		}
	}
}

// resetBanName resets current ban name on pick phase, ensure ban turn increments on next phase
func (p *pipeline) resetBanName() {
	if p.history.BanData.updateBanSide(0) {
		if msgByte, err := protobuf.ComposeBanSnapshot(p.history.BanData.toSnapshot()); err != nil {
			log.Fatal().Err(err).Msg("error composing ban snapshot")
		} else {
			p.ws.DirectGroup("stream", msgByte)
		}
	}
}

/*func glowMapDecider(side int, currentLength int) int {
	if side == 1 {
		if currentLength < 1 {
			return 1
		} else if currentLength < 3 {
			return 3
		} else {
			return 6
		}
	}

	if side == 2 {
		if currentLength < 2 {
			return 2
		} else if currentLength == 2 {
			return 4
		} else if currentLength == 3 {
			return 5
		} else if currentLength == 4 {
			return 7
		}
	}

	return 0
}*/

func (p *pipeline) monitorPicking(camps CampArray) {
	predicate := func(item cjson.Player) bool {
		return item.Picking
	}

	bluePicks := core.Filter(camps[0].Players, predicate)
	redPicks := core.Filter(camps[1].Players, predicate)

	isPickLengthChanged := false

	switch {
	case len(bluePicks) == 0 && len(redPicks) == 0:
		isPickLengthChanged = p.history.PickData.updatePickLength(0, 0)
	case len(bluePicks) > 0:
		isPickLengthChanged = p.history.PickData.updatePickLength(1, len(bluePicks))
	case len(redPicks) > 0:
		isPickLengthChanged = p.history.PickData.updatePickLength(2, len(redPicks))
	}

	if isPickLengthChanged {
		if msgByte, err := protobuf.ComposePickSnapshot(
			p.history.PickData.TempPicks,
			int32(p.history.PickData.CurrentPickSide),
			int32(p.history.PickData.CurrentPickLength),
		); err != nil {
			log.Fatal().Err(err).Msg("error composing picking snapshot")
		} else {
			p.ws.DirectGroup("stream", msgByte)
		}
	}

	//var side int
	//var pickLength int
	//if len(bluePicks) == 0 && len(redPicks) == 0 {
	//	return
	//} else if len(bluePicks) > 0 {
	//	side = 1
	//	pickLength = core.Reduce(camps[0].Players, reducer, 0)
	//} else if len(redPicks) > 0 {
	//	side = 2
	//	pickLength = core.Reduce(camps[1].Players, reducer, 0)
	//}

	//fmt.Println("side", side, "pickLength", pickLength)
	//turn := glowMapDecider(side, pickLength)
}

//
//func (p *pipeline) doStartPick(camps CampArray) {
//	predicate := func(item cjson.Player) bool {
//		return item.Picking
//	}
//
//	bluePicks := core.Filter(camps[0].Players, predicate)
//	redPicks := core.Filter(camps[1].Players, predicate)
//
//	reducer := func(acc int, cur cjson.Player) int {
//		if cur.PickChamp != 0 {
//			acc++
//		}
//		return acc
//	}
//
//	var side int
//	var pickLength int
//	if len(bluePicks) == 0 && len(redPicks) == 0 {
//		return
//	} else if len(bluePicks) > 0 {
//		side = 1
//		pickLength = core.Reduce(camps[0].Players, reducer, 0)
//	} else if len(redPicks) > 0 {
//		side = 2
//		pickLength = core.Reduce(camps[1].Players, reducer, 0)
//	}
//	turn := glowMapDecider(side, pickLength)
//	isPickStart := p.history.PickData.setTurn(turn)
//	if isPickStart {
//		msgByte, err := protobuf.ComposeStartPickMessage(p.history.PickData.Turn)
//		if err != nil {
//			log.Fatal().Err(err).Msg("compose pick failed")
//		}
//		p.ws.DirectGroup("stream", msgByte)
//	}
//}
//

func (p *pipeline) doWhenPick(camps CampArray) {
	reducer := func(acc []int64, cur cjson.Player) []int64 {
		if cur.PickChamp != 0 {
			acc = append(acc, cur.PickChamp)
			return acc
		}
		return acc
	}

	incomingBluePicks := core.Reduce(camps[0].Players, reducer, []int64{})
	incomingRedPicks := core.Reduce(camps[1].Players, reducer, []int64{})

	if p.history.PickData.setTempPicks(incomingBluePicks, incomingRedPicks) {
		msgByte, err := protobuf.ComposePickSnapshot(
			p.history.PickData.TempPicks,
			int32(p.history.PickData.CurrentPickSide),
			int32(p.history.PickData.CurrentPickLength),
		)
		if err != nil {
			log.Fatal().Err(err).Msg("compose pick failed")
		}
		p.ws.DirectGroup("stream", msgByte)
	}
}

func (p *pipeline) handleAdjust(data cjson.StreamData) {
	reducer := func(acc map[string]int64, cur cjson.Player) map[string]int64 {
		acc[cur.Name] = cur.PickChamp
		return acc
	}

	camps := extractTeamStruct(data)

	for i, campData := range camps {
		isChange := false
		playersPicks := core.Reduce(campData.Players, reducer, map[string]int64{})
		for key, val := range playersPicks {
			if p.history.changePicksByName(key, val) {
				isChange = true
			}
		}
		if isChange {
			msgByte, err := protobuf.ComposePickByNameChange(playersPicks, i+1)
			if err != nil {
				log.Fatal().Err(err).Msg("compose pick failed")
			}
			p.ws.DirectGroup("stream", msgByte)
		}
	}
}

func (p *pipeline) handlePlay(data cjson.StreamData) {
	camps := extractTeamStruct(data)
	p.monitorRune(camps)
	p.monitorCampData(camps)
	p.monitorTortoise(data)
	p.monitorLord(data)
	p.monitorKillSignal(data)
	p.monitorChamp(camps)
}

func (p *pipeline) monitorChamp(camps CampArray) {
	for _, campData := range camps {
		for _, player := range campData.Players {
			if _, ok := p.history.PicksByName[player.Name]; !ok {
				fmt.Println(player.Name, "not found in pick by name")
				p.history.changePicksByName(player.Name, player.PickChamp)
			}
		}
	}
}

func (p *pipeline) monitorRune(camps CampArray) {
	for _, campData := range camps {
		for _, player := range campData.Players {
			runes := map[string]int{
				"main":    player.RuneId,
				"first":   player.RuneMap.First,
				"second":  player.RuneMap.Second,
				"third":   player.RuneMap.Third,
				"skillid": player.SkillId,
			}
			if p.history.changeRunes(player.Name, runes) {
				msgByte, err := protobuf.ComposeRuneChange(player.Name, runes)
				if err != nil {
					log.Fatal().Err(err).Msg("compose rune failed")
				}
				p.ws.DirectGroup("stream", msgByte)
			}
		}
	}
}

func (p *pipeline) monitorCampData(camps CampArray) {
	for i := range 2 {
		changes := p.history.TeamData[i].updateTeamValue(camps[i])
		for _, val := range changes {
			switch val {
			case "money":
				msgByte, err := protobuf.ComposeTeamDataChange(i+1, "money", camps[i].Money)
				if err != nil {
					log.Fatal().Err(err).Msg("compose team data failed")
				}
				p.ws.DirectGroup("stream", msgByte)
			case "tower":
				msgByte, err := protobuf.ComposeTeamDataChange(i+1, "tower", camps[i].Tower)
				if err != nil {
					log.Fatal().Err(err).Msg("compose team data failed")
				}
				p.ws.DirectGroup("stream", msgByte)
			case "lord":
				msgByte, err := protobuf.ComposeTeamDataChange(i+1, "lord", camps[i].Lord)
				if err != nil {
					log.Fatal().Err(err).Msg("compose team data failed")
				}
				p.ws.DirectGroup("stream", msgByte)
			case "tortoise":
				msgByte, err := protobuf.ComposeTeamDataChange(i+1, "tortoise", camps[i].Tortoise)
				if err != nil {
					log.Fatal().Err(err).Msg("compose team data failed")
				}
				p.ws.DirectGroup("stream", msgByte)
			case "score":
				msgByte, err := protobuf.ComposeTeamDataChange(i+1, "score", camps[i].Score)
				if err != nil {
					log.Fatal().Err(err).Msg("compose team data failed")
				}
				p.ws.DirectGroup("stream", msgByte)
			}
		}
		p.monitorPlayer(camps[i].Players)
	}
}

func (p *pipeline) monitorPlayer(data []cjson.Player) {
	for _, player := range data {
		if state, ok := p.history.Players[player.Name]; ok {
			playerChanges := state.updataValues(player)

			for _, change := range playerChanges {
				var msgByte []byte
				var err error
				if slices.Contains(incrementalNumericFields, change.updateType) {
					msgByte, err = protobuf.ComposePlayerUpdateInt(
						player.Name,
						change.intValue,
						change.updateType,
					)
				} else {
					switch change.updateType {
					case protobuf.GameUpdateMessage_PlayerUpdate_GOLD:
						msgByte, err = protobuf.ComposePlayerUpdateGold(player.Name, state.GoldMap.toProto())
					case protobuf.GameUpdateMessage_PlayerUpdate_ITEMS:
						msgByte, err = protobuf.ComposePlayerUpdateItems(player.Name, convertItemToProto(state.Items))
					}
				}
				if err != nil {
					log.Fatal().Err(err).Msg("compose update failed")
				}
				p.ws.DirectGroup("stream", msgByte)
			}
		} else {
			p.history.Players[player.Name] = &playerData{
				GoldMap:  convertGoldmap(player.GoldMap, player.Gold),
				DmgDealt: player.DmgDealt,
				DmgTaken: player.DmgTaken,
				Items:    player.Items,
				Kill:     player.Kill,
				Death:    player.Dead,
				Assist:   player.Assist,
			}
		}
	}
}

func (p *pipeline) autoTurnoffSidePanel(side string) {
	time.Sleep(3000 * time.Millisecond)
	if side == "side" {
		msgByte, err := protobuf.ComposeSidePanelMessage(protobuf.ControlMessage_ChangeSidePanel_HIDE)
		if err != nil {
			log.Fatal().Err(err).Msg("compose hide side panel failed")
		}
		p.ws.Broadcast(msgByte)
	} else {
		msgByte, err := protobuf.ComposeBottomPanelMessage(protobuf.ControlMessage_ChangeBottomPanel_HIDE)
		if err != nil {
			log.Fatal().Err(err).Msg("compose lord failed")
		}
		p.ws.Broadcast(msgByte)
	}
}

func (p *pipeline) monitorTortoise(data cjson.StreamData) {
	if isChange := p.history.updateTortoiseTimer(data.TortoiseLeftTime); isChange {
		bossPanelPosition := config.GetConfig().BossSpawnPanelPosition
		if bossPanelPosition == "side" {
			msgByte, err := protobuf.ComposeSidePanelMessage(protobuf.ControlMessage_ChangeSidePanel_TORTOISE_SPAWN)
			if err != nil {
				log.Fatal().Err(err).Msg("compose tortoise failed")
			}
			p.ws.Broadcast(msgByte)
		} else {
			msgByte, err := protobuf.ComposeBottomPanelMessage(protobuf.ControlMessage_ChangeBottomPanel_TORTOISE_SPAWN)
			if err != nil {
				log.Fatal().Err(err).Msg("compose tortoise failed")
			}
			p.ws.Broadcast(msgByte)
		}
		go p.autoTurnoffSidePanel(bossPanelPosition)
	}
}

func (p *pipeline) monitorLord(data cjson.StreamData) {
	if isChange := p.history.updateLordTimer(data.LordLeftTime); isChange {
		bossPanelPosition := config.GetConfig().BossSpawnPanelPosition
		if bossPanelPosition == "side" {
			msgByte, err := protobuf.ComposeSidePanelMessage(protobuf.ControlMessage_ChangeSidePanel_LORD_SPAWN)
			if err != nil {
				log.Fatal().Err(err).Msg("compose lord failed")
			}
			p.ws.Broadcast(msgByte)
		} else {
			msgByte, err := protobuf.ComposeBottomPanelMessage(protobuf.ControlMessage_ChangeBottomPanel_LORD_SPAWN)
			if err != nil {
				log.Fatal().Err(err).Msg("compose lord failed")
			}
			p.ws.Broadcast(msgByte)
		}
		go p.autoTurnoffSidePanel(bossPanelPosition)
	}
}

func (p *pipeline) monitorKillSignal(data cjson.StreamData) {
	if ok, bossType, killerName, isSteal, side := p.history.updateKillEvent(data); ok {
		switch bossType {
		case "tortoise":
			p.dispatchKillTortoise(killerName, isSteal, side)
		case "lord":
			p.dispatchKillLord(killerName, isSteal, side)
		}
	}
}

func (p *pipeline) dispatchKillTortoise(name string, steal bool, side int) {
	bossPanelPosition := config.GetConfig().BossKillPanelPosition
	if bossPanelPosition == "side" {
		msgOne, err := protobuf.ComposeSidePanelMessage(protobuf.ControlMessage_ChangeSidePanel_TORTOISE_KILL)
		if err != nil {
			log.Fatal().Err(err).Msg("compose tortoise failed")
		}
		p.ws.Broadcast(msgOne)
	} else {
		msgByte, err := protobuf.ComposeBottomPanelMessage(protobuf.ControlMessage_ChangeBottomPanel_TORTOISE_KILL)
		if err != nil {
			log.Fatal().Err(err).Msg("compose tortoise failed")
		}
		p.ws.Broadcast(msgByte)
	}
	msgByte, err := protobuf.ComposeKillBossMessage(name, steal, side)
	if err != nil {
		log.Fatal().Err(err).Msg("compose tortoise failed")
	}
	p.ws.DirectGroup("stream", msgByte)

	go p.autoTurnoffSidePanel(bossPanelPosition)
}

func (p *pipeline) dispatchKillLord(name string, steal bool, side int) {
	bossPanelPosition := config.GetConfig().BossKillPanelPosition
	if bossPanelPosition == "side" {
		msgByte, err := protobuf.ComposeSidePanelMessage(protobuf.ControlMessage_ChangeSidePanel_LORD_KILL)
		if err != nil {
			log.Fatal().Err(err).Msg("compose lord failed")
		}
		p.ws.Broadcast(msgByte)
	} else {
		msgByte, err := protobuf.ComposeBottomPanelMessage(protobuf.ControlMessage_ChangeBottomPanel_LORD_KILL)
		if err != nil {
			log.Fatal().Err(err).Msg("compose lord failed")
		}
		p.ws.Broadcast(msgByte)
	}
	msgByte, err := protobuf.ComposeKillBossMessage(name, steal, side)
	if err != nil {
		log.Fatal().Err(err).Msg("compose lord failed")
	}
	p.ws.DirectGroup("stream", msgByte)

	go p.autoTurnoffSidePanel(bossPanelPosition)
}

func (p *pipeline) handleEndStream() {
	p.cleanUp()
	resp, err := fetchEndData(p.battleid)

	if err != nil {
		log.Fatal().Err(err).Msg("error fetching end data")
	}

	var streamResponse cjson.PostResponse
	if err := easyjson.Unmarshal(resp, &streamResponse); err != nil {
		log.Fatal().Err(err).Str("body", string(resp)).Msg("error unmarshalling stream response")
		return
	}

	p.processPostGame(streamResponse.Data)
	p.queueBattleId()
}

func (p *pipeline) processPostGame(data cjson.PostData) {
	p.history.PostGame.Win = data.Win

	for i, campData := range data.Camps {
		p.history.TeamData[i].BlueBuff = campData.BlueBuff
		p.history.TeamData[i].RedBuff = campData.RedBuff
		p.history.TeamData[i].IsWin = campData.Campid == data.Win

		msgs := [3][]byte{}
		var err error
		msgs[0], err = protobuf.ComposeTeamDataChange(i+1, "blueBuff", campData.BlueBuff)
		msgs[1], err = protobuf.ComposeTeamDataChange(i+1, "redBuff", campData.RedBuff)
		if err != nil {
			log.Fatal().Err(err).Msg("compose team data failed")
		}

		for _, msg := range msgs {
			p.ws.DirectGroup("stream", msg)
		}
	}

	for _, player := range data.Players {
		if player.Mvp && player.CampId == data.Win {
			p.history.PostGame.Mvp = player.Name
		}
		p.updateBestOf(player)
	}

	p.history.Clock = data.GameTime

	if msgByte, err := protobuf.ComposeGameTimeMessage(data.GameTime); err != nil {
		log.Fatal().Err(err).Msg("compose game time failed")
	} else {
		p.ws.DirectGroup("stream", msgByte)
	}

	if msgByte, err := protobuf.ComposeUpdateBestOfMessage(p.extractBestOf()); err != nil {
		log.Fatal().Err(err).Msg("compose update best of failed")
	} else {
		p.ws.Broadcast(msgByte)
	}

	joinedBans := slices.Concat(data.Camps[0].BanList, data.Camps[1].BanList)
	joinedPicks := slices.Concat(data.Camps[0].PickList, data.Camps[1].PickList)

	if err := p.db.UpdateBanNumber(joinedBans); err != nil {
		log.Fatal().Err(err).Msg("update bans failed")
	}

	if err := p.db.UpdatePickNumber(joinedPicks); err != nil {
		log.Fatal().Err(err).Msg("update picks failed")
	}

	if err := p.db.UpdateWinNumber(data.Camps[data.Win-1].PickList); err != nil {
		log.Fatal().Err(err).Msg("compose wins failed")
	}

	if updateResult, err := p.db.UpdateMatchHistoryDetails(data.Win, p.battleid, data.GameTime); err != nil {
		log.Fatal().Err(err).Msg("update match history after game failed")
	} else {
		if msgByte, err := protobuf.ComposeWinSeriesMessage(updateResult); err != nil {
			log.Fatal().Err(err).Msg("compose wins failed")
		} else {
			p.ws.Broadcast(msgByte)
		}
	}
}

func (p *pipeline) queueBattleId() {
	if err := p.db.QueueBattleId(p.battleid); err != nil {
		log.Error().Err(err).Msg("queue battle id failed")
		return
	}
}

func (p *pipeline) updateBestOf(data cjson.PostPlayer) {
	if data.DmgDealt > p.history.bestOf[protobuf.GameUpdateMessage_Bestof_DEALT].value {
		p.history.bestOf[protobuf.GameUpdateMessage_Bestof_DEALT] = bestOfValue{
			name:  data.Name,
			value: data.DmgDealt,
		}
	}
	if data.DmgTaken > p.history.bestOf[protobuf.GameUpdateMessage_Bestof_TAKEN].value {
		p.history.bestOf[protobuf.GameUpdateMessage_Bestof_TAKEN] = bestOfValue{
			name:  data.Name,
			value: data.DmgTaken,
		}
	}
	if data.DmgPerMin > p.history.bestOf[protobuf.GameUpdateMessage_Bestof_DEALT_MIN].value {
		p.history.bestOf[protobuf.GameUpdateMessage_Bestof_DEALT_MIN] = bestOfValue{
			name:  data.Name,
			value: data.DmgPerMin,
		}
	}
	if data.DamageEffect > p.history.bestOf[protobuf.GameUpdateMessage_Bestof_CONVERSION].value {
		p.history.bestOf[protobuf.GameUpdateMessage_Bestof_CONVERSION] = bestOfValue{
			name:  data.Name,
			value: data.DamageEffect,
		}
	}
	if data.Kill > p.history.bestOf[protobuf.GameUpdateMessage_Bestof_KILL].value {
		p.history.bestOf[protobuf.GameUpdateMessage_Bestof_KILL] = bestOfValue{
			name:  data.Name,
			value: data.Kill,
		}
	}
	if data.MoneyPerMin > p.history.bestOf[protobuf.GameUpdateMessage_Bestof_MONEY].value {
		p.history.bestOf[protobuf.GameUpdateMessage_Bestof_MONEY] = bestOfValue{
			name:  data.Name,
			value: data.MoneyPerMin,
		}
	}
	if (data.CrowdControl / 1000) > p.history.bestOf[protobuf.GameUpdateMessage_Bestof_CC].value {
		p.history.bestOf[protobuf.GameUpdateMessage_Bestof_CC] = bestOfValue{
			name:  data.Name,
			value: data.CrowdControl / 1000,
		}
	}
}

func (p *pipeline) extractBestOf() []*protobuf.GameUpdateMessage_Bestof {
	bestOfs := make([]*protobuf.GameUpdateMessage_Bestof, 0)

	for key, val := range p.history.bestOf {
		bestOfs = append(bestOfs, protobuf.ComposeBestOf(key, val.name, val.value))
	}

	return bestOfs
}
