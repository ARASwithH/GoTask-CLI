package task

import (
	"time"
	"fmt"
	"github.com/google/uuid"
)

type Task struct {
	ID          string
	Title       string
	Description string
	Deadline    time.Time
	DateAdded   time.Time
	Status      Status
}

func (t *Task) String() string {
	deadline := "No deadline"
	if !t.Deadline.IsZero() {
		deadline = t.Deadline.Format("2006-01-02 15:04")
	}

	dateAdded := "Unknown"
	if !t.DateAdded.IsZero() {
		dateAdded = t.DateAdded.Format("2006-01-02 15:04")
	}

	return fmt.Sprintf(
		"ID: %s\nTitle: %s\nDescription: %s\nDeadline: %s\nDate Added: %s\nStatus: %s",
		t.ID,
		t.Title,
		t.Description,
		deadline,
		dateAdded,
		t.Status,
	)
}


func NewTask(title, description string, deadline time.Time, status Status) *Task {

	if title == "" {
		title = "Untitled Task"
	}

	if deadline.IsZero() {
		deadline = time.Time{}
	} else if deadline.Before(time.Now()) {
		panic("Deadline cannot be in the past")
	}

	if description == "" {
		description = "No description"
	}

	if status < Todo || status > Done {
		status = Todo
	}

	id := uuid.New().String()

	return &Task{
		ID:          id,
		Title:       title,
		Description: description,
		Deadline:    deadline,
		DateAdded:   time.Now(),
		Status:      status,
	}
}

func (t *Task) MarkAsDoing() {
	t.Status = Doing
}

func (t *Task) MarkAsDone() {
	t.Status = Done
}

func (t *Task) Rename(newTitle string) {
	if newTitle == "" {
		newTitle = "Untitled Task"
	}
	t.Title = newTitle
}

func (t *Task) UpdateDescription(newDescription string) {
	if newDescription == "" {
		newDescription = "No description"
	}
	t.Description = newDescription
}

func (t *Task) UpdateDeadline(newDeadline time.Time) error {
	if newDeadline.Before(t.DateAdded) || newDeadline.Before(time.Now()) {
		return fmt.Errorf("deadline cannot be in the past")
	}
	t.Deadline = newDeadline
	return nil
}
