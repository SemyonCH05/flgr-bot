package fetch

import (
	"errors"
	adapter "flgr-bot/internal/adapter"
	"flgr-bot/internal/entity"
	"flgr-bot/internal/repo"
	logger "flgr-bot/pkg"
)

type Fetch struct {
	compsRepo repo.CompsRepo
	scraper   adapter.Scraper
	log       logger.Interface
}

func New(comps repo.CompsRepo, scraper adapter.Scraper, l logger.Interface) *Fetch {
	return &Fetch{
		compsRepo: comps,
		scraper:   scraper,
		log:       l,
	}
}

// Получаем все возможные текущие соревнования
func (f *Fetch) GetInfo() (map[int]string, error) {
	comps, err := f.scraper.GetCompetitions()
	if err != nil {
		return nil, err
	}
	if comps == nil {
		return nil, nil
	}
	competitions := make(map[int]entity.FetchInfo)
	for key, val := range comps {
		splits, err := f.scraper.GetSplits(key)
		if err != nil {
			f.log.Error(errors.Join(errors.New("usecase/fetch - fetchSplits - Run"), err))
			return nil, err
		}
		comp := entity.FetchInfo{
			Id:     key,
			Splits: splits,
			Info:   val,
		}
		competitions[key] = comp
	}
	f.compsRepo.SaveComps(competitions)
	infos := make(map[int]string)
	for _, comp := range competitions {
		infos[comp.Id] = comp.Info
	}
	return infos, nil
}

func (f *Fetch) GetSplits(compId int) []string {
	return f.compsRepo.GetSplits(compId)
}
