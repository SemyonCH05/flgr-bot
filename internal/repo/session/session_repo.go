package session

import (
	"context"
	"flgr-bot/internal/entity"
	"sync"
)

type SessionRepo struct {
	mu       sync.RWMutex
	userInfo map[int64]*entity.UserInfo
}

func New() *SessionRepo {
	return &SessionRepo{
		userInfo: make(map[int64]*entity.UserInfo),
	}
}

func (s *SessionRepo) SaveUserInfo(userId, chatId int64, lastMsg string, isTrack bool) {
	s.mu.Lock()
	s.userInfo[userId] = &entity.UserInfo{
		ChatId:  chatId,
		IsTrack: isTrack,
		LastMsg: lastMsg,
	}
	s.mu.Unlock()
}

func (s *SessionRepo) SaveCompId(userId int64, compId int) {
	s.mu.Lock()
	s.userInfo[userId].CompId = compId
	s.mu.Unlock()
}

func (s *SessionRepo) SaveLastMsg(userId int64, msg string) {
	s.mu.Lock()
	s.userInfo[userId].LastMsg = msg
	s.mu.Unlock()
}

func (s *SessionRepo) SaveIsTrack(userId int64, isTrack bool) {
	s.mu.Lock()
	s.userInfo[userId].IsTrack = isTrack
	s.mu.Unlock()
}

func (s *SessionRepo) SaveCtx(userId int64, ctx context.Context, cancel context.CancelFunc) {
	s.mu.Lock()
	s.userInfo[userId].Ctx = ctx
	s.userInfo[userId].CancelFunc = cancel
	s.mu.Unlock()
}

func (s *SessionRepo) GetLastMsg(userId int64) string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.userInfo[userId].LastMsg
}

func (s *SessionRepo) GetIsTrack(userId int64) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.userInfo[userId].IsTrack
}

func (s *SessionRepo) GetCompId(userId int64) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.userInfo[userId].CompId
}

func (s *SessionRepo) GetChatId(userId int64) int64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.userInfo[userId].ChatId
}

func (s *SessionRepo) GetCancelFunc(userId int64) context.CancelFunc {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.userInfo[userId].CancelFunc
}
