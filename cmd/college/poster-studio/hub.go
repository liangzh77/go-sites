package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/liangzh77/go-sites/internal/collegehub"
)

var (
	reSensitiveHomePath = regexp.MustCompile(`(?:/private)?/(?:Users|home)/[A-Za-z0-9._-]+(?:/[^\s:'")]+)*`)
	reSensitiveTempPath = regexp.MustCompile(`(?:/private)?/var/folders/[^\s:'")]+`)
	reMDNSHostname      = regexp.MustCompile(`\b[A-Za-z0-9][A-Za-z0-9_-]*\.(?:local|lan)\b`)
)

// SanitizePublicText strips machine-specific hostnames, local user home paths, and temp paths
// before any log line or error string is stored or streamed to frontend clients.
func SanitizePublicText(s string) string {
	if s == "" {
		return ""
	}
	if host, err := os.Hostname(); err == nil && len(host) >= 3 {
		s = strings.ReplaceAll(s, host, "算力节点")
		if short := strings.Split(host, ".")[0]; len(short) >= 4 {
			s = strings.ReplaceAll(s, short, "算力节点")
		}
	}
	s = reMDNSHostname.ReplaceAllString(s, "算力节点")
	s = reSensitiveHomePath.ReplaceAllString(s, "<workspace>")
	s = reSensitiveTempPath.ReplaceAllString(s, "<temp>")
	return s
}

const maxLogRingSize = 400

type sseEvent struct {
	Name string
	Data []byte
}

type sseClient struct {
	actor ActorRef
	ch    chan sseEvent
}

type Broker struct {
	mu      sync.RWMutex
	clients map[*sseClient]struct{}
}

func NewBroker() *Broker {
	return &Broker{
		clients: make(map[*sseClient]struct{}),
	}
}

func (b *Broker) Subscribe(actor ActorRef) (*sseClient, func()) {
	c := &sseClient{
		actor: actor,
		ch:    make(chan sseEvent, 48),
	}
	b.mu.Lock()
	b.clients[c] = struct{}{}
	b.mu.Unlock()

	unsub := func() {
		b.mu.Lock()
		if _, ok := b.clients[c]; ok {
			delete(b.clients, c)
			close(c.ch)
		}
		b.mu.Unlock()
	}
	return c, unsub
}

func (b *Broker) Broadcast(event string, payload any) {
	data, err := json.Marshal(payload)
	if err != nil {
		return
	}
	ev := sseEvent{Name: event, Data: data}
	b.mu.RLock()
	for c := range b.clients {
		select {
		case c.ch <- ev:
		default:
		}
	}
	b.mu.RUnlock()
}

func (b *Broker) BroadcastToOwner(ownerUserID, ownerDeviceID, event string, payload any) {
	data, err := json.Marshal(payload)
	if err != nil {
		return
	}
	ev := sseEvent{Name: event, Data: data}
	b.mu.RLock()
	for c := range b.clients {
		if c.actor.IsAdmin || (ownerUserID == "" && ownerDeviceID == "") || ActorOwnsJob(c.actor, ownerUserID, ownerDeviceID) {
			select {
			case c.ch <- ev:
			default:
			}
		}
	}
	b.mu.RUnlock()
}

type WorkerStatus struct {
	Online        bool   `json:"online"`
	WorkerID      string `json:"-"`
	MaxConcurrent int    `json:"maxConcurrent"`
	RunningSlots  int    `json:"runningSlots"`
	LastSeenUnix  int64  `json:"lastSeenUnix,omitempty"`
}

type JobSnapshotItem struct {
	ActiveJob
	Logs []string `json:"logs"`
}

type SnapshotPayload struct {
	Jobs          []JobSnapshotItem `json:"jobs"`
	Worker        WorkerStatus      `json:"worker"`
	ServerNowUnix int64             `json:"serverNowUnix"`
}

type jobOwner struct {
	userID   string
	deviceID string
}

type Coordinator struct {
	Store         *Store
	Broker        *Broker
	CollegeHub    *collegehub.Client
	MaxConcurrent int
	LeaseTTL      time.Duration

	mu           sync.Mutex
	logs         map[string][]string
	owners       map[string]jobOwner
	workerID     string
	workerMax    int
	workerRun    int
	workerSeen   time.Time
	workerOnline bool
	queueSignal  chan struct{}
}

func NewCoordinator(st *Store, maxConcurrent int, leaseTTL time.Duration) *Coordinator {
	if maxConcurrent < 1 {
		maxConcurrent = 3
	}
	if leaseTTL <= 0 {
		leaseTTL = 2 * time.Minute
	}
	return &Coordinator{
		Store:         st,
		Broker:        NewBroker(),
		MaxConcurrent: maxConcurrent,
		LeaseTTL:      leaseTTL,
		logs:          make(map[string][]string),
		owners:        make(map[string]jobOwner),
		workerMax:     maxConcurrent,
		queueSignal:   make(chan struct{}),
	}
}

func (c *Coordinator) NotifyQueue() {
	c.mu.Lock()
	close(c.queueSignal)
	c.queueSignal = make(chan struct{})
	c.mu.Unlock()
}

