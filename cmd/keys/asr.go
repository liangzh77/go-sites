package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
)

type asrCaller struct{}

const pcmLimit = 16000 * 2 * 120

// The private worker sends raw little-endian PCM. Build a fixed mono WAV here
// so callers cannot control file metadata, model, credentials or upstream URL.
func asrBody(pcm []byte) (*bytes.Buffer, string, error) {
	var body bytes.Buffer
	body.Grow(len(pcm) + 512)
	m := multipart.NewWriter(&body)
	part, err := m.CreateFormFile("file", "voice.wav")
	if err != nil {
		return nil, "", err
	}
	header := make([]byte, 44)
	copy(header, "RIFF....WAVEfmt ")
	binary.LittleEndian.PutUint32(header[4:], uint32(len(pcm)+36))
	binary.LittleEndian.PutUint32(header[16:], 16) // PCM format block
	binary.LittleEndian.PutUint16(header[20:], 1)  // linear PCM
	binary.LittleEndian.PutUint16(header[22:], 1)  // mono
	binary.LittleEndian.PutUint32(header[24:], 16000)
	binary.LittleEndian.PutUint32(header[28:], 32000)
	binary.LittleEndian.PutUint16(header[32:], 2)
	binary.LittleEndian.PutUint16(header[34:], 16)
	copy(header[36:], "data")
	binary.LittleEndian.PutUint32(header[40:], uint32(len(pcm)))
	if _, err = part.Write(header); err != nil {
		return nil, "", err
	}
	if _, err = part.Write(pcm); err != nil {
		return nil, "", err
	}
	if err = m.Close(); err != nil {
		return nil, "", err
	}
	return &body, m.FormDataContentType(), nil
}

func (a *app) localASR(w http.ResponseWriter, r *http.Request) {
	if r.Context().Value(asrCaller{}) != true {
		http.Error(w, "forbidden", 403)
		return
	}
	if r.Header.Get("Content-Type") != "application/octet-stream" || r.ContentLength < 2 || r.ContentLength > pcmLimit || r.ContentLength%2 != 0 {
		http.Error(w, "invalid audio", 400)
		return
	}
	g, e := a.store.grant()
	if e != nil || g.Night.Key == "" {
		http.Error(w, "unavailable", 428)
		return
	}
	select {
	case a.detector.sem <- struct{}{}:
		defer func() { <-a.detector.sem }()
	default:
		http.Error(w, "busy", 429)
		return
	}
	pcm, e := io.ReadAll(http.MaxBytesReader(w, r.Body, pcmLimit))
	if e != nil || int64(len(pcm)) != r.ContentLength {
		http.Error(w, "invalid audio", 400)
		return
	}
	p, key, e := a.store.providerCredential(g.Night.Key)
	base := strings.TrimRight(p.BaseURL, "/")
	if e != nil || p.PresetID != "deepseek" || p.AuthMode != authBearer || (base != "https://api.deepseek.com" && base != "https://api.deepseek.com/v1") {
		http.Error(w, "unavailable", 503)
		return
	}
	body, ct, e := asrBody(pcm)
	if e != nil {
		http.Error(w, "audio encoding failed", 500)
		return
	}
	req, e := http.NewRequestWithContext(r.Context(), http.MethodPost, "https://api.deepseek.com/v1/tools/asr", body)
	if e != nil {
		http.Error(w, "request failed", 500)
		return
	}
	req.Header.Set("Content-Type", ct)
	req.Header.Set("Authorization", "Bearer "+key)
	resp, e := a.detector.reviewClient.Do(req)
	if e != nil {
		http.Error(w, "upstream unavailable", 502)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode == 429 {
		http.Error(w, "busy", 429)
		return
	}
	var out struct {
		Text *string `json:"text"`
	}
	if resp.StatusCode != 200 || json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&out) != nil || out.Text == nil {
		http.Error(w, "transcription failed", 502)
		return
	}
	writeJSON(w, 200, out)
}
