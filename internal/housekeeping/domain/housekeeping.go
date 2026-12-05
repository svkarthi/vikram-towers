package domain

import (
	"errors"
	"slices"
	"time"
)

var (
	ErrTaskNotFound  = errors.New("housekeeping task not found")
	ErrIssueNotFound = errors.New("maintenance issue not found")
	ErrInvalidInput  = errors.New("invalid housekeeping input")
	ErrConflict      = errors.New("concurrent modification conflict")
)

type TaskType string

const (
	TaskCleaning   TaskType = "cleaning"
	TaskInspection TaskType = "inspection"
	TaskTurndown   TaskType = "turndown"
	TaskDeepClean  TaskType = "deep_clean"
)

type TaskStatus string

const (
	TaskPending    TaskStatus = "pending"
	TaskInProgress TaskStatus = "in_progress"
	TaskCompleted  TaskStatus = "completed"
	TaskInspected  TaskStatus = "inspected"
)

type Priority string

const (
	PriorityLow    Priority = "low"
	PriorityNormal Priority = "normal"
	PriorityHigh   Priority = "high"
	PriorityUrgent Priority = "urgent"
)

type Severity string

const (
	SeverityLow      Severity = "low"
	SeverityMedium   Severity = "medium"
	SeverityHigh     Severity = "high"
	SeverityCritical Severity = "critical"
)

type IssueStatus string

const (
	IssueOpen       IssueStatus = "open"
	IssueInProgress IssueStatus = "in_progress"
	IssueResolved   IssueStatus = "resolved"
)

func (t TaskType) IsValid() bool {
	return slices.Contains([]TaskType{TaskCleaning, TaskInspection, TaskTurndown, TaskDeepClean}, t)
}
func (s TaskStatus) IsValid() bool {
	return slices.Contains([]TaskStatus{TaskPending, TaskInProgress, TaskCompleted, TaskInspected}, s)
}
func (p Priority) IsValid() bool {
	return slices.Contains([]Priority{PriorityLow, PriorityNormal, PriorityHigh, PriorityUrgent}, p)
}
func (s Severity) IsValid() bool {
	return slices.Contains([]Severity{SeverityLow, SeverityMedium, SeverityHigh, SeverityCritical}, s)
}

type Task struct {
	ID             string
	RoomID         string
	RoomNumber     string
	AssignedUserID *string
	AssignedName   string
	TaskType       TaskType
	Status         TaskStatus
	Priority       Priority
	Notes          string
	CompletedAt    *time.Time
	Version        int
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type MaintenanceIssue struct {
	ID               string
	RoomID           string
	RoomNumber       string
	Title            string
	Description      string
	Severity         Severity
	Status           IssueStatus
	MarkOutOfService bool
	ReportedByUserID *string
	ResolvedAt       *time.Time
	Version          int
	CreatedAt        time.Time
	UpdatedAt        time.Time
}
