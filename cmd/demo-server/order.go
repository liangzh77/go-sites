package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const (
	maxOrderBodyBytes    = 512 << 10
	maxOrderPages        = 64
	maxOrderTypesPerPage = 256
	maxOrderItemsPerType = 1000
	maxOrderKeyBytes     = 1024
)

type pageOrder struct {
	Types []string            `json:"types,omitempty"`
	Items map[string][]string `json:"items,omitempty"`
}

type orderPayload struct {
	Pages map[string]pageOrder `json:"pages"`
}

func (a *app) orderFilePath() string {
	return filepath.Join(a.dataDir, "order.json")
}

func sanitizeOrderKeys(raw []string, maxCount int) ([]string, bool) {
	if len(raw) > maxCount {
		return nil, false
	}
	seen := make(map[string]struct{}, len(raw))
	out := make([]string, 0, len(raw))
	for _, key := range raw {
		if strings.TrimSpace(key) == "" || len(key) > maxOrderKeyBytes {
			return nil, false
		}
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, key)
	}
	return out, true
}

func sanitizePageOrder(po pageOrder) (pageOrder, bool) {
	var cleaned pageOrder
	if len(po.Types) > 0 {
		types, ok := sanitizeOrderKeys(po.Types, maxOrderTypesPerPage)
		if !ok {
			return pageOrder{}, false
		}
		cleaned.Types = types
	}
	if len(po.Items) > 0 {
		if len(po.Items) > maxOrderTypesPerPage {
			return pageOrder{}, false
		}
		cleaned.Items = make(map[string][]string, len(po.Items))
		for typeName, items := range po.Items {
			if strings.TrimSpace(typeName) == "" || len(typeName) > maxOrderKeyBytes {
				return pageOrder{}, false
			}
			cleanItems, ok := sanitizeOrderKeys(items, maxOrderItemsPerType)
			if !ok {
				return pageOrder{}, false
			}
			if len(cleanItems) > 0 {
				cleaned.Items[typeName] = cleanItems
			}
		}
		if len(cleaned.Items) == 0 {
			cleaned.Items = nil
		}
	}
	return cleaned, true
}

func filterOrderForPublic(pages map[string]pageOrder, recommendations map[string]bool) map[string]pageOrder {
	filtered := make(map[string]pageOrder, len(pages))
	for pageName, po := range pages {
		if pageName == "演示" {
			continue
		}
		if pageName == "我的" {
			// Public visitors see recommended items from "我的" on the "推荐" tab,
			// so only expose the ordering of items explicitly marked recommended.
			var pubPrivate pageOrder
			if len(po.Items) > 0 {
				items := make(map[string][]string)
				for typeName, list := range po.Items {
					var kept []string
					for _, key := range list {
						if recommendations[key] {
							kept = append(kept, key)
						}
					}
					if len(kept) > 0 {
						items[typeName] = kept
					}
				}
				if len(items) > 0 {
					pubPrivate.Items = items
				}
			}
			if len(pubPrivate.Items) > 0 {
				filtered[pageName] = pubPrivate
			}
			continue
		}
		if pageName == "推荐" {
			var pubPO pageOrder
			if len(po.Types) > 0 {
				for _, t := range po.Types {
					if t != "演示" {
						pubPO.Types = append(pubPO.Types, t)
					}
				}
			}
			if len(po.Items) > 0 {
				items := make(map[string][]string, len(po.Items))
				for t, list := range po.Items {
					if t != "演示" {
						items[t] = append([]string(nil), list...)
					}
				}
				if len(items) > 0 {
					pubPO.Items = items
				}
			}
			if len(pubPO.Types) > 0 || len(pubPO.Items) > 0 {
				filtered[pageName] = pubPO
			}
			continue
		}
		copyPO := pageOrder{}
		if len(po.Types) > 0 {
			copyPO.Types = append([]string(nil), po.Types...)
		}
		if len(po.Items) > 0 {
			copyPO.Items = make(map[string][]string, len(po.Items))
			for t, list := range po.Items {
				copyPO.Items[t] = append([]string(nil), list...)
			}
		}
		filtered[pageName] = copyPO
	}
	return filtered
}

func (a *app) loadOrderLocked() (map[string]pageOrder, error) {
	file := a.orderFilePath()
	data, err := os.ReadFile(file)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]pageOrder{}, nil
	}
	if err != nil {
		return nil, err
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return map[string]pageOrder{}, nil
	}

	var payload orderPayload
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, err
	}
	if payload.Pages == nil {
		return map[string]pageOrder{}, nil
	}
	return payload.Pages, nil
}

