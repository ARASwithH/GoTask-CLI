package manager

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
	
	"github.com/ARASwithH/gotask/task"
	
	
)

type TaskManager struct {
	tasks []*task.Task
}

func NewTaskManager() *TaskManager {
	return &TaskManager{
		tasks: []*task.Task{},
	}
}

func (tm *TaskManager) AddTask(t *task.Task) {
	tm.tasks = append(tm.tasks, t)
	fmt.Printf("Added Task: %s - %s\n", t.ID, t.Title)
}

func (tm *TaskManager) DeleteTask(id string) error {

	for i, t := range tm.tasks {
		if t.ID == id {
			tm.tasks = append(tm.tasks[:i], tm.tasks[i+1:]...)
			fmt.Printf("Deleted Task: %s - %s\n", t.ID, t.Title)
			return nil
		}
	} 

	return fmt.Errorf("Task with ID %s not found", id)
}

func (tm *TaskManager) ListTasks() {
	fmt.Println("Current Tasks:")

	for _, t := range tm.tasks {
		fmt.Printf("- %s: %s (Deadline: %s, Status: %s)\n", t.ID, t.Title, t.Deadline.Format("2006-01-02"), t.Status)
	}

}

func (tm *TaskManager) UpdateTaskStatus(id string, status task.Status) error {

	for _, t := range tm.tasks {
		if t.ID == id {
			switch status {
			case task.Todo:
				return fmt.Errorf("Cannot change status to TODO")
			case task.Doing:
				t.MarkAsDoing()
			case task.Done:
				t.MarkAsDone()
			default:
				return fmt.Errorf("Invalid status")
			}
			fmt.Printf("Updated Task: %s - %s to Status: %s\n", t.ID, t.Title, t.Status)
			return nil
		}
	}

	return fmt.Errorf("Task with ID %s not found", id)
}

func (tm *TaskManager) RenameTask(id, newTitle string) error {

	for _, t := range tm.tasks {
		if t.ID == id {
			t.Rename(newTitle)
			fmt.Printf("Renamed Task: %s to %s\n", id, newTitle)
			return nil
		}
	}

	return fmt.Errorf("Task with ID %s not found", id)
}

func (tm *TaskManager) UpdateTaskDescription(id, newDescription string) error {

	for _, t := range tm.tasks {
		if t.ID == id {
			t.UpdateDescription(newDescription)
			fmt.Printf("Updated Description for Task: %s\n", id)
			return nil
		}
	}

	return fmt.Errorf("Task with ID %s not found", id)
}

func (tm *TaskManager) UpdateTaskDeadline(id string, newDeadline time.Time) error {

	for _, t := range tm.tasks {
		if t.ID == id {
			t.UpdateDeadline(newDeadline)
			fmt.Printf("Updated Deadline for Task: %s\n", id)
			return nil
		}
	}
	
	return fmt.Errorf("Task with ID %s not found", id)
}

func (tm *TaskManager) GetTaskByID(id string) (*task.Task, error) {
	
	for _, t := range tm.tasks {
		if t.ID == id {
			return t, nil
		}
	}
	
	return nil, fmt.Errorf("Task with ID %s not found", id)
}

func (tm *TaskManager) GetTasksByStatus(status task.Status) []*task.Task {
	var filteredTasks []*task.Task
	
	for _, t := range tm.tasks {
		if t.Status == status {
			filteredTasks = append(filteredTasks, t)
		}
	}
	
	return filteredTasks
}

func (tm *TaskManager) GetTasksByTitle(title string) []*task.Task {
	var result []*task.Task
	words := strings.Fields(strings.ToLower(title))

	for _, t := range tm.tasks {
		taskTitle := strings.ToLower(t.Title)
		match := true

		for _, w := range words {
			if !strings.Contains(taskTitle, w) {
				match = false
				break
			}
		}

		if match {
			result = append(result, t)
		}
	}

	return result
}


func (tm *TaskManager) GetOverdueTasks() []*task.Task {
	var overdueTasks []*task.Task
	now := time.Now()
	
	for _, t := range tm.tasks {
		if !t.Deadline.IsZero() && t.Deadline.Before(now) && t.Status != task.Done {
			overdueTasks = append(overdueTasks, t)
		}
	}
	
	return overdueTasks
}

func (tm *TaskManager) GetUpcomingTasks() []*task.Task {
	var upcomingTasks []*task.Task
	now := time.Now()
	
	for _, t := range tm.tasks {
		if !t.Deadline.IsZero() && t.Deadline.After(now) && t.Status != task.Done {
			upcomingTasks = append(upcomingTasks, t)
		}
	}
	
	return upcomingTasks
}

func (tm *TaskManager) GetTasksDueToday() []*task.Task {
	var dueTodayTasks []*task.Task
	now := time.Now()
	
	for _, t := range tm.tasks {
		if !t.Deadline.IsZero() && t.Deadline.Format("2006-01-02") == now.Format("2006-01-02") && t.Status != task.Done {
			dueTodayTasks = append(dueTodayTasks, t)
		}
	}
	
	return dueTodayTasks
}

func (tm *TaskManager) GetTasksDueThisWeek() []*task.Task {
	var dueThisWeekTasks []*task.Task
	now := time.Now()
	weekStart := now.AddDate(0, 0, -int(now.Weekday()))
	weekEnd := weekStart.AddDate(0, 0, 7)
	
	for _, t := range tm.tasks {
		if !t.Deadline.IsZero() && t.Deadline.After(weekStart) && t.Deadline.Before(weekEnd) && t.Status != task.Done {
			dueThisWeekTasks = append(dueThisWeekTasks, t)
		}
	}
	
	return dueThisWeekTasks
}

func (m *TaskManager) SaveToFile(filename string) error {
	data, err := json.MarshalIndent(m.tasks, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

func (m *TaskManager) LoadFromFile(filename string) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, &m.tasks)
}

