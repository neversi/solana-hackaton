package jupiter_ingest

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/goccy/go-json"
	"github.com/neversi/solana-hackaton/contractstorage/internal/config"
	"github.com/neversi/solana-hackaton/contractstorage/internal/models"
	"github.com/neversi/solana-hackaton/contractstorage/internal/modules/storage"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
)

type Worker struct {
	logger scratchLogger.Logger
	cfg    config.JupiterIngest
	store  *storage.Storage
	http   *http.Client
}

type jupiterTokenItem struct {
	Address  string `json:"address"`
	Name     string `json:"name"`
	Symbol   string `json:"symbol"`
	Decimals int    `json:"decimals"`
	LogoURI  string `json:"logoURI"`
}

func New(logger scratchLogger.Logger, cfg config.JupiterIngest, store *storage.Storage) *Worker {
	return &Worker{
		logger: logger,
		cfg:    cfg,
		store:  store,
		http:   &http.Client{Timeout: cfg.HTTPTimeout},
	}
}

func (w *Worker) Start(ctx context.Context) error {
	if !w.cfg.Enabled {
		return nil
	}

	w.logger.GetSlogLogger().Info("Jupiter ingest worker starting",
		"source", w.cfg.Source,
		"interval", w.cfg.Interval,
		"batch_size", w.cfg.BatchSize,
		"http_timeout", w.cfg.HTTPTimeout,
		"api_endpoint", w.cfg.APIEndpoint,
	)

	_ = w.store.IngestReset(ctx, w.cfg.Source)

	ticker := time.NewTicker(w.cfg.Interval)
	defer ticker.Stop()

	for {
		w.logger.GetSlogLogger().Info("Jupiter ingest tick started")
		start := time.Now()
		if err := w.tick(ctx); err != nil {
			w.logger.GetSlogLogger().Warn("jupiter ingest tick failed", "error", err)
		}
		w.logger.GetSlogLogger().Info("Jupiter ingest tick completed", "duration", time.Since(start))
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func (w *Worker) tick(ctx context.Context) error {
	bufLen, err := w.store.IngestBufLen(ctx, w.cfg.Source)
	if err != nil {
		return err
	}
	if bufLen == 0 {
		w.logger.GetSlogLogger().Info("Preparing snapshot to buffer")
		if err := w.prepareSnapshot(ctx); err != nil {
			return err
		}
		bl, _ := w.store.IngestBufLen(ctx, w.cfg.Source)
		cursor, total, _ := w.store.IngestGetCursorTotal(ctx, w.cfg.Source)
		w.logger.GetSlogLogger().Info("Snapshot buffered", "buf_len", bl, "total", total, "cursor", cursor)
	}

	for {
		cursor, total, err := w.store.IngestGetCursorTotal(ctx, w.cfg.Source)
		if err != nil {
			return err
		}
		if total == 0 {
			return nil
		}
		if cursor >= total {
			_ = w.store.IngestReset(ctx, w.cfg.Source)
			w.logger.GetSlogLogger().Info("Ingest session finished, state reset")
			return nil
		}

		start := int64(cursor)
		stop := start + int64(w.cfg.BatchSize) - 1
		if stop >= int64(total) {
			stop = int64(total - 1)
		}

		batch, err := w.store.IngestReadBatch(ctx, w.cfg.Source, start, stop)
		if err != nil {
			return err
		}

		processed := 0
		for _, raw := range batch {
			var it jupiterTokenItem
			if err := json.Unmarshal([]byte(raw), &it); err != nil {
				w.logger.GetSlogLogger().Warn("decode snapshot item failed", "error", err)
				continue
			}
			if it.Address == "" {
				continue
			}
			mc := models.SOLContract{
				Address:  it.Address,
				Name:     it.Name,
				Symbol:   it.Symbol,
				Decimals: uint8(it.Decimals),
				ImageURL: it.LogoURI,
			}
			if err := w.store.SaveSOLTokenOverride(ctx, mc); err != nil {
				w.logger.GetSlogLogger().Warn("save override failed", "address", it.Address, "error", err)
				continue
			}
			processed++
		}

		if err := w.store.IngestSetCursorTotal(ctx, w.cfg.Source, cursor+processed, total); err != nil {
			return err
		}
		w.logger.GetSlogLogger().Info("Batch processed", "from", start, "to", stop, "processed", processed, "total", total, "cursor", cursor+processed)
	}
}

func (w *Worker) prepareSnapshot(ctx context.Context) error {
	var addresses []string
	if w.cfg.APIEndpoint != "" {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, w.cfg.APIEndpoint, nil)
		if err != nil {
			return err
		}
		resp, err := w.http.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			b, _ := io.ReadAll(resp.Body)
			return fmt.Errorf("mints endpoint http %d: %s", resp.StatusCode, string(b))
		}
		if err := json.NewDecoder(resp.Body).Decode(&addresses); err != nil {
			return err
		}
		w.logger.GetSlogLogger().Info("Fetched addresses from mints endpoint", "count", len(addresses))
	}

	url := "https://token.jup.ag/strict"
	if w.cfg.Source == "all" {
		url = "https://token.jup.ag/all"
	}
	resp, err := w.http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	dec := json.NewDecoder(bufio.NewReader(resp.Body))
	tok, err := dec.Token()
	if err != nil {
		return err
	}
	if delim, ok := tok.(json.Delim); !ok || delim != '[' {
		return fmt.Errorf("unexpected json, want array")
	}

	meta := make(map[string]jupiterTokenItem, 1024)
	if len(addresses) > 0 {
		loaded := 0
		for dec.More() {
			var it jupiterTokenItem
			if err := dec.Decode(&it); err != nil {
				return err
			}
			if it.Address != "" {
				meta[it.Address] = it
				loaded++
			}
		}
		_, _ = dec.Token()
		w.logger.GetSlogLogger().Info("Loaded strict/all metadata", "count", loaded)

		chunk := make([]string, 0, 10000)
		total := 0
		flush := func() error {
			if len(chunk) == 0 {
				return nil
			}
			if err := w.store.IngestAppendBuf(ctx, w.cfg.Source, chunk); err != nil {
				return err
			}
			chunk = chunk[:0]
			return nil
		}

		for _, addr := range addresses {
			it := jupiterTokenItem{Address: addr}
			if m, ok := meta[addr]; ok {
				it = m
			}
			b, _ := json.Marshal(it)
			chunk = append(chunk, string(b))
			total++
			if len(chunk) >= 10000 {
				if err := flush(); err != nil {
					return err
				}
			}
		}
		if err := flush(); err != nil {
			return err
		}
		w.logger.GetSlogLogger().Info("Snapshot buffered from addresses", "total", total)
		if err := w.store.IngestSetCursorTotal(ctx, w.cfg.Source, 0, total); err != nil {
			return err
		}
		w.logger.GetSlogLogger().Info("Start processing buffered snapshot")
		return nil
	}

	chunk := make([]string, 0, 10000)
	total := 0
	flush := func() error {
		if len(chunk) == 0 {
			return nil
		}
		if err := w.store.IngestAppendBuf(ctx, w.cfg.Source, chunk); err != nil {
			return err
		}
		chunk = chunk[:0]
		return nil
	}

	for dec.More() {
		var it jupiterTokenItem
		if err := dec.Decode(&it); err != nil {
			return err
		}
		b, _ := json.Marshal(it)
		chunk = append(chunk, string(b))
		total++
		if len(chunk) >= 10000 {
			if err := flush(); err != nil {
				return err
			}
		}
	}
	if err := flush(); err != nil {
		return err
	}
	_, _ = dec.Token()
	w.logger.GetSlogLogger().Info("Snapshot buffered from strict/all", "total", total)

	if err := w.store.IngestSetCursorTotal(ctx, w.cfg.Source, 0, total); err != nil {
		return err
	}
	w.logger.GetSlogLogger().Info("Start processing buffered snapshot")
	return nil
}

