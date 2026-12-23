package models

type GameFinish struct {
	GameID string `json:"gameId"`
	Player string `json:"player"`
	Won    bool   `json:"won"`
	Ore    int    `json:"ore"`
	Moves  int    `json:"moves"`
}

type PlayerStats struct {
	Player string `json:"player"`
	Games  int64  `json:"games"`
	Won    int64  `json:"won"`
	Lost   int64  `json:"lost"`
	Ore    int64  `json:"ore"`
}
