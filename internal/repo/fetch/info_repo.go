package fetch

import "flgr-bot/internal/entity"

type CompsRepo struct {
	comps map[int]entity.FetchInfo
}

func New() *CompsRepo {
	return &CompsRepo{
		comps: make(map[int]entity.FetchInfo),
	}
}

func (c *CompsRepo) SaveComps(comps map[int]entity.FetchInfo) {
	c.comps = comps
}

func (c *CompsRepo) GetSplits(id int) []string {
	return c.comps[id].Splits
}
