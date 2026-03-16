package app

import (
	"context"
	"errors"
	"flgr-bot/config"
	flgr "flgr-bot/internal/adapter/http"
	scraper "flgr-bot/internal/adapter/scraper"
	"flgr-bot/internal/controller"
	repoComps "flgr-bot/internal/repo/fetch"
	repoSes "flgr-bot/internal/repo/session"
	repoTime "flgr-bot/internal/repo/time"
	"flgr-bot/internal/usecase/fetch"
	"flgr-bot/internal/usecase/session"
	"flgr-bot/internal/usecase/time"
	logger "flgr-bot/pkg"
	"os"
	"os/signal"
	"syscall"

	"github.com/chromedp/chromedp"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// Run creates objects via constructors.
func Run(cfg *config.Config) {
	// Context
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.NoSandbox,
		chromedp.Headless,
		chromedp.ExecPath("/usr/bin/google-chrome"),
	)
	allocCtx, allocCancel := chromedp.NewExecAllocator(ctx, opts...)
	defer allocCancel()
	chromeCtx, cancel := chromedp.NewContext(allocCtx)
	defer cancel()
	l := logger.New(cfg.Log.Level)
	bot, err := tgbotapi.NewBotAPI(cfg.Bot.Token)
	if err != nil {
		l.Fatal(errors.Join(errors.New("app - Run - NewBotAPI"), err))
	}

	// Adapter
	scraper := scraper.New(chromeCtx)
	flgr := flgr.New()

	// Repo
	compsRepo := repoComps.New()
	timeRepo := repoTime.New()
	sessionRepo := repoSes.New()

	// Usecase
	info := fetch.New(compsRepo, scraper, l)
	time := time.New(timeRepo, flgr)
	sessionInfo := session.New(sessionRepo)

	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt, syscall.SIGTERM)

	// Controller
	controller := controller.New(bot, time, info, sessionInfo, l)
	done := make(chan struct{})

	go func() {
		controller.Start(ctx)
		close(done)
	}()

	select {
	case s := <-interrupt:
		l.Info("app - Run - signal: %s", s.String())
		cancel()
		bot.StopReceivingUpdates()
	case <-done:
	}
}
