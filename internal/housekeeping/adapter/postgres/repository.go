package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vikram-towers/hotel-management/internal/housekeeping/application"
	"github.com/vikram-towers/hotel-management/internal/housekeeping/domain"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) ListTasks(ctx context.Context, status string) ([]domain.Task, error) {
	var args []any
	query := `
		SELECT t.id::text, t.room_id::text, rm.room_number, t.assigned_user_id::text,
		       COALESCE(u.full_name, ''), t.task_type, t.status, t.priority,
		       t.notes, t.completed_at, t.version, t.created_at, t.updated_at
		FROM housekeeping_tasks t
		JOIN rooms rm ON rm.id = t.room_id
		LEFT JOIN users u ON u.id = t.assigned_user_id
	`
	if status != "" {
		query += ` WHERE t.status = $1`
		args = append(args, status)
	}
	query += ` ORDER BY CASE t.status WHEN 'pending' THEN 1 WHEN 'in_progress' THEN 2 WHEN 'completed' THEN 3 ELSE 4 END, t.created_at DESC LIMIT 100`

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list housekeeping tasks: %w", err)
	}
	defer rows.Close()

	var out []domain.Task
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r *Repository) CreateTask(ctx context.Context, cmd application.CreateTaskCommand) (domain.Task, error) {
	var id string
	err := r.pool.QueryRow(ctx, `
		INSERT INTO housekeeping_tasks (room_id, assigned_user_id, task_type, status, priority, notes)
		VALUES ($1::uuid, $2::uuid, $3, 'pending', $4, $5)
		RETURNING id::text
	`, cmd.RoomID, cmd.AssignedUserID, string(cmd.TaskType), string(cmd.Priority), cmd.Notes).Scan(&id)
	if err != nil {
		return domain.Task{}, fmt.Errorf("create housekeeping task: %w", err)
	}
	return r.getTaskByID(ctx, id)
}

func (r *Repository) UpdateTask(ctx context.Context, cmd application.UpdateTaskCommand) (domain.Task, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Task{}, fmt.Errorf("begin update task tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var roomID string
	var currentVersion int
	err = tx.QueryRow(ctx, `SELECT room_id::text, version FROM housekeeping_tasks WHERE id = $1::uuid FOR UPDATE`, cmd.TaskID).Scan(&roomID, &currentVersion)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Task{}, domain.ErrTaskNotFound
	}
	if err != nil {
		return domain.Task{}, fmt.Errorf("lock housekeeping task: %w", err)
	}
	if currentVersion != cmd.ExpectedVersion {
		return domain.Task{}, domain.ErrConflict
	}

	var actorPtr *string
	if cmd.ActorUserID != "" {
		actorPtr = &cmd.ActorUserID
	}

	isCompleted := cmd.Status == domain.TaskCompleted || cmd.Status == domain.TaskInspected
	_, err = tx.Exec(ctx, `
		UPDATE housekeeping_tasks
		SET status = $2,
		    assigned_user_id = COALESCE($3::uuid, assigned_user_id),
		    notes = CASE WHEN $4 <> '' THEN $4 ELSE notes END,
		    completed_at = CASE WHEN $5 THEN COALESCE(completed_at, NOW()) ELSE completed_at END,
		    completed_by_user_id = CASE WHEN $5 THEN COALESCE(completed_by_user_id, $6::uuid) ELSE completed_by_user_id END,
		    version = version + 1,
		    updated_at = NOW()
		WHERE id = $1::uuid
	`, cmd.TaskID, string(cmd.Status), cmd.AssignedUserID, cmd.Notes, isCompleted, actorPtr)
	if err != nil {
		return domain.Task{}, fmt.Errorf("update housekeeping task: %w", err)
	}

	// Synchronize physical room operational status when housekeeping starts or completes.
	var nextRoomStatus string
	var reason string
	switch cmd.Status {
	case domain.TaskInProgress:
		nextRoomStatus = "cleaning"
		reason = "Housekeeping started"
	case domain.TaskCompleted:
		nextRoomStatus = "available"
		reason = "Housekeeping marked clean"
	case domain.TaskInspected:
		nextRoomStatus = "available"
		reason = "Housekeeping inspected"
	}

	if nextRoomStatus != "" {
		var prevStatus string
		if err := tx.QueryRow(ctx, `SELECT operational_status FROM rooms WHERE id = $1::uuid FOR UPDATE`, roomID).Scan(&prevStatus); err == nil {
			if prevStatus != "occupied" && prevStatus != "maintenance" && prevStatus != "out_of_service" && prevStatus != nextRoomStatus {
				_, _ = tx.Exec(ctx, `UPDATE rooms SET operational_status = $2, version = version + 1, updated_at = NOW() WHERE id = $1::uuid`, roomID, nextRoomStatus)
				_, _ = tx.Exec(ctx, `
					INSERT INTO room_status_history (room_id, previous_status, new_status, reason, changed_by_user_id)
					VALUES ($1::uuid, $2, $3, $4, $5::uuid)
				`, roomID, prevStatus, nextRoomStatus, reason, actorPtr)
			}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.Task{}, fmt.Errorf("commit update task tx: %w", err)
	}
	return r.getTaskByID(ctx, cmd.TaskID)
}

func (r *Repository) ListIssues(ctx context.Context, status string) ([]domain.MaintenanceIssue, error) {
	var args []any
	query := `
		SELECT m.id::text, m.room_id::text, rm.room_number, m.title, m.description,
		       m.severity, m.status, m.mark_out_of_service, m.reported_by_user_id::text,
		       m.resolved_at, m.version, m.created_at, m.updated_at
		FROM maintenance_issues m
		JOIN rooms rm ON rm.id = m.room_id
	`
	if status != "" {
		query += ` WHERE m.status = $1`
		args = append(args, status)
	}
	query += ` ORDER BY CASE m.status WHEN 'open' THEN 1 WHEN 'in_progress' THEN 2 ELSE 3 END, m.created_at DESC LIMIT 100`

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list maintenance issues: %w", err)
	}
	defer rows.Close()

	var out []domain.MaintenanceIssue
	for rows.Next() {
		iss, err := scanIssue(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, iss)
	}
	return out, rows.Err()
}

