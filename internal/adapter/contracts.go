package adapter

import "flgr-bot/internal/entity"

type Scraper interface {
	GetCompetitions() (map[int]string, error)
	GetSplits(id int) ([]string, error)
}

type Flgr interface {
	GetSportsmen(compId int) (*entity.ParseResponse, error)
}
