package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type ProjectDTO struct {
	ID            string       `json:"id"`
	Title         string       `json:"title"`
	SkillID       string       `json:"skillId"`
	LatestVersion int          `json:"latestVersion"`
	CreatedAtUnix int64        `json:"createdAtUnix"`
	UpdatedAtUnix int64        `json:"updatedAtUnix"`
	Versions      []VersionDTO `json:"versions"`
}

type VersionDTO struct {
	JobID             string          `json:"jobId"`
	ProjectID         string          `json:"projectId"`
	VersionNum        int             `json:"versionNum"`
	BaseVersionNum    *int            `json:"baseVersionNum,omitempty"`
	SkillID           string          `json:"skillId"`
	ActionType        string          `json:"actionType"`
	Params            json.RawMessage `json:"params"`
	UserPrompt        string          `json:"userPrompt"`
	DocRelPath        string          `json:"docRelPath,omitempty"`
	Status            string          `json:"status"`
	ReservedCredits   int             `json:"reservedCredits"`
	Stage             string          `json:"stage"`
	Pct               int             `json:"pct"`
	Logs              []string        `json:"logs"`
	AgyConversationID string          `json:"agyConversationId,omitempty"`
	MainImageURL      string          `json:"mainImageUrl,omitempty"`
	ThumbURL          string          `json:"thumbUrl,omitempty"`
	SVGURL            string          `json:"svgUrl,omitempty"`
	PPTXURL           string          `json:"pptxUrl,omitempty"`
	CompiledPrompt    string          `json:"compiledPrompt,omitempty"`
	QAReport          json.RawMessage `json:"qaReport,omitempty"`
	Width             int             `json:"width,omitempty"`
	Height            int             `json:"height,omitempty"`
	ErrorMsg          string          `json:"errorMsg,omitempty"`
	CreatedAtUnix     int64           `json:"createdAtUnix"`
	CompletedAtUnix   int64           `json:"completedAtUnix,omitempty"`
}

type ClaimedJob struct {
	JobID          string          `json:"jobId"`
	ProjectID      string          `json:"projectId"`
	VersionNum     int             `json:"versionNum"`
	BaseVersionNum *int            `json:"baseVersionNum,omitempty"`
	BaseConvID     string          `json:"baseConvId,omitempty"`
	BaseImageFile  string          `json:"baseImageFile,omitempty"`
	BaseSVGFile    string          `json:"baseSvgFile,omitempty"`
	OwnerUserID    string          `json:"ownerUserId"`
	SkillID        string          `json:"skillId"`
	ActionType     string          `json:"actionType"`
	Title          string          `json:"title"`
	UserPrompt     string          `json:"userPrompt"`
	ParamsJSON     string          `json:"paramsJson"`
	DocRelPath     string          `json:"docRelPath,omitempty"`
	Params         json.RawMessage `json:"params,omitempty"`
}

type CreateProjectInput struct {
	JobID           string
	UserID          string
	DeviceID        string
	Title           string
	SkillID         string
	UserPrompt      string
	ParamsJSON      string
	DocRelPath      string
	ReservedCredits int
}

type CreateRevisionInput struct {
	JobID           string
	ProjectID       string
	BaseVersionNum  int
	UserID          string
	DeviceID        string
	UserPrompt      string
	ParamsJSON      string
	ReservedCredits int
}

type ExpiredJobRef struct {
	JobID       string
	OwnerUserID string
}

