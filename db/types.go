package database

type GameMap struct {
	CLOSE_ON_EMPTY_FLAG  bool   `bson:"CLOSE_ON_EMPTY_FLAG"`
	DESC_MSG_ID          int    `bson:"DESC_MSG_ID"`
	FRIENDLY_NAME_MSG_ID int    `bson:"FRIENDLY_NAME_MSG_ID"`
	GAME_CLASS_NAME      string `bson:"GAME_CLASS_NAME"`
	MAP_FILENAME         string `bson:"MAP_FILENAME"`
	MAP_GAME_ID          int    `bson:"MAP_GAME_ID"`
	MAP_TYPE             int    `bson:"MAP_TYPE"`
	MAX_PLAYERS_PER_TEAM int    `bson:"MAX_PLAYERS_PER_TEAM"`
	NAME_MSG_ID          int    `bson:"NAME_MSG_ID"`
	NON_COMBAT           int    `bson:"NON_COMBAT"`
	PARAMETERS           string `bson:"PARAMETERS"`
	PLAYER_CAP_HARD      int    `bson:"PLAYER_CAP_HARD"`
	PLAYER_CAP_SOFT      int    `bson:"PLAYER_CAP_SOFT"`
	SEASON_VALUE_ID      int    `bson:"SEASON_VALUE_ID"`
	TEAM_COUNT_MAX       int    `bson:"TEAM_COUNT_MAX"`
	TEAM_COUNT_MIN       int    `bson:"TEAM_COUNT_MIN"`
	TEAM_REQUIRED_FLAG   string `bson:"TEAM_REQUIRED_FLAG"`
}
