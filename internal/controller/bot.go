package controller

import (
	"context"
	"errors"
	"flgr-bot/internal/usecase"
	logger "flgr-bot/pkg"
	"strconv"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type V1 struct {
	bot         *tgbotapi.BotAPI
	time        usecase.FetchTime
	info        usecase.FetchInfo
	logger      logger.Interface
	sessionInfo usecase.SessionInfo
}

func New(bot *tgbotapi.BotAPI, time usecase.FetchTime, info usecase.FetchInfo, sessionInfo usecase.SessionInfo, log logger.Interface) *V1 {
	return &V1{
		bot:         bot,
		time:        time,
		info:        info,
		sessionInfo: sessionInfo,
		logger:      log,
	}
}

func (c *V1) tracking(userId int64, chMsg chan string, chErr chan error) {
	for {
		select {
		case err := <-chErr:
			if err != nil {
				c.logger.Error(errors.Join(errors.New("controller - tracking - chErr"), err))
			}
			close(chMsg)
			close(chErr)
			return
		case str := <-chMsg:
			chatId := c.sessionInfo.GetChatId(userId)
			msg := tgbotapi.NewMessage(chatId, str)
			if _, err := c.bot.Send(msg); err != nil {
				c.logger.Error(errors.Join(errors.New("controller - tracking - Send"), err))
			}
		}
	}
}

func (c *V1) Start(ctx context.Context) {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60
	updates := c.bot.GetUpdatesChan(u)
	for update := range updates {
		if update.Message != nil {
			chatId := update.Message.Chat.ID
			userId := update.Message.From.ID
			if update.Message.Text == "/info" {
				comps, err := c.info.GetInfo()
				c.sessionInfo.SaveUserInfo(userId, chatId, update.Message.Text, false)
				if err != nil {
					c.logger.Error(errors.Join(errors.New("controller/telegram - Start - GetInfo"), err))
				}
				if comps == nil {
					msg := tgbotapi.NewMessage(chatId, "Соревнования не найдены")
					_, err := c.bot.Send(msg)
					if err != nil {
						c.logger.Error(errors.Join(errors.New("controller/telegram - Start - Send"), err))
					}
					continue
				}
				var rows [][]tgbotapi.InlineKeyboardButton
				for id, comp := range comps {
					button := tgbotapi.NewInlineKeyboardButtonData(comp, strconv.Itoa(id))
					row := tgbotapi.NewInlineKeyboardRow(button)
					rows = append(rows, row)
				}
				markup := tgbotapi.NewInlineKeyboardMarkup(rows...)
				msg := tgbotapi.NewMessage(chatId, "Список соревнований:")
				msg.ReplyMarkup = markup
				_, err = c.bot.Send(msg)
				if err != nil {
					c.logger.Error(errors.Join(errors.New("controller/telegram - Start - Send/info"), err))
				}
			} else if update.Message.Text == "/gap2athlets" {
				var rows [][]tgbotapi.InlineKeyboardButton
				selectedAthlets := c.time.GetSelectedAthlets(userId)
				for _, athlet := range selectedAthlets {
					bib := strings.Fields(athlet)[0]
					button := tgbotapi.NewInlineKeyboardButtonData(athlet, bib)
					row := tgbotapi.NewInlineKeyboardRow(button)
					rows = append(rows, row)
				}
				markup := tgbotapi.NewInlineKeyboardMarkup(rows...)
				str := "Список выбранных спортсменов:"
				msg := tgbotapi.NewMessage(chatId, str)
				c.sessionInfo.SaveLastMsg(userId, str)
				msg.ReplyMarkup = markup
				_, err := c.bot.Send(msg)
				if err != nil {
					c.logger.Error(errors.Join(errors.New("controller/telegram - Start - Send/gap"), err))
				}
			} else if update.Message.Text == "/start_track" {
				isTrack := c.sessionInfo.GetIsTrack(userId)
				if !isTrack {
					c.sessionInfo.SaveIsTrack(userId, true)
					var lensLaps []int

					compId := c.sessionInfo.GetCompId(userId)
					if err := c.time.GetSportsmen(compId); err != nil {
						c.logger.Error(errors.Join(errors.New("controller - Start - GetSportsmen/start_track"), err))
					}
					timeGaps, lensLaps := c.time.TimeGapSportsman2Sportsmen(userId, compId)
					for _, timeGap := range timeGaps {
						msg := tgbotapi.NewMessage(chatId, timeGap)
						if _, err := c.bot.Send(msg); err != nil {
							c.logger.Error(errors.Join(errors.New("controller - Start - Send/start_track"), err))
						}
					}
					chMsg := make(chan string)
					chErr := make(chan error, 1)
					ctxCancel, cancel := context.WithCancel(ctx)
					c.sessionInfo.SaveCtx(userId, ctxCancel, cancel)
					go c.time.Tracking(ctxCancel, userId, compId, lensLaps, chMsg, chErr)
					go c.tracking(userId, chMsg, chErr)
				}
			} else if update.Message.Text == "/stop" {
				c.sessionInfo.SaveIsTrack(userId, false)
				cancel := c.sessionInfo.GetCancelFunc(userId)
				cancel()
				msg := tgbotapi.NewMessage(chatId, "Отслеживание прекращено")
				_, err := c.bot.Send(msg)
				if err != nil {
					c.logger.Error(errors.Join(errors.New("controller/telegram - Start - Send/stop"), err))
				}
			} else if c.sessionInfo.GetLastMsg(userId) == "Введите номер(а) участника(ов), которого(ых) хотите отслеживать, через пробел" {
				str := update.Message.Text
				bibs := strings.Fields(str)
				athlets := make([]int, 0, len(bibs))
				for i := 0; i < len(bibs); i++ {
					bib, _ := strconv.Atoi(bibs[i])
					athlets = append(athlets, bib)
				}
				c.time.SaveAthlets(update.Message.From.ID, athlets)
				msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Сохранено")
				c.bot.Send(msg)
			} else if c.sessionInfo.GetLastMsg(userId) == "Введите номер(а) участника(ов), относительно которого(ых) хотите отслеживать, через пробел" {
				str := update.Message.Text
				bibs := strings.Fields(str)
				athlets := make([]int, 0, len(bibs))
				for i := 0; i < len(bibs); i++ {
					bib, _ := strconv.Atoi(bibs[i])
					athlets = append(athlets, bib)
				}
				c.time.SaveComprisonAthlets(userId, athlets)
				msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Сохранено")
				c.bot.Send(msg)
			}
		}
		if update.CallbackQuery != nil {
			chatId := update.CallbackQuery.Message.Chat.ID
			userId := update.CallbackQuery.From.ID
			callback, _ := strconv.Atoi(update.CallbackQuery.Data)
			if c.sessionInfo.GetLastMsg(userId) == "/info" {
				compId := callback
				c.sessionInfo.SaveCompId(userId, compId)
				err := c.time.GetSportsmen(compId)
				if err != nil {
					c.logger.Error(err)
				}
				splits := c.info.GetSplits(compId)
				c.time.SaveUserData(userId, chatId)
				c.time.SaveSplitsComp(userId, compId, splits)
				str := "Введите номер(а) участника(ов), которого(ых) хотите отслеживать, через пробел"
				msg := tgbotapi.NewMessage(chatId, str)
				c.sessionInfo.SaveLastMsg(userId, str)
				_, err = c.bot.Send(msg)
				if err != nil {
					c.logger.Error(errors.Join(errors.New("controller/telegram - Start - Send/Query"), err))
				}
			} else if c.sessionInfo.GetLastMsg(userId) == "Список выбранных спортсменов:" {
				selectedBib := callback
				c.time.ChangeTypeSelectedAthlet(userId, selectedBib)
				str := "Введите номер(а) участника(ов), относительно которого(ых) хотите отслеживать, через пробел"
				msg := tgbotapi.NewMessage(chatId, str)
				c.sessionInfo.SaveLastMsg(userId, str)
				_, err := c.bot.Send(msg)
				if err != nil {
					c.logger.Error(errors.Join(errors.New("controller/telegram - Start - Send/Query"), err))
				}
			}

		}

	}

}
