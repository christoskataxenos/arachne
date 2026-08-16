package crawler

import (
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

func RenderPage(targetURL string) (string, error) {
	browser := rod.New().Timeout(30 * time.Second).MustConnect()
	defer browser.MustClose()

	page := browser.MustPage(targetURL)
	wait := page.WaitRequestIdle(300*time.Millisecond, []string{"", "*"}, []string{}, []proto.NetworkResourceType{})
	wait()

	return page.HTML()
}
