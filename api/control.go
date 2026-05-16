package api

import (
	"context"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/mailru/easyjson"
	"github.com/rs/zerolog/log"

	"mlbb_backend/core/config"
	"mlbb_backend/core/dto/cjson"
	"mlbb_backend/core/dto/protobuf"
	"mlbb_backend/core/request"
)

type controlRouter struct {
	deps *deps
}

func loadControlRouter(deps *deps) http.Handler {
	control := &controlRouter{deps: deps}

	// TODO: separates actual control to data
	mux := http.NewServeMux()
	mux.HandleFunc("POST /create-series", control.createSeries)
	mux.HandleFunc("DELETE /delete-series", control.deleteSeries)

	mux.HandleFunc("POST /create-match", control.createMatch)

	mux.HandleFunc("POST /create-pipeline", control.createPipeline)
	mux.HandleFunc("GET /start-match", control.startMatch)
	/*
		mux.HandleFunc("DELETE /delete-match", control.deleteMatch)
		mux.HandleFunc("GET /interrupt-pipeline", control.interuptPipelines)
		mux.HandleFunc("GET /rerun-pipeline", control.rerunPipeline)
		mux.HandleFunc("DELETE /delete-pipeline", control.deletePipeline)

		mux.HandleFunc("POST /save-lineup", control.saveLineUp)
		mux.HandleFunc("GET /get-all-lineups", control.getAllLineUps)
		mux.HandleFunc("GET /get-team-names", control.getTeamNames)

		mux.HandleFunc("POST /change-page", control.changePage)
		mux.HandleFunc("POST /change-bottom-panel", control.changeBottomPanel)
		mux.HandleFunc("POST /change-side-panel", control.changeSidePanel)
		mux.HandleFunc("POST /change-combat-dmg", control.changeCombatDmg)
		mux.HandleFunc("POST /change-show-banpick", control.changeShowBanpick)
		mux.HandleFunc("POST /change-last-pick", control.changeLastPick)
		mux.HandleFunc("POST /change-last-pick-id", control.changeLastPickId)

		mux.HandleFunc("POST /select-bestof", control.selectBestOf)

		mux.HandleFunc("POST /update-position", control.updatePosition)

		mux.HandleFunc("GET /get-banpick-stat/{id}", control.getBanPickStat)
		mux.HandleFunc("POST /change-matchup-panel", control.changeMatchupPanel)
		mux.HandleFunc("GET /get-last-pick", control.getLastPick)*/

	return mux
}

