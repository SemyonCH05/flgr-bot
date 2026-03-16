package repo

import (
	"context"
	"flgr-bot/internal/entity"
)

type CompsRepo interface {
	SaveComps(map[int]entity.FetchInfo)
	GetSplits(id int) []string
}

type TimeRepo interface {
	SaveUserData(userId, chatId int64)
	SaveAthlets(userId int64, athlets []int)
	SaveSplitsComp(userId int64, compId int, splits []string)
	SaveComprisonAthlets(userId int64, athlets []int)
	SaveParseResponse(compId int, data *entity.ParseResponse)
	GetSelectedAthlets(userId int64) map[int]*entity.AthletData
	GetComparisonAthlets(userId int64, athletId int) []int
	GetCompId(userId int64) int
	GetComp(compId int) *entity.ParseResponse
	GetRunners(compId int) []*entity.Sportsman
	GetSplit(compId int) string
	ChangeTypeSelectedAthlet(userId int64, athletId int)
}

type SessionRepo interface {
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