func (s *Store) CountUserActiveJobs(ctx context.Context, userID string) int {
	var n int
	_ = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM project_versions WHERE owner_user_id = ? AND status IN ('queued', 'running')`, userID).Scan(&n)
	return n
}

func (s *Store) ProjectOwnedByUser(ctx context.Context, projectID, userID string) bool {
	var owner string
	if err := s.db.QueryRowContext(ctx, `SELECT owner_user_id FROM projects WHERE id = ?`, projectID).Scan(&owner); err != nil {
		return false
	}
	return owner == userID
}

type CompleteJobInput struct {
	MainImageFile  string
	ThumbFile      string
	SVGFile        string
	PPTXFile       string
	CompiledPrompt string
	QAReportJSON   string
	AgyConvID      string
	Width          int
	Height         int
}

func (s *Store) CreateProjectAndEnqueue(ctx context.Context, in CreateProjectInput) (*ProjectDTO, *VersionDTO, error) {
	now := time.Now().Unix()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback()

	var activeCount int
	_ = tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM project_versions
		WHERE owner_user_id = ? AND status IN ('queued', 'running')`, in.UserID).Scan(&activeCount)
	if activeCount >= MaxActiveJobsPerUser {
		return nil, nil, ErrTooManyActiveJobs
	}

	projID := newID("proj")
	jobID := strings.TrimSpace(in.JobID)
	if jobID == "" {
		jobID = newID("job")
	}
	cost := in.ReservedCredits
	if cost <= 0 {
		cost = CreditsPerFigure
	}
	title := strings.TrimSpace(in.Title)
	if title == "" {
		title = truncateStr(strings.TrimSpace(in.UserPrompt), 48)
		if title == "" {
			title = "科研插画任务"
		}
	}
	params := strings.TrimSpace(in.ParamsJSON)
	if params == "" {
		params = "{}"
	}

	if !s.ExternalBilling {
		if err := holdCreditsTx(ctx, tx, in.UserID, in.DeviceID, jobID, cost,
			fmt.Sprintf("新建 %s 插画任务冻结 %d 积分", in.SkillID, cost), now); err != nil {
			return nil, nil, err
		}
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO projects (id, owner_user_id, owner_device_id, title, skill_id, latest_version, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, 1, ?, ?)`,
		projID, in.UserID, in.DeviceID, title, in.SkillID, now, now); err != nil {
		return nil, nil, err
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO project_versions (
			job_id, project_id, version_num, owner_user_id, skill_id, action_type,
			params_json, user_prompt, doc_rel_path, status, reserved_credits,
			stage, pct, logs_json, created_at, updated_at
		) VALUES (?, ?, 1, ?, ?, 'create', ?, ?, ?, 'queued', ?, '排队等待本机算力节点', 5, '["任务已入队，等待本机 Mac 算力节点领取..."]', ?, ?)`,
		jobID, projID, in.UserID, in.SkillID, params, in.UserPrompt, in.DocRelPath, cost, now, now); err != nil {
		return nil, nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, nil, err
	}

	ver := &VersionDTO{
		JobID:           jobID,
		ProjectID:       projID,
		VersionNum:      1,
		SkillID:         in.SkillID,
		ActionType:      "create",
		Params:          json.RawMessage(params),
		UserPrompt:      in.UserPrompt,
		DocRelPath:      in.DocRelPath,
		Status:          "queued",
		ReservedCredits: cost,
		Stage:           "排队等待本机算力节点",
		Pct:             5,
		Logs:            []string{"任务已入队，等待本机 Mac 算力节点领取..."},
		CreatedAtUnix:   now,
	}
	proj := &ProjectDTO{
		ID:            projID,
		Title:         title,
		SkillID:       in.SkillID,
		LatestVersion: 1,
		CreatedAtUnix: now,
		UpdatedAtUnix: now,
		Versions:      []VersionDTO{*ver},
	}
	return proj, ver, nil
}

