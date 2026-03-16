package time

import (
	"context"
	"errors"
	"flgr-bot/internal/adapter"
	"flgr-bot/internal/repo"
	"fmt"
	"math"
	"sort"
	"strconv"
	"time"
)

type ParseTime struct {
	timeRepo repo.TimeRepo
	flgr     adapter.Flgr
}

func New(timeRepo repo.TimeRepo, flgr adapter.Flgr) *ParseTime {
	return &ParseTime{
		timeRepo: timeRepo,
		flgr:     flgr,
	}
}

func (p *ParseTime) SaveUserData(userId, chatId int64) {
	p.timeRepo.SaveUserData(userId, chatId)
}

func (p *ParseTime) SaveAthlets(userId int64, athlets []int) {
	p.timeRepo.SaveAthlets(userId, athlets)
}

func (p *ParseTime) SaveSplitsComp(userId int64, compId int, splits []string) {
	p.timeRepo.SaveSplitsComp(userId, compId, splits)
}

func (p *ParseTime) SaveComprisonAthlets(userId int64, athlets []int) {
	p.timeRepo.SaveComprisonAthlets(userId, athlets)
}

func (p *ParseTime) GetSelectedAthlets(userId int64) []string {
	selectedAthlets := p.timeRepo.GetSelectedAthlets(userId)
	compId := p.timeRepo.GetCompId(userId)
	runners := p.timeRepo.GetRunners(compId)
	var strs []string
	for bib := range selectedAthlets {
		for _, runner := range runners {
			if bib == runner.Bib {
				strs = append(strs, strconv.Itoa(bib)+" "+runner.Name)
				break
			}
		}
	}
	return strs
}

func (p *ParseTime) ChangeTypeSelectedAthlet(userId int64, athletId int) {
	p.timeRepo.ChangeTypeSelectedAthlet(userId, athletId)
}

func (p *ParseTime) GetSportsmen(compId int) error {
	data, err := p.flgr.GetSportsmen(compId)
	if err != nil {
		return errors.Join(errors.New("usecase/time - GetSportsmen - flgr.GetSportsmen"), err)
	}
	p.timeRepo.SaveParseResponse(compId, data)
	return nil
}

func (p *ParseTime) IsUpdateData(userId int64, idComp int, cntLaps []int) []bool {
	comp := p.timeRepo.GetComp(idComp)
	flags := make([]bool, 0, len(cntLaps))
	i := 0
	selectedAthlets := p.timeRepo.GetSelectedAthlets(userId)
	for _, athlet := range selectedAthlets {
		id := athlet.Id - 1
		if comp.Runners[id].Res == 0 {
			flags = append(flags, len(comp.Runners[id].Laps) > cntLaps[i])
		} else {
			flags = append(flags, false)
		}
		i++
	}
	return flags
}

func convertTime(ms float64) string {
	hoursInt, hoursFrac := math.Modf(ms / 360000)
	minsInt, minsFrac := math.Modf(hoursFrac * 60)
	secInt, secFrac := math.Modf(minsFrac * 60)
	mss := math.Mod(secFrac, 1) * 100
	str := fmt.Sprintf("%d h:%d m:%d s:%d ms", int(hoursInt), int(minsInt), int(secInt), int(mss))
	if str[0] == '0' {
		str = str[4:]
	}
	return str
}

func (p *ParseTime) TimeGapSportsman2Sportsmen(userId int64, idComp int) ([]string, []int) {
	comp := p.timeRepo.GetComp(idComp)
	var res []string
	var cntsLaps []int
	selectedAthlets := p.timeRepo.GetSelectedAthlets(userId)
	for _, athlet := range selectedAthlets {
		id := athlet.Id
		sportsman := comp.Runners[id-1]
		comprisonAthlets := p.timeRepo.GetComparisonAthlets(userId, id)
		for _, comprisonAthlet := range comprisonAthlets {
			sportsman2 := comp.Runners[comprisonAthlet-1]
			var gap string
			var split string
			cntLaps := 0
			if sportsman.Res == 0 {
				cntLaps = len(sportsman.Laps)
				diff := float64(sportsman.Laps[cntLaps] - sportsman2.Laps[cntLaps])
				gap = convertTime(math.Abs(diff))
				if diff < 0 {
					gap = "-" + gap
				}
				split = p.timeRepo.GetSplit(idComp)
			} else {
				cntLaps = len(sportsman.Laps) + 1
				diff := float64(sportsman.Res - sportsman2.Res)
				gap = convertTime(math.Abs(diff))
				if diff < 0 {
					gap = "-" + gap
				}
				split = "Финиш"
			}
			str := fmt.Sprintf("%s %s %s: %s", split, sportsman.Name, sportsman2.Name, gap)
			res = append(res, str)
			cntsLaps = append(cntsLaps, cntLaps)
		}
	}
	return res, cntsLaps
}

func (p *ParseTime) AllTimeGapSportsman2Sportsman(idComp, id1, id2 int) []int {
	comp := p.timeRepo.GetComp(idComp)
	sportsman1 := comp.Runners[id1]
	sportsman2 := comp.Runners[id2]
	res := make([]int, len(sportsman1.Laps))
	for i := 0; i < len(sportsman1.Laps); i++ {
		res[i] = sportsman1.Laps[i] - sportsman2.Laps[i]
	}
	return res
}

func (p *ParseTime) sortSportsmenByTime(idComp, idx, bib int) []int {
	comp := p.timeRepo.GetComp(idComp)
	times := make([]int, bib)
	for i, sman := range comp.Runners {
		if i == bib+1 {
			break
		}
		times[i] = sman.Laps[idx]
	}
	sort.Ints(times)
	return times
}

func (p *ParseTime) TimeGapSportsmanByPlace(idComp, id, place int) int {
	comp := p.timeRepo.GetComp(idComp)
	sportsman := comp.Runners[id]
	idx := len(sportsman.Laps)
	times := p.sortSportsmenByTime(idComp, idx, sportsman.Bib)
	return sportsman.Laps[idx] - times[place]
}

func (p *ParseTime) TimeGapSportsmanByPlaces(idComp, id int, places []int) []int {
	res := make([]int, len(places))
	for i, place := range places {
		res[i] = p.TimeGapSportsmanByPlace(idComp, id, place)
	}
	return res
}

func (p *ParseTime) TimePlaceInSplit(idComp, id int) []int {
	res := make([]int, 2)
	comp := p.timeRepo.GetComp(idComp)
	sportsman := comp.Runners[id]
	idx := len(sportsman.Laps) - 1
	res[0] = sportsman.Laps[idx]
	times := p.sortSportsmenByTime(idComp, idx, sportsman.Bib)
	for i := 0; i < len(times); i++ {
		if times[i] == sportsman.Laps[idx] {
			res[1] = times[i]
			break
		}
	}
	return res
}

func (p *ParseTime) Tracking(ctx context.Context, userId int64, compId int, lensLaps []int,
	chOut chan string, chErr chan error) {
	var timeGaps []string
	ticker := time.NewTicker(time.Second * 3)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			chErr <- ctx.Err()
			return
		case <-ticker.C:
			if err := p.GetSportsmen(compId); err != nil {
				chErr <- errors.Join(errors.New("controller - Start - GetSportsmen/start_track"), err)
				return
			}
			flags := p.IsUpdateData(userId, compId, lensLaps)
			for _, flag := range flags {
				if flag {
					timeGaps, lensLaps = p.TimeGapSportsman2Sportsmen(userId, compId)
					for _, timeGap := range timeGaps {
						chOut <- timeGap
					}
				}
			}
		}
	}
}
