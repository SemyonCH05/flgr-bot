package entity

import "context"

type ParseResponse struct {
	Runners []*Sportsman `json:"runners"`
	Splits  []string
}

type Sportsman struct {
	Bib   int    `json:"bib"`
	Name  string `json:"name"`
	Reg   string `json:"reg"`
	Laps  []int  `json:"laps"`
	Start int    `json:"start"`
	Res   int    `json:"res"`
}

type FetchInfo struct {
	Id     int
	Splits []string
	Info   string
}

type AthletData struct {
	Id                int
	IsSelected        bool
	ComparisonAthlets []int
}

type UserData struct {
	ChatId          int64 `json:"chat_id"`
	CompId          int
	SelectedAthlets map[int]*AthletData
}

type UserInfo struct {
	ChatId     int64
	CompId     int
	IsTrack    bool
	LastMsg    string
	Ctx        context.Context
	CancelFunc context.CancelFunc
}
