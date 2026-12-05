package application

import (
	"context"
	"strings"

	"github.com/vikram-towers/hotel-management/internal/housekeeping/domain"
)

type CreateTaskCommand struct {
	RoomID         string
	AssignedUserID *string
	TaskType       domain.TaskType
	Priority       domain.Priority
	Notes          string
}

type UpdateTaskCommand struct {
	TaskID          string
	Status          domain.TaskStatus
	AssignedUserID  *string
	Notes           string
	ActorUserID     string
	ExpectedVersion int
}

type ReportIssueCommand struct {
	RoomID           string
	Title            string
	Description      string
	Severity         domain.Severity
	MarkOutOfService bool
	ActorUserID      string
}

type ResolveIssueCommand struct {
	IssueID         string
	ActorUserID     string
	ExpectedVersion int
}

type Repository interface {
	ListTasks(ctx context.Context, status string) ([]domain.Task, error)
	CreateTask(ctx context.Context, cmd CreateTaskCommand) (domain.Task, error)
	UpdateTask(ctx context.Context, cmd UpdateTaskCommand) (domain.Task, error)

	ListIssues(ctx context.Context, status string) ([]domain.MaintenanceIssue, error)
	CreateIssue(ctx context.Context, cmd ReportIssueCommand) (domain.MaintenanceIssue, error)
	ResolveIssue(ctx context.Context, cmd ResolveIssueCommand) (domain.MaintenanceIssue, error)
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ListTasks(ctx context.Context, status string) ([]domain.Task, error) {
	if status != "" && !domain.TaskStatus(status).IsValid() {
		return nil, domain.ErrInvalidInput
	}
	return s.repo.ListTasks(ctx, status)
}

func (s *Service) CreateTask(ctx context.Context, cmd CreateTaskCommand) (domain.Task, error) {
	if strings.TrimSpace(cmd.RoomID) == "" {
		return domain.Task{}, domain.ErrInvalidInput
	}
	if cmd.TaskType == "" {
		cmd.TaskType = domain.TaskCleaning
	}
	if cmd.Priority == "" {
		cmd.Priority = domain.PriorityNormal
	}
	if !cmd.TaskType.IsValid() || !cmd.Priority.IsValid() {
		return domain.Task{}, domain.ErrInvalidInput
	}
	cmd.Notes = strings.TrimSpace(cmd.Notes)
	return s.repo.CreateTask(ctx, cmd)
}

func (s *Service) UpdateTask(ctx context.Context, cmd UpdateTaskCommand) (domain.Task, error) {
	if strings.TrimSpace(cmd.TaskID) == "" || cmd.ExpectedVersion < 1 || !cmd.Status.IsValid() {
		return domain.Task{}, domain.ErrInvalidInput
	}
	cmd.Notes = strings.TrimSpace(cmd.Notes)
	return s.repo.UpdateTask(ctx, cmd)
}

func (s *Service) ListIssues(ctx context.Context, status string) ([]domain.MaintenanceIssue, error) {
	return s.repo.ListIssues(ctx, status)
}

func (s *Service) ReportIssue(ctx context.Context, cmd ReportIssueCommand) (domain.MaintenanceIssue, error) {
	cmd.Title = strings.TrimSpace(cmd.Title)
	cmd.Description = strings.TrimSpace(cmd.Description)
	if strings.TrimSpace(cmd.RoomID) == "" || cmd.Title == "" {
		return domain.MaintenanceIssue{}, domain.ErrInvalidInput
	}
	if cmd.Severity == "" {
		cmd.Severity = domain.SeverityMedium
	}
	if !cmd.Severity.IsValid() {
		return domain.MaintenanceIssue{}, domain.ErrInvalidInput
	}
	return s.repo.CreateIssue(ctx, cmd)
}

func (s *Service) ResolveIssue(ctx context.Context, cmd ResolveIssueCommand) (domain.MaintenanceIssue, error) {
	if strings.TrimSpace(cmd.IssueID) == "" || cmd.ExpectedVersion < 1 {
		return domain.MaintenanceIssue{}, domain.ErrInvalidInput
	}
	return s.repo.ResolveIssue(ctx, cmd)
}