func (s *Store) CreateRevisionAndEnqueue(ctx context.Context, in CreateRevisionInput) (*VersionDTO, error) {
	now := time.Now().Unix()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var ownerUID, skillID string
	var latestVer int
	err = tx.QueryRowContext(ctx, `SELECT owner_user_id, skill_id, latest_version FROM projects WHERE id = ?`, in.ProjectID).
		Scan(&ownerUID, &skillID, &latestVer)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if ownerUID != in.UserID {
		return nil, ErrNotFound
	}

	var activeCount int
	_ = tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM project_versions
		WHERE owner_user_id = ? AND status IN ('queued', 'running')`, in.UserID).Scan(&activeCount)
	if activeCount >= MaxActiveJobsPerUser {
		return nil, ErrTooManyActiveJobs
	}

	baseVer := in.BaseVersionNum
	if baseVer <= 0 || baseVer > latestVer {
		baseVer = latestVer
	}
	nextVer := latestVer + 1
	jobID := strings.TrimSpace(in.JobID)
	if jobID == "" {
		jobID = newID("job")
	}
	cost := in.ReservedCredits
	if cost <= 0 {
		cost = CreditsPerFigure
	}
	params := strings.TrimSpace(in.ParamsJSON)
	if params == "" {
		params = "{}"
	}

	if !s.ExternalBilling {
		if err := holdCreditsTx(ctx, tx, in.UserID, in.DeviceID, jobID, cost,
			fmt.Sprintf("微调修订 v%d→v%d 冻结 %d 积分", baseVer, nextVer, cost), now); err != nil {
			return nil, err
		}
	}

	if _, err := tx.ExecContext(ctx, `UPDATE projects SET latest_version = ?, updated_at = ? WHERE id = ?`, nextVer, now, in.ProjectID); err != nil {
		return nil, err
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO project_versions (
			job_id, project_id, version_num, base_version_num, owner_user_id, skill_id, action_type,
			params_json, user_prompt, status, reserved_credits, stage, pct, logs_json, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, 'revise', ?, ?, 'queued', ?, '排队等待本机算力节点', 5, '["微调任务已入队，等待本机 Mac 算力节点领取..."]', ?, ?)`,
		jobID, in.ProjectID, nextVer, baseVer, in.UserID, skillID, params, in.UserPrompt, cost, now, now); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	bv := baseVer
	return &VersionDTO{
		JobID:           jobID,
		ProjectID:       in.ProjectID,
		VersionNum:      nextVer,
		BaseVersionNum:  &bv,
		SkillID:         skillID,
		ActionType:      "revise",
		Params:          json.RawMessage(params),
		UserPrompt:      in.UserPrompt,
		Status:          "queued",
		ReservedCredits: cost,
		Stage:           "排队等待本机算力节点",
		Pct:             5,
		Logs:            []string{"微调任务已入队，等待本机 Mac 算力节点领取..."},
		CreatedAtUnix:   now,
	}, nil
}

func (s *Store) ListUserProjects(ctx context.Context, userID string) ([]ProjectDTO, error) {
	pRows, err := s.db.QueryContext(ctx, `
		SELECT id, title, skill_id, latest_version, created_at, updated_at
		FROM projects WHERE owner_user_id = ?
		ORDER BY updated_at DESC LIMIT 100`, userID)
	if err != nil {
		return []ProjectDTO{}, err
	}
	defer pRows.Close()

	projects := []ProjectDTO{}
	idxByID := map[string]int{}
	for pRows.Next() {
		var p ProjectDTO
		if err := pRows.Scan(&p.ID, &p.Title, &p.SkillID, &p.LatestVersion, &p.CreatedAtUnix, &p.UpdatedAtUnix); err != nil {
			return projects, err
		}
		p.Versions = []VersionDTO{}
		idxByID[p.ID] = len(projects)
		projects = append(projects, p)
	}
	if len(projects) == 0 {
		return projects, nil
	}

	vRows, err := s.db.QueryContext(ctx, `
		SELECT job_id, project_id, version_num, base_version_num, skill_id, action_type,
		       params_json, user_prompt, doc_rel_path, status, reserved_credits, stage, pct,
		       logs_json, agy_conversation_id, main_image_file, thumb_file, svg_file, pptx_file,
		       compiled_prompt, qa_report_json, width, height, error_msg, created_at, completed_at
		FROM project_versions
		WHERE owner_user_id = ?
		ORDER BY version_num DESC`, userID)
	if err != nil {
		return projects, err
	}
	defer vRows.Close()

	for vRows.Next() {
		v, err := scanVersionRow(vRows)
		if err != nil {
			continue
		}
		if idx, ok := idxByID[v.ProjectID]; ok {
			projects[idx].Versions = append(projects[idx].Versions, *v)
		}
	}
	return projects, nil
}

