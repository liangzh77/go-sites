package main

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/liangzh77/go-sites/internal/collegehub"
)

type SSEEvent struct {
	Type    string `json:"type"`
	Payload any    `json:"payload"`
}

type Coordinator struct {
	store         *Store
	CollegeHub    *collegehub.Client
	maxConcurrent int
	leaseTTL      time.Duration

	mu          sync.Mutex
	pollWakeCh  chan struct{}
	subscribers map[string]map[chan []byte]struct{} // userID -> subscriber channels
	workerSeen  map[string]time.Time
}

func NewCoordinator(st *Store, maxConcurrent int, leaseTTL time.Duration) *Coordinator {
	if maxConcurrent <= 0 {
		maxConcurrent = 3
	}
	if leaseTTL <= 0 {
		leaseTTL = 180 * time.Second
	}
	return &Coordinator{
		store:         st,
		maxConcurrent: maxConcurrent,
		leaseTTL:      leaseTTL,
		pollWakeCh:    make(chan struct{}),
		subscribers:   map[string]map[chan []byte]struct{}{},
		workerSeen:    map[string]time.Time{},
	}
}

func (c *Coordinator) NotifyNewJob() {
	c.mu.Lock()
	close(c.pollWakeCh)
	c.pollWakeCh = make(chan struct{})
	c.mu.Unlock()
}

func (c *Coordinator) RecordWorkerHeartbeat(workerID string) {
	if workerID == "" {
		workerID = "mac-worker"
	}
	c.mu.Lock()
	c.workerSeen[workerID] = time.Now()
	c.mu.Unlock()
}

func (c *Coordinator) WorkerOnline() (bool, int) {
	cutoff := time.Now().Add(-75 * time.Second)
	c.mu.Lock()
	defer c.mu.Unlock()
	n := 0
	for _, t := range c.workerSeen {
		if t.After(cutoff) {
			n++
		}
	}
	return n > 0, n
}

func (c *Coordinator) PollForJob(ctx context.Context, workerID string, maxConc, runningSlots int, wait time.Duration) (*ClaimedJob, error) {
	c.RecordWorkerHeartbeat(workerID)
	if wait <= 0 {
		wait = 20 * time.Second
	}
	deadline := time.Now().Add(wait)
	for {
		if maxConc <= 0 || runningSlots < maxConc {
			job, err := c.store.ClaimNextJob(ctx, workerID, c.leaseTTL)
			if err != nil {
				return nil, err
			}
			if job != nil {
				c.Broadcast(job.OwnerUserID, SSEEvent{
					Type: "job_progress",
					Payload: map[string]any{
						"jobId":     job.JobID,
						"projectId": job.ProjectID,
						"status":    "running",
						"stage":     "1/4 科学结构拆解与规范编译",
						"pct":       12,
					},
				})
				return job, nil
			}
		}

		rem := time.Until(deadline)
		if rem <= 0 {
			return nil, nil
		}

		c.mu.Lock()
		ch := c.pollWakeCh
		c.mu.Unlock()

		timer := time.NewTimer(rem)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, ctx.Err()
		case <-ch:
			timer.Stop()
		case <-timer.C:
			return nil, nil
		}
	}
}

func (c *Coordinator) ReportProgress(ctx context.Context, workerID, jobID, stage string, pct int, agyConvID string, lines []string) (bool, error) {
	c.RecordWorkerHeartbeat(workerID)
	uid, cancelReq, err := c.store.UpdateJobProgress(ctx, workerID, jobID, stage, pct, agyConvID, lines, c.leaseTTL)
	if err != nil {
		return cancelReq, err
	}
	c.Broadcast(uid, SSEEvent{
		Type: "job_progress",
		Payload: map[string]any{
			"jobId":  jobID,
			"status": "running",
			"stage":  stage,
			"pct":    pct,
			"lines":  lines,
		},
	})
	return cancelReq, nil
}

func (c *Coordinator) ReportComplete(ctx context.Context, jobID string, in CompleteJobInput) (*VersionDTO, error) {
	uid, ver, err := c.store.CompleteJob(ctx, jobID, in)
	if err != nil {
		return nil, err
	}
	if c.CollegeHub != nil {
		_, _ = c.CollegeHub.Settle(context.Background(), "figure-studio:"+jobID, "科研插画生成完成")
	}
	c.Broadcast(uid, SSEEvent{
		Type:    "job_complete",
		Payload: ver,
	})
	return ver, nil
}

func (c *Coordinator) ReportFail(ctx context.Context, jobID, errMsg string) error {
	uid, err := c.store.FailJob(ctx, jobID, errMsg)
	if err != nil {
		return err
	}
	if c.CollegeHub != nil {
		_, _ = c.CollegeHub.Release(context.Background(), "figure-studio:"+jobID, errMsg)
	}
	c.Broadcast(uid, SSEEvent{
		Type: "job_failed",
		Payload: map[string]any{
			"jobId":    jobID,
			"errorMsg": errMsg,
		},
	})
	return nil
}

func (c *Coordinator) Subscribe(userID string) (chan []byte, func()) {
	ch := make(chan []byte, 32)
	c.mu.Lock()
	if c.subscribers[userID] == nil {
		c.subscribers[userID] = map[chan []byte]struct{}{}
	}
	c.subscribers[userID][ch] = struct{}{}
	c.mu.Unlock()

	return ch, func() {
		c.mu.Lock()
		if m := c.subscribers[userID]; m != nil {
			delete(m, ch)
			if len(m) == 0 {
				delete(c.subscribers, userID)
			}
		}
		c.mu.Unlock()
	}
}

func (c *Coordinator) Broadcast(userID string, ev SSEEvent) {
	if userID == "" {
		return
	}
	data, err := json.Marshal(ev)
	if err != nil {
		return
	}
	c.mu.Lock()
	subs := c.subscribers[userID]
	for ch := range subs {
		select {
		case ch <- data:
		default:
		}
	}
	c.mu.Unlock()
}

func (c *Coordinator) StartBackgroundMaintenance(ctx context.Context) {
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				expired, err := c.store.FailExpiredJobs(ctx)
				if err == nil {
					for _, ej := range expired {
						if c.CollegeHub != nil {
							_, _ = c.CollegeHub.Release(context.Background(), "figure-studio:"+ej.JobID, "算力节点超时未响应，自动退回积分")
						}
						c.Broadcast(ej.OwnerUserID, SSEEvent{
							Type:    "job_failed",
							Payload: map[string]any{"jobId": ej.JobID, "errorMsg": "算力节点超时未响应，已自动退回积分"},
						})
					}
				}
			}
		}
	}()
}
