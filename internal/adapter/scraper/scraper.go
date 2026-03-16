package adapter

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/chromedp"
)

type Scraper struct {
	ctxChrome context.Context
}

func New(ctx context.Context) *Scraper {
	return &Scraper{ctxChrome: ctx}
}

func (s *Scraper) GetCompetitions() (map[int]string, error) {
	res := make(map[int]string)
	str := ""
	err := chromedp.Run(s.ctxChrome, chromedp.ActionFunc(func(ctx context.Context) error {
		timeoutCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		c := chromedp.FromContext(ctx)
		return chromedp.Tasks{
			chromedp.Navigate(`https://flgr-results.ru`),
			chromedp.WaitVisible(`.ant-tabs-nav.ant-tabs-nav-animated`, chromedp.ByQuery),
			chromedp.Text(`.ant-tabs-nav.ant-tabs-nav-animated`, &str, chromedp.ByQuery),
		}.Do(cdp.WithExecutor(timeoutCtx, c.Target))
	}))
	if str[2] == '.' {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	strs := strings.Split(str, "\n")
	for i := 0; i < len(strs); i++ {
		var results []string
		var attributes []map[string]string
		err := chromedp.Run(s.ctxChrome,
			chromedp.WaitVisible(`.ant-tabs-tab`, chromedp.ByQueryAll),
			chromedp.Click(fmt.Sprintf(`//div[contains(@class, "ant-tabs-tab") and contains(., "%s")]`, strs[i]), chromedp.BySearch),
			chromedp.WaitVisible(`.ant-tabs-tabpane-active .home-races__list-item`, chromedp.ByQueryAll),
			chromedp.Evaluate(`
				Array.from(document.querySelectorAll('.ant-tabs-tabpane-active .home-races__list-item'))
					.map(el => el.innerText)
			`, &results),
			chromedp.WaitVisible(`.ant-tabs-tabpane-active a.home-races__list-race`, chromedp.ByQuery),
			chromedp.AttributesAll(`.ant-tabs-tabpane-active a.home-races__list-race`, &attributes, chromedp.ByQueryAll),
		)
		if err != nil {
			return nil, err
		}
		for j := 0; j < len(attributes); j++ {
			href := attributes[j]["href"]
			id, _ := strconv.Atoi(strings.Split(href, "/")[3])
			res[id] = results[j]
		}
	}
	return res, nil
}

func (s *Scraper) GetSplits(id int) ([]string, error) {
	var res string
	urlStr := fmt.Sprintf("https://live.flgr-results.ru/%d", id)
	err := chromedp.Run(s.ctxChrome,
		chromedp.Navigate(urlStr),
	)
	if err != nil {
		return nil, err
	}
	ctxTimeout, cancel := context.WithTimeout(s.ctxChrome, time.Second*5)
	defer cancel()
	err = chromedp.Run(ctxTimeout,
		chromedp.WaitVisible(`.selection`, chromedp.ByQuery),
		chromedp.Text(`.selection`, &res, chromedp.ByQuery),
	)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			res = ""
		} else {
			return nil, err
		}

	}
	strs := strings.Split(res, "\n")
	return strs[1:], nil
}