func (c *controlRouter) createSeries(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	var dto cjson.CreateSeriesDTO
	if err := easyjson.UnmarshalFromReader(r.Body, &dto); err != nil {
		log.Error().Err(err).Msg("failed to unmarshal request body")
		writeJson(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := validator.New().Struct(dto); err != nil {
		writeJson(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := c.deps.db.CreateSeries(dto.Id, dto.Total); err != nil {
		log.Error().Err(err).Msg("failed to create series")
		writeJson(w, http.StatusBadRequest, err.Error())
		return
	}

	if msgByte, err := protobuf.ComposeSeriesName(dto.Id, dto.Total); err != nil {
		log.Error().Err(err).Msg("failed to compose series")
		writeJson(w, http.StatusInternalServerError, err.Error())
	} else {
		c.deps.ws.Broadcast(msgByte)
	}
}

func (c *controlRouter) deleteSeries(w http.ResponseWriter, r *http.Request) {
	if err := c.deps.db.DeleteSeries(); err != nil {
		log.Error().Err(err).Msg("failed to delete series")
		writeJson(w, http.StatusInternalServerError, err.Error())
		return
	}
	if msgByte, err := protobuf.ComposeSeriesName("", 0); err != nil {
		log.Error().Err(err).Msg("failed to compose series")
		writeJson(w, http.StatusInternalServerError, err.Error())
	} else {
		c.deps.ws.Broadcast(msgByte)
	}

	writeJson(w, http.StatusNoContent, "deleted series")
}

func (c *controlRouter) createMatch(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	var dto cjson.CreateMatchDTO
	if err := easyjson.UnmarshalFromReader(r.Body, &dto); err != nil {
		log.Error().Err(err).Msg("failed to unmarshal request body")
		writeJson(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := validator.New().Struct(dto); err != nil {
		writeJson(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := c.deps.db.CreateMatch(dto.GameOrder, dto.LeftId, dto.RightId, dto.Lineups); err != nil {
		log.Error().Err(err).Msg("failed to create match")
		writeJson(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJson(w, http.StatusCreated, "created match")
}

func (c *controlRouter) createPipeline(w http.ResponseWriter, r *http.Request) {
	if err := c.deps.pipeline.NewPipeline(); err != nil {
		log.Error().Err(err).Msg("failed to create pipeline")
		writeJson(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJson(w, http.StatusCreated, "created pipeline")
}

func getBattleList() (cjson.BattleIdList, error) {
	client := request.GetInstance()
	cfg := config.GetConfig()
	var data cjson.BattleIdList
	resp, err := client.Get(
		cfg.GameServerUrl+"/battlelist/judge", map[string]string{"judgeid": cfg.JudgeId}, context.Background(),
	)
	if err != nil {
		log.Error().Err(err).Msg("failed to get battlelist")
		return data, err
	}

	defer resp.Body.Close()

	if err := easyjson.UnmarshalFromReader(resp.Body, &data); err != nil {
		log.Error().Err(err).Msg("failed to get battlelist")
		return data, err
	}

	return data, nil
}

func (c *controlRouter) startMatch(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	var battleid string

	battleid = r.URL.Query().Get("battleid")

	// Get the battleid from the latest game
	if battleid == "" {
		battleidList, err := getBattleList()
		if err != nil {
			log.Error().Err(err).Msg("failed to get battle list")
			writeJson(w, http.StatusInternalServerError, err.Error())
			return
		}
		battleid = battleidList.Result[0].Battleid
	}

	if err := c.deps.pipeline.StartPipeline(battleid); err != nil {
		log.Error().Err(err).Msg("failed to start match")
		writeJson(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJson(w, http.StatusOK, "started match")
}

/*
func (c *controlRouter) deleteMatch(w http.ResponseWriter, r *http.Request) {
	if err := db.GetDb().DeleteMatch(); err != nil {
		writeJson(w, http.StatusBadRequest, err.Error())
		return
	}
}




func (c *controlRouter) interuptPipelines(w http.ResponseWriter, r *http.Request) {
	if err := c.deps.pipeline.InteruptPipeline(); err != nil {
		log.Error().Err(err).Msg("failed to interupt pipelines")
		writeJson(w, http.StatusInternalServerError, err.Error())
		return
	}
}

func (c *controlRouter) rerunPipeline(w http.ResponseWriter, r *http.Request) {
	if err := c.deps.pipeline.ReRun(); err != nil {
		log.Error().Err(err).Msg("failed to start match")
		writeJson(w, http.StatusInternalServerError, err.Error())
		return
	}
}

func (c *controlRouter) deletePipeline(w http.ResponseWriter, r *http.Request) {
	if err := c.deps.pipeline.DeletePipeline(); err != nil {
		log.Error().Err(err).Msg("failed to delete match")
		writeJson(w, http.StatusInternalServerError, err.Error())
		return
	}
}



func (c *controlRouter) saveLineUp(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	var data cjson.CreateLineupDTO

	if err := easyjson.UnmarshalFromReader(r.Body, &data); err != nil {
		log.Error().Err(err).Msg("failed to unmarshal request body")
		writeJson(w, http.StatusBadRequest, err.Error())
		return
	}

	lineup, err := easyjson.Marshal(data.Lineup)
	if err != nil {
		log.Error().Err(err).Msg("failed to marshal lineup to string")
		writeJson(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := db.GetDb().CreateLineup(data.Id, data.Team, string(lineup)); err != nil {
		log.Error().Err(err).Msg("failed to save lineup")
		writeJson(w, http.StatusBadRequest, err.Error())
		return
	}

	// TODO: change to server dispatch

	writeJson(w, http.StatusCreated, "saved lineup")
}

func (c *controlRouter) getAllLineUps(w http.ResponseWriter, r *http.Request) {
	data, err := db.GetDb().GetAllLineups()
	if err != nil {
		log.Error().Err(err).Msg("failed to get lineups")
		writeJson(w, http.StatusInternalServerError, err.Error())
		return
	}

	if _, _, err = easyjson.MarshalToHTTPResponseWriter(data, w); err != nil {
		log.Error().Err(err).Msg("failed to marshal lineups")
		writeJson(w, http.StatusInternalServerError, err.Error())
		return
	}
}

func (c *controlRouter) getTeamNames(w http.ResponseWriter, r *http.Request) {
	data, err := db.GetDb().GetAllTeamInfos()
	if err != nil {
		log.Error().Err(err).Msg("failed to get team names")
		writeJson(w, http.StatusInternalServerError, err.Error())
		return
	}

	if err := json.NewEncoder(w).Encode(data); err != nil {
		writeJson(w, http.StatusInternalServerError, err.Error())
		return
	}
}

func (c *controlRouter) changePage(w http.ResponseWriter, r *http.Request) {
	sPage := r.URL.Query().Get("page")
	if sPage == "" {
		log.Error().Msg("sPage is empty")
		writeJson(w, http.StatusBadRequest, "sPage is empty")
		return
	}

	page, err := strconv.Atoi(sPage)
	if err != nil {
		log.Error().Err(err).Msg("failed to convert sPage to int")
		writeJson(w, http.StatusBadRequest, "sPage is empty")
		return
	}

	if !protobuf.IsValidPageEnum(page) {
		log.Error().Msg("invalid page enum")
		writeJson(w, http.StatusBadRequest, "invalid page enum")
		return
	}

	if err := db.GetDb().UpdatePageState(page); err != nil {
		log.Error().Err(err).Msg("Failed to update page state")
		writeJson(w, http.StatusBadRequest, err.Error())
		return
	}

	msgByte, err := protobuf.ComposePageMessage(page)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to marshal change page")
	}

	c.deps.ws.Broadcast(msgByte)
}

func (c *controlRouter) changeBottomPanel(w http.ResponseWriter, r *http.Request) {
	sId := r.URL.Query().Get("id")
	if sId == "" {
		log.Error().Msg("sId is empty")
		writeJson(w, http.StatusBadRequest, "sId is empty")
		return
	}

	id, err := strconv.Atoi(sId)
	if err != nil {
		log.Error().Err(err).Msg("failed to convert sPage to int")
		writeJson(w, http.StatusBadRequest, "sPage is empty")
		return
	}

	if !protobuf.IsValidBottomPanelEnum(id) {
		log.Error().Msg("invalid bottom panel enum")
		writeJson(w, http.StatusBadRequest, "invalid bottom panel enum")
		return
	}

	if err := db.GetDb().UpdateBottomPanelState(id); err != nil {
		log.Error().Err(err).Msg("Failed to update bottom panel state")
		writeJson(w, http.StatusBadRequest, err.Error())
		return
	}

	msgByte, err := protobuf.ComposeBottomPanelMessage(protobuf.ControlMessage_ChangeBottomPanel_PanelEnum(id))
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to marshal change bottom panel")
	}

	c.deps.ws.Broadcast(msgByte)
}

func (c *controlRouter) changeSidePanel(w http.ResponseWriter, r *http.Request) {
	sId := r.URL.Query().Get("id")
	if sId == "" {
		log.Error().Msg("sId is empty")
		writeJson(w, http.StatusBadRequest, "sId is empty")
		return
	}

	id, err := strconv.Atoi(sId)
	if err != nil {
		log.Error().Err(err).Msg("failed to convert sPage to int")
		writeJson(w, http.StatusBadRequest, "sPage is empty")
		return
	}

	if !protobuf.IsValidSidePanelEnum(id) {
		log.Error().Msg("invalid side panel enum")
		writeJson(w, http.StatusBadRequest, "invalid side panel enum")
		return
	}

	if err := db.GetDb().UpdateSidePanelState(id); err != nil {
		log.Error().Err(err).Msg("Failed to update side panel state")
		writeJson(w, http.StatusBadRequest, err.Error())
		return
	}

	msgByte, err := protobuf.ComposeSidePanelMessage(protobuf.ControlMessage_ChangeSidePanel_PanelEnum(id))
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to marshal change side panel")
	}

	c.deps.ws.Broadcast(msgByte)
}

func (c *controlRouter) getBanPickStat(w http.ResponseWriter, r *http.Request) {
	sId := r.PathValue("id")
	champId, err := strconv.Atoi(sId)
	if err != nil {
		log.Error().Err(err).Msg("failed to convert sId to int")
		writeJson(w, http.StatusBadRequest, "failed to convert sId to int")
		return
	}
	data, err := db.GetDb().QueryBanPickStat(champId)
	if err != nil {
		log.Error().Err(err).Msg("failed to query ban pick stat")
		writeJson(w, http.StatusBadRequest, "failed to query ban pick stat")
		return
	}

	_, _, err = easyjson.MarshalToHTTPResponseWriter(data, w)
}

func (c *controlRouter) changeMatchupPanel(w http.ResponseWriter, r *http.Request) {
	sId := r.URL.Query().Get("id")
	if sId == "" {
		log.Error().Msg("sId is empty")
		writeJson(w, http.StatusBadRequest, "sId is empty")
		return
	}

	id, err := strconv.Atoi(sId)
	if err != nil {
		log.Error().Err(err).Msg("failed to convert sId to int")
		writeJson(w, http.StatusBadRequest, "sId is empty")
		return
	}

	if !protobuf.IsValidMatchupEnum(id) {
		log.Error().Msg("invalid matchup enum")
		writeJson(w, http.StatusBadRequest, "invalid matchup enum")
		return
	}

	if err := db.GetDb().UpdateMatchupPanelState(id); err != nil {
		log.Error().Err(err).Msg("Failed to update matchup panel state")
		writeJson(w, http.StatusBadRequest, err.Error())
		return
	}

	msgByte, err := protobuf.ComposeChangeMatchupPanel(id)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to marshal change matchup panel")
	}

	c.deps.ws.Broadcast(msgByte)
}

func (c *controlRouter) getLastPick(w http.ResponseWriter, r *http.Request) {

	battleid, _ := db.GetDb().GetLastpickId()

	if battleid == "" {
		battleidList, err := getBattleList()
		if err != nil {
			log.Error().Err(err).Msg("failed to get battle list")
			writeJson(w, http.StatusInternalServerError, err.Error())
			return
		}
		battleid = battleidList.Result[1].Battleid
	}

	url := config.GetConfig().GameServerUrl + "/postdata"
	client := request.GetInstance()

	resp, err := client.Get(
		url, map[string]string{
			"battleid": battleid,
		},
		context.Background(),
	)

	if err != nil {
		writeJson(w, http.StatusBadRequest, "failed to get postgame")
		return
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		writeJson(w, http.StatusBadRequest, "failed to read body")
		return
	}

	var data cjson.PostResponse
	if err = easyjson.Unmarshal(body, &data); err != nil {
		writeJson(w, http.StatusBadRequest, "failed to unmarshal body")
		return
	}
	blueTeamIndex := slices.IndexFunc(
		data.Data.Camps, func(camp cjson.PostCamp) bool {
			return camp.Campid == 1
		},
	)

	redTeamIndex := slices.IndexFunc(
		data.Data.Camps, func(camp cjson.PostCamp) bool {
			return camp.Campid == 2
		},
	)

	if blueTeamIndex < 0 || redTeamIndex < 0 {
		writeJson(w, http.StatusBadRequest, "failed to get blue team or red team index")
		return
	}

	if err := json.NewEncoder(w).Encode(
		map[int][]int{
			1: data.Data.Camps[blueTeamIndex].PickList,
			2: data.Data.Camps[redTeamIndex].PickList,
		},
	); err != nil {
		log.Error().Err(err).Msg("Cannot marshal post game data")
		writeJson(w, http.StatusBadRequest, "Cannot marshal post game data")
		return
	}
}

func (c *controlRouter) changeLastPick(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	var dto cjson.ChangeLastPickDTO
	if err := easyjson.UnmarshalFromReader(r.Body, &dto); err != nil {
		log.Error().Err(err).Msg("failed to unmarshal request body")
		writeJson(w, http.StatusBadRequest, err.Error())
		return
	}

	err := db.GetDb().UpdateLastPick(dto.State, dto.Swap)
	if err != nil {
		writeJson(w, http.StatusBadRequest, err.Error())
		return
	}

	msgByte, err := protobuf.ComposeLastPickMessage(dto.State, dto.Swap)
	if err != nil {
		writeJson(w, http.StatusBadRequest, err.Error())
		return
	}
	c.deps.ws.Broadcast(msgByte)
}

func (c *controlRouter) changeLastPickId(w http.ResponseWriter, r *http.Request) {
	battleid := r.URL.Query().Get("battleid")
	if err := db.GetDb().UpdateLastPickId(battleid); err != nil {
		writeJson(w, http.StatusBadRequest, err.Error())
		return
	}
}

func (c *controlRouter) updatePosition(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	names := make([]string, 0, 10)

	if err := json.NewDecoder(r.Body).Decode(&names); err != nil {
		writeJson(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := db.GetDb().UpdatePosition(names); err != nil {
		writeJson(w, http.StatusBadRequest, err.Error())
		return
	}

	msgByte, err := protobuf.ComposePositionMessage(names)
	if err != nil {
		writeJson(w, http.StatusBadRequest, err.Error())
		return
	}

	c.deps.ws.Broadcast(msgByte)
}

func (c *controlRouter) changeShowBanpick(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	payload := struct {
		Show bool `json:"show"`
	}{}

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeJson(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := db.GetDb().UpdateShowBanPick(payload.Show); err != nil {
		log.Error().Err(err).Msg("Failed to update show banpick")
		writeJson(w, http.StatusBadRequest, err.Error())
		return
	}

	msgByte, err := protobuf.ComposeShowBanpickPageMessage(payload.Show)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to marshal change show banpick")
	}

	c.deps.ws.Broadcast(msgByte)
}

func (c *controlRouter) selectBestOf(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	ids := make([]int32, 0, 4)

	if err := json.NewDecoder(r.Body).Decode(&ids); err != nil {
		writeJson(w, http.StatusBadRequest, err.Error())
		return
	}

	for _, id := range ids {
		if !protobuf.IsValidBestOfEnum(id) {
			writeJson(w, http.StatusBadRequest, "invalid enum")
			return
		}
	}

	if err := db.GetDb().UpdateBestOf(ids); err != nil {
		writeJson(w, http.StatusBadRequest, err.Error())
		return
	}

	if msgByte, err := protobuf.ComposeSelectBestOfMessage(ids); err != nil {
		writeJson(w, http.StatusBadRequest, err.Error())
		return
	} else {
		c.deps.ws.Broadcast(msgByte)
	}
}

func (c *controlRouter) changeCombatDmg(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	payload := struct {
		Show bool `json:"show"`
	}{}

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeJson(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := db.GetDb().UpdateCombatDmg(payload.Show); err != nil {
		log.Error().Err(err).Msg("Failed to update combat dmg")
		writeJson(w, http.StatusBadRequest, err.Error())
		return
	}

	if msgByte, err := protobuf.ComposeCombatDmgMessage(payload.Show); err != nil {
		writeJson(w, http.StatusBadRequest, err.Error())
		return
	} else {
		c.deps.ws.Broadcast(msgByte)
	}
}*/