func (c *Coordinator) waitSignalCh() <-chan struct{} {
	c.mu.Lock()
	ch := c.queueSignal
	c.mu.Unlock()
	return ch
}

func (c *Coordinator) RecordWorkerHeartbeat(workerID string, maxConc, runningSlots int) {
	c.mu.Lock()
	wasOnline := c.workerOnline
	prevRun := c.workerRun
	c.workerID = workerID
	if maxConc > 0 {
		c.workerMax = maxConc
	}
	c.workerRun = runningSlots
	c.workerSeen = time.Now()
	c.workerOnline = true
	status := c.workerStatusLocked()
	c.mu.Unlock()

	if !wasOnline || prevRun != runningSlots {
		c.Broker.Broadcast("worker_status", status)
	}
}

func (c *Coordinator) WorkerStatus() WorkerStatus {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.workerStatusLocked()
}

func (c *Coordinator) workerStatusLocked() WorkerStatus {
	online := c.workerOnline && !c.workerSeen.IsZero() && time.Since(c.workerSeen) < 45*time.Second
	maxC := c.workerMax
	if maxC <= 0 {
		maxC = c.MaxConcurrent
	}
	var seenUnix int64
	if !c.workerSeen.IsZero() {
		seenUnix = c.workerSeen.Unix()
	}
	return WorkerStatus{
		Online:        online,
		WorkerID:      c.workerID,
		MaxConcurrent: maxC,
		RunningSlots:  c.workerRun,
		LastSeenUnix:  seenUnix,
	}
}

func (c *Coordinator) resolveOwner(ctx context.Context, jobID string) jobOwner {
	c.mu.Lock()
	ow, ok := c.owners[jobID]
	c.mu.Unlock()
	if ok {
		return ow
	}
	uid, did := c.Store.GetJobOwner(ctx, jobID)
	ow = jobOwner{userID: uid, deviceID: did}
	if uid != "" || did != "" {
		c.mu.Lock()
		c.owners[jobID] = ow
		c.mu.Unlock()
	}
	return ow
}

func (c *Coordinator) AppendLogs(jobID string, lines []string) {
	if len(lines) == 0 {
		return
	}
	cleanLines := make([]string, 0, len(lines))
	for _, raw := range lines {
		t := strings.TrimSpace(SanitizePublicText(raw))
		if t != "" {
			cleanLines = append(cleanLines, t)
		}
	}
	if len(cleanLines) == 0 {
		return
	}
	c.mu.Lock()
	buf := append(c.logs[jobID], cleanLines...)
	if len(buf) > maxLogRingSize {
		buf = buf[len(buf)-maxLogRingSize:]
	}
	c.logs[jobID] = buf
	ow, hasOw := c.owners[jobID]
	c.mu.Unlock()

	if !hasOw {
		ow = c.resolveOwner(context.Background(), jobID)
	}
	for _, line := range cleanLines {
		c.Broker.BroadcastToOwner(ow.userID, ow.deviceID, "job_log", map[string]any{
			"jobId": jobID,
			"line":  line,
		})
	}
}

func (c *Coordinator) clearLogs(jobID string) {
	c.mu.Lock()
	delete(c.logs, jobID)
	delete(c.owners, jobID)
	c.mu.Unlock()
}

func (c *Coordinator) SnapshotForActor(ctx context.Context, actor ActorRef) SnapshotPayload {
	active, _ := c.Store.ListActiveJobs(ctx)
	c.mu.Lock()
	items := make([]JobSnapshotItem, 0, len(active))
	for _, j := range active {
		if !actor.IsAdmin && (j.OwnerUserID != "" || j.OwnerDeviceID != "") && !ActorOwnsJob(actor, j.OwnerUserID, j.OwnerDeviceID) {
			continue
		}
		l := c.logs[j.JobID]
		cp := make([]string, len(l))
		copy(cp, l)
		items = append(items, JobSnapshotItem{
			ActiveJob: j,
			Logs:      cp,
		})
	}
	ws := c.workerStatusLocked()
	c.mu.Unlock()
	return SnapshotPayload{
		Jobs:          items,
		Worker:        ws,
		ServerNowUnix: time.Now().Unix(),
	}
}

func (c *Coordinator) OnJobQueued(job *ActiveJob) {
	if job == nil {
		return
	}
	c.mu.Lock()
	c.owners[job.JobID] = jobOwner{userID: job.OwnerUserID, deviceID: job.OwnerDeviceID}
	c.mu.Unlock()

	c.AppendLogs(job.JobID, []string{"[queue] 任务已入队 · " + job.Prompt})
	c.Broker.BroadcastToOwner(job.OwnerUserID, job.OwnerDeviceID, "job_upsert", job)
	c.NotifyQueue()
}

