package http

import (
	"encoding/json"
	"errors"
	"flgr-bot/internal/entity"
	"fmt"
	"io"
	"net/http"
)

type Flgr struct {
}

func New() *Flgr {
	return &Flgr{}
}

func (f *Flgr) GetSportsmen(compId int) (*entity.ParseResponse, error) {
	urlStr := fmt.Sprintf("https://live.flgr-results.ru/api/v1/live/%d/runners/1", compId)
	resp, err := http.Get(urlStr)
	if err != nil {
		return nil, errors.Join(errors.New("adapter/http - GetSportsmen - Get"), err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, errors.Join(errors.New("adapter/http - GetSportsmen - ReadAll"), err)
	}

	var data *entity.ParseResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, errors.Join(errors.New("adapter/http - GetSportsmen - Unmarshall"), err)
	}
	return data, nil
}
