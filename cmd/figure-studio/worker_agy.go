package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

type AgyRunConfig struct {
	AgyBin      string
	Model       string
	WorkDir     string
	ConvMode    string // "new" | "resume"
	BaseConvID  string
	Prompt      string
	Timeout     time.Duration
	IdleTimeout time.Duration
	OnProgress  func(stage string, pct int, convID string, logLine string)
}

type AgyRunResult struct {
	ConversationID string
	ResponseText   string
}

type agyStreamEnvelope struct {
	Event          string         `json:"event"`
	Type           string         `json:"type"`
	ConversationID string         `json:"conversation_id"`
	Message        string         `json:"message"`
	Text           string         `json:"text"`
	ToolName       string         `json:"tool_name"`
	Name           string         `json:"name"`
	Error          string         `json:"error"`
	StepUpdate     map[string]any `json:"step_update"`
	Result         *struct {
		ConversationID string `json:"conversation_id"`
		Status         string `json:"status"`
		Response       string `json:"response"`
		Error          string `json:"error"`
	} `json:"result"`
}

func RunAgy(ctx context.Context, cfg AgyRunConfig) (*AgyRunResult, error) {
	baseCtx := ctx
	if cfg.Timeout > 0 {
		var cancel context.CancelFunc
		baseCtx, cancel = context.WithTimeout(ctx, cfg.Timeout)
		defer cancel()
	}
	runCtx, cancelRun := context.WithCancel(baseCtx)
	defer cancelRun()

	argv := []string{
		"--model", cfg.Model,
		"--dangerously-skip-permissions",
		"--output-format", "stream-json",
	}
	if cfg.ConvMode == "resume" && strings.TrimSpace(cfg.BaseConvID) != "" {
		argv = append(argv, "--conversation", strings.TrimSpace(cfg.BaseConvID))
	}
	argv = append(argv, "-p", cfg.Prompt)

	cmd := exec.Command(cfg.AgyBin, argv...)
	cmd.Dir = cfg.WorkDir
	cmd.Env = os.Environ()
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start agy: %w", err)
	}

	pgid := cmd.Process.Pid
	doneCh := make(chan struct{})
	var killOnce sync.Once
	terminate := func() {
		killOnce.Do(func() {
			_ = syscall.Kill(-pgid, syscall.SIGTERM)
			timer := time.NewTimer(6 * time.Second)
			defer timer.Stop()
			select {
			case <-doneCh:
			case <-timer.C:
				_ = syscall.Kill(-pgid, syscall.SIGKILL)
			}
		})
	}
	go func() {
		select {
		case <-runCtx.Done():
			terminate()
		case <-doneCh:
		}
	}()

	var mu sync.Mutex
	res := &AgyRunResult{}
	curStage := "1/4 科学结构拆解与规范编译"
	curPct := 18
	var lastErr string

	emit := func(stage string, pct int, convID, line string) {
		mu.Lock()
		if convID != "" {
			res.ConversationID = convID
		}
		if pct > curPct {
			curPct = pct
		}
		if stage != "" {
			curStage = stage
		}
		st, p, cid := curStage, curPct, res.ConversationID
		mu.Unlock()
		if cfg.OnProgress != nil {
			cfg.OnProgress(st, p, cid, line)
		}
	}

	emit(curStage, curPct, "", fmt.Sprintf("[agy] 启动模型 %s（cwd=%s）", cfg.Model, filepath.Base(cfg.WorkDir)))

	var lastActiveNano atomic.Int64
	lastActiveNano.Store(time.Now().UnixNano())
	var idleTimedOut atomic.Bool

	if cfg.IdleTimeout > 0 {
		go func() {
			ticker := time.NewTicker(10 * time.Second)
			defer ticker.Stop()
			for {
				select {
				case <-doneCh:
					return
				case <-runCtx.Done():
					return
				case <-ticker.C:
					last := time.Unix(0, lastActiveNano.Load())
					if time.Since(last) >= cfg.IdleTimeout {
						idleTimedOut.Store(true)
						cancelRun()
						return
					}
				}
			}
		}()
	}

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		sc := bufio.NewScanner(stdout)
		sc.Buffer(make([]byte, 64<<10), 16<<20)
		for sc.Scan() {
			lastActiveNano.Store(time.Now().UnixNano())
			raw := strings.TrimSpace(sc.Text())
			if raw == "" {
				continue
			}
			var env agyStreamEnvelope
			if err := json.Unmarshal([]byte(raw), &env); err != nil {
				continue
			}
			cid := env.ConversationID
			if cid == "" && env.Result != nil {
				cid = env.Result.ConversationID
			}
			if env.Result != nil {
				mu.Lock()
				if env.Result.Response != "" {
					res.ResponseText = env.Result.Response
				}
				if env.Result.Error != "" {
					lastErr = env.Result.Error
				}
				mu.Unlock()
			}
			if env.Error != "" {
				mu.Lock()
				lastErr = env.Error
				mu.Unlock()
			}

			tool := strings.ToLower(env.ToolName + " " + env.Name + " " + env.Event + " " + env.Type)
			switch {
			case strings.Contains(tool, "invoke_subagent") || strings.Contains(tool, "image"):
				emit("2/4 核心图像 / 矢量组件生成", 52, cid, "[agy] 正在调用专业图像/矢量渲染引擎...")
			case strings.Contains(tool, "read_file"):
				emit("3/4 视觉准确性自检与缺陷修复", 78, cid, "[agy] 正在读取成图执行逐结构视觉质检...")
			case strings.Contains(tool, "write_file") || strings.Contains(tool, "run_command"):
				emit("", 65, cid, "[agy] 正在编译工程与打包产物...")
			default:
				if cid != "" {
					emit("", 0, cid, "")
				}
			}
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		sc := bufio.NewScanner(stderr)
		sc.Buffer(make([]byte, 32<<10), 2<<20)
		for sc.Scan() {
			lastActiveNano.Store(time.Now().UnixNano())
			ln := strings.TrimSpace(sc.Text())
			if ln != "" {
				emit("", 0, "", "[stderr] "+truncateStr(ln, 200))
			}
		}
	}()

	wg.Wait()
	waitErr := cmd.Wait()
	close(doneCh)

	if idleTimedOut.Load() {
		return res, fmt.Errorf("生成任务长时间无响应（超时 %s）", cfg.IdleTimeout)
	}
	if ctx.Err() != nil {
		return res, ctx.Err()
	}
	if waitErr != nil {
		if lastErr != "" {
			return res, fmt.Errorf("agy 执行失败: %s", lastErr)
		}
		return res, fmt.Errorf("agy 退出异常: %w", waitErr)
	}
	return res, nil
}
