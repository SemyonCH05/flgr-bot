package usecase

import "context"

type FetchInfo interface {
	GetInfo() (map[int]string, error)
	GetSplits(compId int) []string
}

type FetchTime interface {
	SaveUserData(userId, chatId int64)
	SaveAthlets(userId int64, athlets []int)
	SaveSplitsComp(userId int64, compId int, splits []string)
	ChangeTypeSelectedAthlet(userId int64, athletId int)
	SaveComprisonAthlets(userId int64, athlets []int)
	GetSportsmen(compId int) error
	GetSelectedAthlets(userId int64) []string
	TimeGapSportsman2Sportsmen(userId int64, idComp int) ([]string, []int)
	IsUpdateData(userId int64, idComp int, cntLaps []int) []bool
	Tracking(ctx context.Context, userId int64, compId int, lensLaps []int, chOut chan string, chErr chan error)
}

type SessionInfo interface {
	SaveUserInfo(userId, chatId int64, lastMsg string, isTrack bool)
	SaveCompId(userId int64, compId int)
	SaveLastMsg(userId int64, msg string)
	SaveIsTrack(userId int64, isTrack bool)
	SaveCtx(userId int64, ctx context.Context, cancel context.CancelFunc)
	GetLastMsg(userId int64) string
	GetIsTrack(userId int64) bool
	GetCompId(userId int64) int
	GetChatId(userId int64) int64
	GetCancelFunc(userId int64) context.CancelFunc
}