// enrichBySearchAPI дополняет meta для адресов через Token API v2 /search (батчами по 100)
func (w *Worker) enrichBySearchAPI(ctx context.Context, addresses []string, meta map[string]jupiterTokenItem) error {
	if w.cfg.SearchAPI == "" || len(addresses) == 0 {
		return nil
	}
	const maxBatch = 100
	for i := 0; i < len(addresses); i += maxBatch {
		end := i + maxBatch
		if end > len(addresses) {
			end = len(addresses)
		}
		batch := addresses[i:end]
		q := url.Values{}
		q.Set("query", strings.Join(batch, ","))
		endpoint := w.cfg.SearchAPI
		if strings.Index(endpoint, "?") == -1 {
			endpoint = endpoint + "?" + q.Encode()
		} else {
			endpoint = endpoint + "&" + q.Encode()
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			return err
		}
		resp, err := w.http.Do(req)
		if err != nil {
			return err
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			w.logger.GetSlogLogger().Warn("search api non-200", "code", resp.StatusCode, "body", string(body))
			continue
		}
		var results []jupiterTokenItem
		if err := json.Unmarshal(body, &results); err != nil {
			// некоторые реализации возвращают объект; пробуем извлечь массив из поля
			var any interface{}
			if err2 := json.Unmarshal(body, &any); err2 == nil {
				if arr, ok := any.([]interface{}); ok {
					buf := new(bytes.Buffer)
					enc := json.NewEncoder(buf)
					for _, el := range arr {
						buf.Reset()
						_ = enc.Encode(el)
						var it jupiterTokenItem
						if err3 := json.Unmarshal(bytes.TrimSpace(buf.Bytes()), &it); err3 == nil {
							results = append(results, it)
						}
					}
				} else {
					w.logger.GetSlogLogger().Warn("search api unexpected json", "body", string(body))
				}
			} else {
				w.logger.GetSlogLogger().Warn("search api unmarshal error", "error", err)
				continue
			}
		}
		for _, it := range results {
			if it.Address == "" {
				continue
			}
			if _, ok := meta[it.Address]; !ok {
				meta[it.Address] = it
			}
		}
	}
	return nil
}
