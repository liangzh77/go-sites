// Package textinfer is a small OpenAI-compatible chat client for host
// services. On the main server it talks to the local inference Unix socket
// provided by the keys service; elsewhere it reads the DEEPSEEK_* / OLLAMA_*
// account pair and routes by Beijing time via internal/aiprovider.
package textinfer

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/liangzh77/go-sites/internal/aiprovider"
)

// DefaultSocketPath is the inference broker socket on the main server.
const DefaultSocketPath = "/run/go-sites-inference.sock"

// Message is one chat message.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Client calls an OpenAI-compatible chat completions endpoint.
type Client struct {
	// SocketPath, when it points to an existing Unix socket, takes priority.
	SocketPath string
	// Now decides which upstream account is used in HTTP mode.
	Now func() time.Time
	// HTTPClient is optional.
	HTTPClient *http.Client
}

// FromEnv builds a client using INFERENCE_SOCKET (or the default socket when
// it exists) and, as a fallback, the DEEPSEEK_* / OLLAMA_* env pair.
func FromEnv() *Client {
	sock := strings.TrimSpace(os.Getenv("INFERENCE_SOCKET"))
	if sock == "" {
		if st, err := os.Stat(DefaultSocketPath); err == nil && st.Mode()&os.ModeSocket != 0 {
			sock = DefaultSocketPath
		}
	}
	return &Client{SocketPath: sock, Now: time.Now}
}

// socketUsable reports whether c.SocketPath is a real Unix socket.
func (c *Client) socketUsable() bool {
	if c == nil || strings.TrimSpace(c.SocketPath) == "" {
		return false
	}
	st, err := os.Stat(c.SocketPath)
	return err == nil && st.Mode()&os.ModeSocket != 0
}

// Available reports whether either the socket or an HTTP upstream is configured.
func (c *Client) Available() bool {
	if c == nil {
		return false
	}
	if c.socketUsable() {
		return true
	}
	return aiprovider.FromEnv().Active(c.now()).Configured()
}

func (c *Client) now() time.Time {
	if c != nil && c.Now != nil {
		return c.Now()
	}
	return time.Now()
}

type chatRequest struct {
	Model           string            `json:"model,omitempty"`
	Messages        []Message         `json:"messages"`
	MaxTokens       int               `json:"max_tokens,omitempty"`
	Thinking        map[string]string `json:"thinking,omitempty"`
	ReasoningEffort string            `json:"reasoning_effort,omitempty"`
}

type chatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

// Chat sends messages and returns the assistant text.
func (c *Client) Chat(ctx context.Context, messages []Message, maxTokens int) (string, error) {
	if len(messages) == 0 {
		return "", errors.New("缺少对话消息")
	}
	if c.socketUsable() {
		return c.chatSocket(ctx, messages)
	}
	active := aiprovider.FromEnv().Active(c.now())
	if !active.Configured() {
		return "", errors.New("未配置文本模型调用通道")
	}
	body := chatRequest{Model: active.Model, Messages: messages, MaxTokens: maxTokens}
	if active.Name == "DeepSeek" {
		body.Thinking = map[string]string{"type": "disabled"}
	} else {
		body.ReasoningEffort = "low"
	}
	return c.doChat(ctx, active.Endpoint(), active.APIKey, body)
}

func (c *Client) chatSocket(ctx context.Context, messages []Message) (string, error) {
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	tr := &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return dialer.DialContext(ctx, "unix", c.SocketPath)
		},
	}
	hc := &http.Client{Transport: tr, Timeout: 130 * time.Second}
	// The keys broker enforces a 125s write timeout and expects only messages.
	body := chatRequest{Messages: messages}
	return c.doChatWithClient(ctx, hc, "http://unix/v1/chat/completions", "", body)
}

func (c *Client) doChat(ctx context.Context, endpoint, apiKey string, body chatRequest) (string, error) {
	hc := c.HTTPClient
	if hc == nil {
		hc = &http.Client{Timeout: 130 * time.Second}
	}
	return c.doChatWithClient(ctx, hc, endpoint, apiKey, body)
}

func (c *Client) doChatWithClient(ctx context.Context, hc *http.Client, endpoint, apiKey string, body chatRequest) (string, error) {
	payload, err := json.Marshal(body)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}
	resp, err := hc.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", fmt.Errorf("文本模型请求失败: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return "", fmt.Errorf("读取文本模型响应失败: %w", err)
	}
	var parsed chatResponse
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &parsed)
	}
	if parsed.Error != nil && parsed.Error.Message != "" {
		return "", fmt.Errorf("文本模型调用失败 (HTTP %d): %s", resp.StatusCode, parsed.Error.Message)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg := strings.TrimSpace(string(raw))
		if len(msg) > 200 {
			msg = msg[:200]
		}
		return "", fmt.Errorf("文本模型调用失败 (HTTP %d): %s", resp.StatusCode, msg)
	}
	if len(parsed.Choices) == 0 || strings.TrimSpace(parsed.Choices[0].Message.Content) == "" {
		return "", errors.New("文本模型未返回有效内容")
	}
	return strings.TrimSpace(parsed.Choices[0].Message.Content), nil
}