func scanVersionRow(sc interface{ Scan(dest ...any) error }) (*VersionDTO, error) {
	var v VersionDTO
	var baseVer sql.NullInt64
	var paramsStr, logsStr, mainFile, thumbFile, svgFile, pptxFile, qaStr string
	err := sc.Scan(
		&v.JobID, &v.ProjectID, &v.VersionNum, &baseVer, &v.SkillID, &v.ActionType,
		&paramsStr, &v.UserPrompt, &v.DocRelPath, &v.Status, &v.ReservedCredits, &v.Stage, &v.Pct,
		&logsStr, &v.AgyConversationID, &mainFile, &thumbFile, &svgFile, &pptxFile,
		&v.CompiledPrompt, &qaStr, &v.Width, &v.Height, &v.ErrorMsg, &v.CreatedAtUnix, &v.CompletedAtUnix,
	)
	if err != nil {
		return nil, err
	}
	if baseVer.Valid {
		bv := int(baseVer.Int64)
		v.BaseVersionNum = &bv
	}
	if paramsStr == "" {
		paramsStr = "{}"
	}
	v.Params = json.RawMessage(paramsStr)
	_ = json.Unmarshal([]byte(logsStr), &v.Logs)
	if v.Logs == nil {
		v.Logs = []string{}
	}
	if qaStr != "" {
		v.QAReport = json.RawMessage(qaStr)
	}
	if mainFile != "" {
		v.MainImageURL = "./media/output/" + mainFile
	}
	if thumbFile != "" {
		v.ThumbURL = "./media/output/" + thumbFile
	} else if mainFile != "" {
		v.ThumbURL = "./media/output/" + mainFile
	}
	if svgFile != "" {
		v.SVGURL = "./media/output/" + svgFile
	}
	if pptxFile != "" {
		v.PPTXURL = "./media/output/" + pptxFile
	}
	return &v, nil
}