func (r *Repository) CreateIssue(ctx context.Context, cmd application.ReportIssueCommand) (domain.MaintenanceIssue, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.MaintenanceIssue{}, fmt.Errorf("begin create issue tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var actorPtr *string
	if cmd.ActorUserID != "" {
		actorPtr = &cmd.ActorUserID
	}

	var id string
	err = tx.QueryRow(ctx, `
		INSERT INTO maintenance_issues (room_id, title, description, severity, status, mark_out_of_service, reported_by_user_id)
		VALUES ($1::uuid, $2, $3, $4, 'open', $5, $6::uuid)
		RETURNING id::text
	`, cmd.RoomID, cmd.Title, cmd.Description, string(cmd.Severity), cmd.MarkOutOfService, actorPtr).Scan(&id)
	if err != nil {
		return domain.MaintenanceIssue{}, fmt.Errorf("insert maintenance issue: %w", err)
	}

	targetStatus := "maintenance"
	if cmd.MarkOutOfService {
		targetStatus = "out_of_service"
	}
	var prevStatus string
	if err := tx.QueryRow(ctx, `SELECT operational_status FROM rooms WHERE id = $1::uuid FOR UPDATE`, cmd.RoomID).Scan(&prevStatus); err == nil {
		if prevStatus != "occupied" {
			_, _ = tx.Exec(ctx, `UPDATE rooms SET operational_status = $2, version = version + 1, updated_at = NOW() WHERE id = $1::uuid`, cmd.RoomID, targetStatus)
			_, _ = tx.Exec(ctx, `
				INSERT INTO room_status_history (room_id, previous_status, new_status, reason, changed_by_user_id)
				VALUES ($1::uuid, $2, $3, $4, $5::uuid)
			`, cmd.RoomID, prevStatus, targetStatus, "Maintenance reported: "+cmd.Title, actorPtr)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.MaintenanceIssue{}, fmt.Errorf("commit create issue tx: %w", err)
	}
	return r.getIssueByID(ctx, id)
}

func (r *Repository) ResolveIssue(ctx context.Context, cmd application.ResolveIssueCommand) (domain.MaintenanceIssue, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.MaintenanceIssue{}, fmt.Errorf("begin resolve issue tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var roomID string
	var currentVersion int
	err = tx.QueryRow(ctx, `SELECT room_id::text, version FROM maintenance_issues WHERE id = $1::uuid FOR UPDATE`, cmd.IssueID).Scan(&roomID, &currentVersion)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.MaintenanceIssue{}, domain.ErrIssueNotFound
	}
	if err != nil {
		return domain.MaintenanceIssue{}, fmt.Errorf("lock issue: %w", err)
	}
	if currentVersion != cmd.ExpectedVersion {
		return domain.MaintenanceIssue{}, domain.ErrConflict
	}

	var actorPtr *string
	if cmd.ActorUserID != "" {
		actorPtr = &cmd.ActorUserID
	}

	_, err = tx.Exec(ctx, `
		UPDATE maintenance_issues
		SET status = 'resolved', resolved_by_user_id = $2::uuid, resolved_at = NOW(),
		    version = version + 1, updated_at = NOW()
		WHERE id = $1::uuid
	`, cmd.IssueID, actorPtr)
	if err != nil {
		return domain.MaintenanceIssue{}, fmt.Errorf("resolve issue: %w", err)
	}

	// If no other open issues remain on this room, move room from maintenance/out_of_service to dirty for cleaning.
	var openCount int
	_ = tx.QueryRow(ctx, `SELECT COUNT(*) FROM maintenance_issues WHERE room_id = $1::uuid AND status <> 'resolved'`, roomID).Scan(&openCount)
	if openCount == 0 {
		var prevStatus string
		if err := tx.QueryRow(ctx, `SELECT operational_status FROM rooms WHERE id = $1::uuid FOR UPDATE`, roomID).Scan(&prevStatus); err == nil {
			if prevStatus == "maintenance" || prevStatus == "out_of_service" {
				_, _ = tx.Exec(ctx, `UPDATE rooms SET operational_status = 'dirty', version = version + 1, updated_at = NOW() WHERE id = $1::uuid`, roomID)
				_, _ = tx.Exec(ctx, `
					INSERT INTO room_status_history (room_id, previous_status, new_status, reason, changed_by_user_id)
					VALUES ($1::uuid, $2, 'dirty', 'Maintenance resolved; awaiting cleaning', $3::uuid)
				`, roomID, prevStatus, actorPtr)
			}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.MaintenanceIssue{}, fmt.Errorf("commit resolve issue tx: %w", err)
	}
	return r.getIssueByID(ctx, cmd.IssueID)
}

func (r *Repository) getTaskByID(ctx context.Context, id string) (domain.Task, error) {
	return scanTask(r.pool.QueryRow(ctx, `
		SELECT t.id::text, t.room_id::text, rm.room_number, t.assigned_user_id::text,
		       COALESCE(u.full_name, ''), t.task_type, t.status, t.priority,
		       t.notes, t.completed_at, t.version, t.created_at, t.updated_at
		FROM housekeeping_tasks t
		JOIN rooms rm ON rm.id = t.room_id
		LEFT JOIN users u ON u.id = t.assigned_user_id
		WHERE t.id = $1::uuid
	`, id))
}

func (r *Repository) getIssueByID(ctx context.Context, id string) (domain.MaintenanceIssue, error) {
	return scanIssue(r.pool.QueryRow(ctx, `
		SELECT m.id::text, m.room_id::text, rm.room_number, m.title, m.description,
		       m.severity, m.status, m.mark_out_of_service, m.reported_by_user_id::text,
		       m.resolved_at, m.version, m.created_at, m.updated_at
		FROM maintenance_issues m
		JOIN rooms rm ON rm.id = m.room_id
		WHERE m.id = $1::uuid
	`, id))
}

func scanTask(row pgx.Row) (domain.Task, error) {
	var t domain.Task
	var taskType, status, priority string
	err := row.Scan(
		&t.ID, &t.RoomID, &t.RoomNumber, &t.AssignedUserID, &t.AssignedName,
		&taskType, &status, &priority, &t.Notes, &t.CompletedAt, &t.Version, &t.CreatedAt, &t.UpdatedAt,
	)
	t.TaskType = domain.TaskType(taskType)
	t.Status = domain.TaskStatus(status)
	t.Priority = domain.Priority(priority)
	return t, err
}

func scanIssue(row pgx.Row) (domain.MaintenanceIssue, error) {
	var m domain.MaintenanceIssue
	var severity, status string
	err := row.Scan(
		&m.ID, &m.RoomID, &m.RoomNumber, &m.Title, &m.Description,
		&severity, &status, &m.MarkOutOfService, &m.ReportedByUserID,
		&m.ResolvedAt, &m.Version, &m.CreatedAt, &m.UpdatedAt,
	)
	m.Severity = domain.Severity(severity)
	m.Status = domain.IssueStatus(status)
	return m, err
}