func (a *app) saveOrderLocked(pages map[string]pageOrder) error {
	file := a.orderFilePath()
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	if pages == nil {
		pages = map[string]pageOrder{}
	}
	data, err := json.MarshalIndent(orderPayload{Pages: pages}, "", "  ")
	if err != nil {
		return err
	}
	temp := file + ".tmp"
	if err := os.WriteFile(temp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(temp, file)
}

func (a *app) handleGetOrder(w http.ResponseWriter, r *http.Request) {
	authenticated := a.isAuthenticated(r)

	a.mu.Lock()
	pages, err := a.loadOrderLocked()
	var recommendations map[string]bool
	if err == nil && !authenticated {
		recommendations, err = a.loadRecommendationsLocked()
	}
	a.mu.Unlock()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "READ_FAILED", "Unable to read order.")
		return
	}

	if !authenticated {
		pages = filterOrderForPublic(pages, recommendations)
	}

	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, orderPayload{Pages: pages})
}

func (a *app) handlePatchOrder(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Page  string   `json:"page"`
		Types []string `json:"types"`
		Type  string   `json:"type"`
		Items []string `json:"items"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, maxOrderBodyBytes)).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request body.")
		return
	}
	if strings.TrimSpace(input.Page) == "" || len(input.Page) > maxOrderKeyBytes {
		writeError(w, http.StatusBadRequest, "INVALID_INPUT", "Page name is required.")
		return
	}

	hasTypes := input.Types != nil
	hasItems := input.Items != nil
	if !hasTypes && !hasItems {
		writeError(w, http.StatusBadRequest, "INVALID_INPUT", "Types or items list is required.")
		return
	}

	var cleanTypes []string
	if hasTypes {
		var ok bool
		cleanTypes, ok = sanitizeOrderKeys(input.Types, maxOrderTypesPerPage)
		if !ok {
			writeError(w, http.StatusBadRequest, "INVALID_INPUT", "Invalid types list.")
			return
		}
	}

	var cleanItems []string
	if hasItems {
		if strings.TrimSpace(input.Type) == "" || len(input.Type) > maxOrderKeyBytes {
			writeError(w, http.StatusBadRequest, "INVALID_INPUT", "Type name is required when updating items.")
			return
		}
		var ok bool
		cleanItems, ok = sanitizeOrderKeys(input.Items, maxOrderItemsPerType)
		if !ok {
			writeError(w, http.StatusBadRequest, "INVALID_INPUT", "Invalid items list.")
			return
		}
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	pages, err := a.loadOrderLocked()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "READ_FAILED", "Unable to read order.")
		return
	}

	po, exists := pages[input.Page]
	if !exists && len(pages) >= maxOrderPages {
		writeError(w, http.StatusBadRequest, "LIMIT_EXCEEDED", "Too many pages in order config.")
		return
	}

	if hasTypes {
		if len(cleanTypes) == 0 {
			po.Types = nil
		} else {
			po.Types = cleanTypes
		}
	}

	if hasItems {
		if po.Items == nil {
			po.Items = map[string][]string{}
		}
		if len(cleanItems) == 0 {
			delete(po.Items, input.Type)
		} else {
			if _, typeExists := po.Items[input.Type]; !typeExists && len(po.Items) >= maxOrderTypesPerPage {
				writeError(w, http.StatusBadRequest, "LIMIT_EXCEEDED", "Too many types in page order config.")
				return
			}
			po.Items[input.Type] = cleanItems
		}
		if len(po.Items) == 0 {
			po.Items = nil
		}
	}

	if len(po.Types) == 0 && len(po.Items) == 0 {
		delete(pages, input.Page)
	} else {
		pages[input.Page] = po
	}

	if err := a.saveOrderLocked(pages); err != nil {
		writeError(w, http.StatusInternalServerError, "SAVE_FAILED", "Unable to save order.")
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, orderPayload{Pages: pages})
}

func (a *app) handlePutOrder(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Pages map[string]pageOrder `json:"pages"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, maxOrderBodyBytes)).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request body.")
		return
	}
	if input.Pages == nil {
		writeError(w, http.StatusBadRequest, "INVALID_INPUT", "Pages object is required.")
		return
	}
	if len(input.Pages) > maxOrderPages {
		writeError(w, http.StatusBadRequest, "LIMIT_EXCEEDED", "Too many pages in order config.")
		return
	}

	cleaned := make(map[string]pageOrder, len(input.Pages))
	for pageName, po := range input.Pages {
		if strings.TrimSpace(pageName) == "" || len(pageName) > maxOrderKeyBytes {
			writeError(w, http.StatusBadRequest, "INVALID_INPUT", "Invalid page name.")
			return
		}
		cpo, ok := sanitizePageOrder(po)
		if !ok {
			writeError(w, http.StatusBadRequest, "INVALID_INPUT", "Invalid page order entry.")
			return
		}
		if len(cpo.Types) > 0 || len(cpo.Items) > 0 {
			cleaned[pageName] = cpo
		}
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	if err := a.saveOrderLocked(cleaned); err != nil {
		writeError(w, http.StatusInternalServerError, "SAVE_FAILED", "Unable to save order.")
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, orderPayload{Pages: cleaned})
}