func (s *Store) ClaimNextJob(ctx context.Context, workerID string, leaseTTL time.Duration) (*ClaimedJob, error) {
	now := time.Now().Unix()
	leaseExp := now + int64(leaseTTL.Seconds())

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var job ClaimedJob
	var baseVer sql.NullInt64
	err = tx.QueryRowContext(ctx, `
		SELECT v.job_id, v.project_id, v.version_num, v.base_version_num, v.owner_user_id,
		       v.skill_id, v.action_type, p.title, v.user_prompt, v.params_json, v.doc_rel_path
		FROM project_versions v
		JOIN projects p ON p.id = v.project_id
		WHERE v.cancel_requested = 0
		  AND (v.status = 'queued' OR (v.status = 'running' AND v.lease_expires_at < ? AND v.attempts < 2))
		ORDER BY v.created_at ASC
		LIMIT 1`, now).Scan(
		&job.JobID, &job.ProjectID, &job.VersionNum, &baseVer, &job.OwnerUserID,
		&job.SkillID, &job.ActionType, &job.Title, &job.UserPrompt, &job.ParamsJSON, &job.DocRelPath,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if baseVer.Valid {
		bv := int(baseVer.Int64)
		job.BaseVersionNum = &bv
		_ = tx.QueryRowContext(ctx, `
			SELECT agy_conversation_id, main_image_file, svg_file
			FROM project_versions
			WHERE project_id = ? AND version_num = ?`, job.ProjectID, bv).
			Scan(&job.BaseConvID, &job.BaseImageFile, &job.BaseSVGFile)
	}
	job.Params = json.RawMessage(job.ParamsJSON)

	_, err = tx.ExecContext(ctx, `
		UPDATE project_versions
		SET status = 'running', worker_id = ?, lease_expires_at = ?, attempts = attempts + 1,
		    stage = '1/4 科学结构拆解与规范编译', pct = 12, updated_at = ?
		WHERE job_id = ?`, workerID, leaseExp, now, job.JobID)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &job, nil
}

func (s *Store) UpdateJobProgress(ctx context.Context, workerID, jobID, stage string, pct int, agyConvID string, lines []string, leaseTTL time.Duration) (ownerUserID string, cancelReq bool, err error) {
	now := time.Now().Unix()
	leaseExp := now + int64(leaseTTL.Seconds())

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", false, err
	}
	defer tx.Rollback()

	var status, curLogs, curStage, curConv string
	var curPct, cancelInt int
	err = tx.QueryRowContext(ctx, `
		SELECT owner_user_id, status, stage, pct, logs_json, agy_conversation_id, cancel_requested
		FROM project_versions WHERE job_id = ?`, jobID).
		Scan(&ownerUserID, &status, &curStage, &curPct, &curLogs, &curConv, &cancelInt)
	if err == sql.ErrNoRows {
		return "", true, ErrNotFound
	}
	if err != nil {
		return "", false, err
	}
	if status != "running" && status != "queued" {
		return ownerUserID, true, ErrAlreadyTerminated
	}

	var logSlice []string
	_ = json.Unmarshal([]byte(curLogs), &logSlice)
	for _, ln := range lines {
		ln = strings.TrimSpace(ln)
		if ln != "" {
			logSlice = append(logSlice, ln)
		}
	}
	if len(logSlice) > 80 {
		logSlice = logSlice[len(logSlice)-80:]
	}
	logsBytes, _ := json.Marshal(logSlice)

	if stage == "" {
		stage = curStage
	}
	if pct < curPct {
		pct = curPct
	}
	if pct > 99 {
		pct = 99
	}
	if agyConvID == "" {
		agyConvID = curConv
	}

	_, err = tx.ExecContext(ctx, `
		UPDATE project_versions
		SET worker_id = ?, lease_expires_at = ?, stage = ?, pct = ?, logs_json = ?,
		    agy_conversation_id = ?, updated_at = ?
		WHERE job_id = ?`,
		workerID, leaseExp, stage, pct, string(logsBytes), agyConvID, now, jobID)
	if err != nil {
		return "", false, err
	}
	if err := tx.Commit(); err != nil {
		return "", false, err
	}
	return ownerUserID, cancelInt != 0, nil
}

