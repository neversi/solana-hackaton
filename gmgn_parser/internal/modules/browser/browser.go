package browser

import (
	"errors"
	"fmt"
	"strings"

	"github.com/playwright-community/playwright-go"
)

type Browser struct {
	pw      *playwright.Playwright
	Browser playwright.Browser
}

func NewBrowser() (*Browser, error) {
	pw, err := playwright.Run()
	if err != nil {
		return nil, fmt.Errorf("could not start Playwright: %w", err)
	}

	browser, err := pw.Chromium.Launch(playwright.BrowserTypeLaunchOptions{
		Headless: playwright.Bool(true),
	})
	if err != nil {
		if stopErr := pw.Stop(); stopErr != nil {
			err = fmt.Errorf("could not launch browser: %v; also failed to stop playwright: %v", err, stopErr)
		} else {
			err = fmt.Errorf("could not launch browser: %v", err)
		}
		return nil, err
	}
	return &Browser{
		pw:      pw,
		Browser: browser,
	}, nil
}

func (b *Browser) Close() error {
	var errs []error
	if b.Browser != nil {
		if err := b.Browser.Close(); err != nil {
			errs = append(errs, err)
		}
	}

	if b.pw != nil {
		if err := b.pw.Stop(); err != nil {
			errs = append(errs, fmt.Errorf("failed to stop Playwright: %w", err))
		}
	}

	if len(errs) > 0 {
		var sb strings.Builder
		sb.WriteString("failed to close browser resources:")
		for _, e := range errs {
			sb.WriteString("\n - ")
			sb.WriteString(e.Error())
		}
		return errors.New(sb.String())
	}

	return nil
}
