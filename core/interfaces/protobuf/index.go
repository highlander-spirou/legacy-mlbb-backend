package protobuf

func IsValidPageEnum(value int) bool {
	_, ok := ControlMessage_ChangePage_PageEnum_name[int32(value)]
	return ok
}

func IsValidBottomPanelEnum(value int) bool {
	_, ok := ControlMessage_ChangeBottomPanel_PanelEnum_name[int32(value)]
	return ok
}

func IsValidSidePanelEnum(value int) bool {
	_, ok := ControlMessage_ChangeSidePanel_PanelEnum_name[int32(value)]
	return ok
}

func IsValidMatchupEnum(value int) bool {
	_, ok := ControlMessage_ChangeMatchupPanel_PanelEnum_name[int32(value)]
	return ok
}

func IsValidBestOfEnum(value int32) bool {
	_, ok := GameUpdateMessage_Bestof_Enum_name[value]
	return ok
}

var TeamDataChangeEnumMap = map[string]GameUpdateMessage_TeamDataChange_DataField{
	"money":    GameUpdateMessage_TeamDataChange_MONEY,
	"tower":    GameUpdateMessage_TeamDataChange_TOWER,
	"lord":     GameUpdateMessage_TeamDataChange_LORD,
	"tortoise": GameUpdateMessage_TeamDataChange_TORTOISE,
	"score":    GameUpdateMessage_TeamDataChange_SCORE,
	"blueBuff": GameUpdateMessage_TeamDataChange_BLUE_BUFF,
	"redBuff":  GameUpdateMessage_TeamDataChange_RED_BUFF,
	"isWin":    GameUpdateMessage_TeamDataChange_IS_WIN,
}