func (c *Coordinator) PollForJob(ctx context.Context, workerID string, maxConc, runningSlots int, waitDur time.Duration) (*ClaimedJob, error) {
	c.RecordWorkerHeartbeat(workerID, maxConc, runningSlots)
	if waitDur <= 0 {
		waitDur = 15 * time.Second
	}
	deadline := time.Now().Add(waitDur)

	for {
		sigCh := c.waitSignalCh()
		claimed, aj, err := c.Store.ClaimNextJob(ctx, workerID, c.LeaseTTL)
		if err != nil {
			return nil, err
		}
		if claimed != nil {
			c.RecordWorkerHeartbeat(workerID, maxConc, runningSlots+1)
			c.AppendLogs(claimed.JobID, []string{"[worker] 排版算力节点已接单，开始编译生成海报..."})
			if aj != nil {
				c.Broker.BroadcastToOwner(aj.OwnerUserID, aj.OwnerDeviceID, "job_upsert", aj)
			}
			return claimed, nil
		}

		rem := time.Until(deadline)
		if rem <= 0 {
			return nil, nil
		}
		timer := time.NewTimer(rem)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, ctx.Err()
		case <-sigCh:
			timer.Stop()
		case <-timer.C:
			return nil, nil
		}
	}
}

func (c *Coordinator) ReportProgress(ctx context.Context, workerID, jobID, stage string, pct int, agyConvID string, lines []string) (bool, error) {
	aj, cancelReq, err := c.Store.UpdateJobProgress(ctx, workerID, jobID, stage, pct, agyConvID, c.LeaseTTL)
	if err != nil {
		return cancelReq, err
	}
	if len(lines) > 0 {
		c.AppendLogs(jobID, lines)
	}
	if aj != nil {
		c.Broker.BroadcastToOwner(aj.OwnerUserID, aj.OwnerDeviceID, "job_upsert", aj)
	}
	return cancelReq, nil
}

func (c *Coordinator) ReportComplete(ctx context.Context, jobID string, in CompleteJobInput) (*VersionDTO, error) {
	ver, owUser, owDev, err := c.Store.CompleteJob(ctx, jobID, in)
	if err != nil {
		return nil, err
	}
	if c.CollegeHub != nil {
		_, _ = c.CollegeHub.Settle(context.Background(), "poster-studio:"+jobID, "学术海报编译完成（含 PDF 与源码包）")
	}
	c.Broker.BroadcastToOwner(owUser, owDev, "job_finished", map[string]any{
		"jobId":     jobID,
		"projectId": ver.ProjectID,
		"status":    "succeeded",
		"version":   ver,
	})
	c.clearLogs(jobID)
	return ver, nil
}

func (c *Coordinator) ReportFail(ctx context.Context, jobID, errMsg string) error {
	cleanErr := SanitizePublicText(errMsg)
	projID, owUser, owDev, err := c.Store.FailJob(ctx, jobID, cleanErr)
	if err != nil {
		return err
	}
	if c.CollegeHub != nil {
		_, _ = c.CollegeHub.Release(context.Background(), "poster-studio:"+jobID, cleanErr)
	}
	c.Broker.BroadcastToOwner(owUser, owDev, "job_finished", map[string]any{
		"jobId":     jobID,
		"projectId": projID,
		"status":    "failed",
		"errorMsg":  cleanErr,
	})
	c.clearLogs(jobID)
	return nil
}

func (c *Coordinator) CancelJob(ctx context.Context, jobID string, actor ActorRef) error {
	projID, owUser, owDev, err := c.Store.RequestCancelJob(ctx, jobID, actor)
	if err != nil {
		return err
	}
	if c.CollegeHub != nil {
		_, _ = c.CollegeHub.Release(context.Background(), "poster-studio:"+jobID, "用户取消海报任务")
	}
	c.Broker.BroadcastToOwner(owUser, owDev, "job_finished", map[string]any{
		"jobId":     jobID,
		"projectId": projID,
		"status":    "canceled",
	})
	c.clearLogs(jobID)
	return nil
}

func (c *Coordinator) StartBackgroundMaintenance(ctx context.Context) {
	go func() {
		ticker := time.NewTicker(20 * time.Second)
		defer ticker.Stop()
		var lastOnline bool
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				requeued, failed := c.Store.SweepExpiredLeases(ctx)
				if requeued > 0 {
					c.NotifyQueue()
				}
				for _, jid := range failed {
					if c.CollegeHub != nil {
						_, _ = c.CollegeHub.Release(context.Background(), "poster-studio:"+jid, "渲染节点心跳超时，自动退回积分")
					}
					ow := c.resolveOwner(ctx, jid)
					c.Broker.BroadcastToOwner(ow.userID, ow.deviceID, "job_finished", map[string]any{
						"jobId":    jid,
						"status":   "failed",
						"errorMsg": "渲染节点心跳超时，积分已退回",
					})
					c.clearLogs(jid)
				}
				ws := c.WorkerStatus()
				if ws.Online != lastOnline {
					lastOnline = ws.Online
					c.Broker.Broadcast("worker_status", ws)
				}
			}
		}
	}()
}

func writeSSE(w http.ResponseWriter, flusher http.Flusher, event string, data []byte) error {
	if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, data); err != nil {
		return err
	}
	flusher.Flush()
	return nil
}
