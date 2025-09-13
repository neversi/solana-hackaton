package parser

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"path"
	"regexp"
	"strings"
	"time"

	"github.com/neversi/solana-hackaton/gmgn_parser/internal/model"
	"github.com/neversi/solana-hackaton/gmgn_parser/metrics"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"

	"github.com/playwright-community/playwright-go"
)

const header = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/114.0.0.0 Safari/537.36"
const maxTotalProxyRetries = 2
const maxRequestsPerProxyCount = 3

type Proxymanager interface {
	GetProxy(context.Context) *model.Proxy
	ReleaseProxy(context.Context, *model.Proxy) error
	BanProxy(context.Context, *model.Proxy)
}

func fetchAndParseJSONWithRetries[T any](
	ctx context.Context,
	logger scratchLogger.Logger,
	pageURL string,
	browser playwright.Browser,
	pm Proxymanager,
) (*T, error) {
	const fn = "fetchAndParseJSONWithRetries"

	var parseJSON *T
	var err error

	proxy := &model.Proxy{}
	defer func() {
		if err != nil || proxy == nil {
			return
		}

		err = pm.ReleaseProxy(ctx, proxy)
		if err != nil {
			logger.Error(ctx, "Failed to release proxy", "fn", fn, "err", err.Error())
		}
	}()

	for currentNumOfRetry := 1; currentNumOfRetry <= maxTotalProxyRetries; currentNumOfRetry++ {
		proxy = pm.GetProxy(ctx)
		if proxy == nil {
			return nil, fmt.Errorf("%s : proxy not found", fn)
		}

		parseJSON, err = fetchAndParseJSON[T](ctx, logger, pageURL, browser, proxy)
		if err != nil {
			pm.BanProxy(ctx, proxy)

			logger.Error(ctx, "Proxy is banned", "fn", fn, "proxyID", proxy.ID, "currentNumOfRetry", currentNumOfRetry, "err", err.Error())

			continue
		}

		break
	}

	return parseJSON, err
}

func fetchAndParseJSON[T any](
	ctx context.Context,
	logger scratchLogger.Logger,
	pageURL string,
	browser playwright.Browser,
	proxy *model.Proxy,
) (*T, error) {
	const fn = "fetchAndParseJSON"

	metrics.CollectorsInstance.TotalRequestsInc("gmgn_parser")

	initDuration := time.Now()

	page, err := browser.NewPage(playwright.BrowserNewPageOptions{
		UserAgent: playwright.String(header),
		Proxy: &playwright.Proxy{
			Server:   proxy.Addr,
			Username: &proxy.Username,
			Password: &proxy.Password,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("could not create page for URL %s: %w", pageURL, err)
	}

	metrics.CollectorsInstance.PageInitDurationObserve(time.Since(initDuration).Seconds())

	defer func() {
		if closeErr := page.Close(); closeErr != nil {
			fmt.Printf("error closing page for %s: %v\n", pageURL, closeErr)
		}
	}()

	var startTime time.Time
	var jsonStrResult any

	method, err := parseMethod(pageURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse method from URL %s: %w", pageURL, err)
	}

	for currentReq := 1; currentReq <= maxRequestsPerProxyCount; currentReq++ {
		reqStart := time.Now()
		_, err = page.Goto(pageURL, playwright.PageGotoOptions{
			WaitUntil: playwright.WaitUntilStateDomcontentloaded,
			Timeout:   playwright.Float(10000),
		})

		if err != nil {
			metrics.CollectorsInstance.ResponseCodesInc("gmgn_parser", "-1", method)
			metrics.CollectorsInstance.RequestDurationObserve(proxy.ID, currentReq, "-1", method, time.Since(reqStart).Seconds())
			metrics.CollectorsInstance.ProxyRequestsInc(proxy.ID, "-1", method)
			logger.Error(ctx, "could not go to the page", "fn", fn, "pageURL", pageURL, "currentNumOfRequest", currentReq, "err", err.Error())
			continue
		}

		// jsFetch := `
		// (async () => {
		// 	return fetch("` + pageURL + `", { credentials: 'include' })
		// 		   .then(res => {
		// 				if (!res.ok) {
		// 					throw new Error('Network response was not ok: ' + res.statusText);
		// 				}
		// 				return res.json();
		// 		   })
		// 		   .then(data => JSON.stringify(data));
		// 		   })()
		// `

		jsFetch := `
		(async () => {
		try {
			const res = await fetch("` + pageURL + `", { credentials: 'include' });
			if (!res.ok) {
			throw new Error("Fetch failed: [" + res.status + "] " + res.statusText + " at URL: " + res.url);
			}

			try {
			const data = await res.json();
			return JSON.stringify(data);
			} catch (jsonErr) {
			throw new Error("Failed to parse JSON from response at " + res.url + ": " + jsonErr.message);
			}

		} catch (err) {
			throw new Error("Error in fetch script: " + err.message);
		}
		})()
		`

		startTime = time.Now()

		jsonStrResult, err = page.Evaluate(jsFetch)
		if err != nil {
			metrics.CollectorsInstance.ResponseCodesInc("gmgn_parser", "-2", method)

			logger.Error(
				ctx,
				"failed to evaluate JavaScript on page",
				"fn", fn,
				"pageURL", pageURL,
				"proxyID", proxy.ID,
				"currentNumOfRequest", currentReq,
				"err", err.Error(),
			)
			metrics.CollectorsInstance.ProxyRequestsInc(proxy.ID, "-2", method)
			metrics.CollectorsInstance.RequestDurationObserve(proxy.ID, currentReq, "-2", method, time.Since(reqStart).Seconds())
			continue
		}
		metrics.CollectorsInstance.ProxyRequestsInc(proxy.ID, "0", method)
		metrics.CollectorsInstance.RequestDurationObserve(proxy.ID, currentReq, "0", method, time.Since(reqStart).Seconds())
		break
	}

	if err != nil {
		return nil, fmt.Errorf("failed to evaluate JavaScript, too many attempts on page %s : %w", pageURL, err)
	}

	metrics.CollectorsInstance.ResponseCodesInc("gmgn_parser", "200", method)
	metrics.CollectorsInstance.ResponseTimeObserve("gmgn_parser", time.Since(startTime).Seconds())

	jsonStr, ok := jsonStrResult.(string)
	if !ok {
		return nil, fmt.Errorf("failed to convert JavaScript evaluation result to string for page %s, got type %T", pageURL, jsonStrResult)
	}

	var apiResp T
	err = json.Unmarshal([]byte(jsonStr), &apiResp)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal JSON from page %s: %w", pageURL, err)
	}

	return &apiResp, nil
}

func parseMethod(urlStr string) (string, error) {
	re := regexp.MustCompile(`/[1-9A-HJ-NP-Za-km-z]{32,44}.*`)
	output := re.ReplaceAllString(urlStr, "")

	parsedURL, err := url.Parse(output)
	if err != nil {
		return "", err
	}

	// Split the path into segments
	segments := strings.Split(strings.Trim(parsedURL.Path, "/"), "/")

	return path.Join(segments...), nil
}