func (s *Store) CompleteJob(ctx context.Context, jobID string, in CompleteJobInput) (ownerUserID string, ver *VersionDTO, err error) {
	now := time.Now().Unix()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", nil, err
	}
	defer tx.Rollback()

	var status, projID string
	var reserved int
	err = tx.QueryRowContext(ctx, `
		SELECT owner_user_id, project_id, status, reserved_credits
		FROM project_versions WHERE job_id = ?`, jobID).
		Scan(&ownerUserID, &projID, &status, &reserved)
	if err == sql.ErrNoRows {
		return "", nil, ErrNotFound
	}
	if err != nil {
		return "", nil, err
	}
	if status != "running" && status != "queued" {
		return ownerUserID, nil, ErrAlreadyTerminated
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE project_versions
		SET status = 'succeeded', stage = '已完成', pct = 100,
		    main_image_file = ?, thumb_file = ?, svg_file = ?, pptx_file = ?,
		    compiled_prompt = ?, qa_report_json = ?, agy_conversation_id = COALESCE(NULLIF(?, ''), agy_conversation_id),
		    width = ?, height = ?, updated_at = ?, completed_at = ?
		WHERE job_id = ?`,
		in.MainImageFile, in.ThumbFile, in.SVGFile, in.PPTXFile,
		in.CompiledPrompt, in.QAReportJSON, in.AgyConvID,
		in.Width, in.Height, now, now, jobID); err != nil {
		return "", nil, err
	}
	_, _ = tx.ExecContext(ctx, `UPDATE projects SET updated_at = ? WHERE id = ?`, now, projID)

	if !s.ExternalBilling && reserved > 0 {
		if err := settleCreditsTx(ctx, tx, ownerUserID, jobID, reserved,
			fmt.Sprintf("科研插画生成完成结算 %d 积分", reserved), now); err != nil {
			return "", nil, err
		}
	}

	row := tx.QueryRowContext(ctx, `
		SELECT job_id, project_id, version_num, base_version_num, skill_id, action_type,
		       params_json, user_prompt, doc_rel_path, status, reserved_credits, stage, pct,
		       logs_json, agy_conversation_id, main_image_file, thumb_file, svg_file, pptx_file,
		       compiled_prompt, qa_report_json, width, height, error_msg, created_at, completed_at
		FROM project_versions WHERE job_id = ?`, jobID)
	ver, err = scanVersionRow(row)
	if err != nil {
		return "", nil, err
	}
	if err := tx.Commit(); err != nil {
		return "", nil, err
	}
	return ownerUserID, ver, nil
}

func (s *Store) FailJob(ctx context.Context, jobID, errMsg string) (ownerUserID string, err error) {
	now := time.Now().Unix()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()

	var status string
	var reserved int
	err = tx.QueryRowContext(ctx, `
		SELECT owner_user_id, status, reserved_credits FROM project_versions WHERE job_id = ?`, jobID).
		Scan(&ownerUserID, &status, &reserved)
	if err == sql.ErrNoRows {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	if status != "running" && status != "queued" {
		return ownerUserID, nil
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE project_versions
		SET status = 'failed', stage = '生成失败', error_msg = ?, updated_at = ?, completed_at = ?
		WHERE job_id = ?`, truncateStr(errMsg, 600), now, now, jobID); err != nil {
		return "", err
	}
	if !s.ExternalBilling && reserved > 0 {
		if err := refundCreditsTx(ctx, tx, ownerUserID, jobID, reserved,
			fmt.Sprintf("生成失败全额退回 %d 积分", reserved), now); err != nil {
			return "", err
		}
	}
	return ownerUserID, tx.Commit()
}

func (s *Store) CancelJob(ctx context.Context, jobID, requesterUserID string, isAdmin bool) (ownerUserID string, err error) {
	now := time.Now().Unix()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()

	var status string
	var reserved int
	err = tx.QueryRowContext(ctx, `
		SELECT owner_user_id, status, reserved_credits FROM project_versions WHERE job_id = ?`, jobID).
		Scan(&ownerUserID, &status, &reserved)
	if err == sql.ErrNoRows {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	if !isAdmin && ownerUserID != requesterUserID {
		return "", ErrNotFound
	}
	if status != "queued" && status != "running" {
		return ownerUserID, ErrAlreadyTerminated
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE project_versions
		SET status = 'canceled', cancel_requested = 1, stage = '已取消', error_msg = '用户取消任务',
		    updated_at = ?, completed_at = ?
		WHERE job_id = ?`, now, now, jobID); err != nil {
		return "", err
	}
	if !s.ExternalBilling && reserved > 0 {
		if err := refundCreditsTx(ctx, tx, ownerUserID, jobID, reserved,
			fmt.Sprintf("取消任务全额退回 %d 积分", reserved), now); err != nil {
			return "", err
		}
	}
	return ownerUserID, tx.Commit()
}

func (s *Store) FailExpiredJobs(ctx context.Context) ([]ExpiredJobRef, error) {
	now := time.Now().Unix()
	rows, err := s.db.QueryContext(ctx, `
		SELECT job_id FROM project_versions
		WHERE status = 'running' AND lease_expires_at < ? AND attempts >= 2`, now)
	if err != nil {
		return nil, err
	}
	var ids []string
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil {
			ids = append(ids, id)
		}
	}
	rows.Close()

	var failed []ExpiredJobRef
	for _, id := range ids {
		if uid, err := s.FailJob(ctx, id, "算力节点执行超时或失联，已自动退回积分"); err == nil && uid != "" {
			failed = append(failed, ExpiredJobRef{JobID: id, OwnerUserID: uid})
		}
	}
	return failed, nil
}
