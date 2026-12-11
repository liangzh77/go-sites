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
	maxRecommendationBodyBytes = 256 << 10
	maxRecommendationEntries   = 5000
	maxRecommendationKeyBytes  = 1024
)

type recommendationsPayload struct {
	Overrides map[string]bool `json:"overrides"`
}

func (a *app) recommendationsFilePath() string {
	return filepath.Join(a.dataDir, "recommendations.json")
}

func (a *app) loadRecommendationsLocked() (map[string]bool, error) {
	file := a.recommendationsFilePath()
	data, err := os.ReadFile(file)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]bool{}, nil
	}
	if err != nil {
		return nil, err
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return map[string]bool{}, nil
	}

	var payload recommendationsPayload
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, err
	}
	if payload.Overrides == nil {
		return map[string]bool{}, nil
	}
	return payload.Overrides, nil
}

func (a *app) saveRecommendationsLocked(overrides map[string]bool) error {
	file := a.recommendationsFilePath()
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	if overrides == nil {
		overrides = map[string]bool{}
	}
	data, err := json.MarshalIndent(recommendationsPayload{Overrides: overrides}, "", "  ")
	if err != nil {
		return err
	}
	temp := file + ".tmp"
	if err := os.WriteFile(temp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(temp, file)
}

func (a *app) handleGetRecommendations(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	overrides, err := a.loadRecommendationsLocked()
	a.mu.Unlock()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "READ_FAILED", "Unable to read recommendations.")
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, recommendationsPayload{Overrides: overrides})
}

func (a *app) handlePatchRecommendation(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Key         string `json:"key"`
		Recommended *bool  `json:"recommended"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, maxRecommendationBodyBytes)).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request body.")
		return
	}
	if strings.TrimSpace(input.Key) == "" || len(input.Key) > maxRecommendationKeyBytes || input.Recommended == nil {
		writeError(w, http.StatusBadRequest, "INVALID_INPUT", "Key and recommended boolean are required.")
		return
	}
	key := input.Key

	a.mu.Lock()
	defer a.mu.Unlock()

	overrides, err := a.loadRecommendationsLocked()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "READ_FAILED", "Unable to read recommendations.")
		return
	}
	if _, exists := overrides[key]; !exists && len(overrides) >= maxRecommendationEntries {
		writeError(w, http.StatusBadRequest, "LIMIT_EXCEEDED", "Too many recommendation overrides.")
		return
	}
	overrides[key] = *input.Recommended
	if err := a.saveRecommendationsLocked(overrides); err != nil {
		writeError(w, http.StatusInternalServerError, "SAVE_FAILED", "Unable to save recommendations.")
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, recommendationsPayload{Overrides: overrides})
}

func (a *app) handlePutRecommendations(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Overrides map[string]bool `json:"overrides"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, maxRecommendationBodyBytes)).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request body.")
		return
	}
	if input.Overrides == nil {
		writeError(w, http.StatusBadRequest, "INVALID_INPUT", "Overrides object is required.")
		return
	}
	if len(input.Overrides) > maxRecommendationEntries {
		writeError(w, http.StatusBadRequest, "LIMIT_EXCEEDED", "Too many recommendation overrides.")
		return
	}

	cleaned := make(map[string]bool, len(input.Overrides))
	for key, val := range input.Overrides {
		if strings.TrimSpace(key) == "" || len(key) > maxRecommendationKeyBytes {
			writeError(w, http.StatusBadRequest, "INVALID_INPUT", "Invalid recommendation key.")
			return
		}
		cleaned[key] = val
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	if err := a.saveRecommendationsLocked(cleaned); err != nil {
		writeError(w, http.StatusInternalServerError, "SAVE_FAILED", "Unable to save recommendations.")
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, recommendationsPayload{Overrides: cleaned})
}
