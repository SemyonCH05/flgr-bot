package session

import (
	"context"
	"flgr-bot/internal/repo"
)

type SessionInfo struct {
	sessionRepo repo.SessionRepo
}

func New(sessionRepo repo.SessionRepo) *SessionInfo {
	return &SessionInfo{sessionRepo: sessionRepo}
}

func (s *SessionInfo) SaveUserInfo(userId, chatId int64, lastMsg string, isTrack bool) {
	s.sessionRepo.SaveUserInfo(userId, chatId, lastMsg, isTrack)
}

func (s *SessionInfo) SaveCompId(userId int64, compId int) {
	s.sessionRepo.SaveCompId(userId, compId)
}

func (s *SessionInfo) SaveLastMsg(userId int64, msg string) {
	s.sessionRepo.SaveLastMsg(userId, msg)
}

func (s *SessionInfo) SaveIsTrack(userId int64, isTrack bool) {
	s.sessionRepo.SaveIsTrack(userId, isTrack)
}

func (s *SessionInfo) SaveCtx(userId int64, ctx context.Context, cancel context.CancelFunc) {
	s.sessionRepo.SaveCtx(userId, ctx, cancel)
}

func (s *SessionInfo) GetLastMsg(userId int64) string {
	return s.sessionRepo.GetLastMsg(userId)
}

func (s *SessionInfo) GetIsTrack(userId int64) bool {
	return s.sessionRepo.GetIsTrack(userId)
}

func (s *SessionInfo) GetCompId(userId int64) int {
	return s.sessionRepo.GetCompId(userId)
}

func (s *SessionInfo) GetChatId(userId int64) int64 {
	return s.sessionRepo.GetChatId(userId)
}

func (s *SessionInfo) GetCancelFunc(userId int64) context.CancelFunc {
	return s.sessionRepo.GetCancelFunc(userId)
}
