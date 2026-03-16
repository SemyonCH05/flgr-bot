package time

import (
	"flgr-bot/internal/entity"
	"sync"
)

type TimeRepo struct {
	mu    sync.RWMutex
	comps map[int]*entity.ParseResponse
	users map[int64]*entity.UserData
}

func New() *TimeRepo {
	return &TimeRepo{
		comps: make(map[int]*entity.ParseResponse),
		users: make(map[int64]*entity.UserData),
	}
}

func (r *TimeRepo) SaveUserData(userId, chatId int64) {
	r.mu.Lock()
	if _, ok := r.users[userId]; !ok {
		r.users[userId] = &entity.UserData{
			ChatId:          chatId,
			SelectedAthlets: make(map[int]*entity.AthletData),
		}
	}
	r.mu.Unlock()
}

func (r *TimeRepo) SaveAthlets(userId int64, athlets []int) {
	r.mu.Lock()
	for _, bib := range athlets {
		r.users[userId].SelectedAthlets[bib] = &entity.AthletData{
			Id:                bib,
			IsSelected:        false,
			ComparisonAthlets: nil,
		}
	}
	r.mu.Unlock()
}

func (r *TimeRepo) SaveSplitsComp(userId int64, compId int, splits []string) {
	r.mu.Lock()
	r.comps[compId].Splits = splits
	r.users[userId].CompId = compId
	r.mu.Unlock()
}

func (r *TimeRepo) SaveComprisonAthlets(userId int64, athlets []int) {
	r.mu.Lock()
	for _, athlet := range r.users[userId].SelectedAthlets {
		if athlet.IsSelected {
			athlet.ComparisonAthlets = athlets
			athlet.IsSelected = false
			break
		}
	}
	r.mu.Unlock()
}

func (r *TimeRepo) SaveParseResponse(compId int, data *entity.ParseResponse) {
	r.mu.Lock()
	r.comps[compId] = data
	r.mu.Unlock()
}

func (r *TimeRepo) GetSelectedAthlets(userId int64) map[int]*entity.AthletData {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.users[userId].SelectedAthlets
}

func (r *TimeRepo) GetComparisonAthlets(userId int64, athletId int) []int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.users[userId].SelectedAthlets[athletId].ComparisonAthlets
}

func (r *TimeRepo) GetCompId(userId int64) int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.users[userId].CompId
}

func (r *TimeRepo) GetComp(compId int) *entity.ParseResponse {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.comps[compId]
}

func (r *TimeRepo) GetRunners(compId int) []*entity.Sportsman {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.comps[compId].Runners
}

func (r *TimeRepo) GetSplit(compId int) string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	cntSplits := len(r.comps[compId].Splits)
	return r.comps[compId].Splits[cntSplits-1]
}

func (r *TimeRepo) ChangeTypeSelectedAthlet(userId int64, athletId int) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	r.users[userId].SelectedAthlets[athletId].IsSelected = true
}
