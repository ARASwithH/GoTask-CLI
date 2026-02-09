package main

import(
	"fmt"
	"time"
	"github.com/ARASwithH/gotask/task"
)

func main() {
	t1 := task.NewTask("Buy groceries", "Milk, Bread, Eggs", time.Now().Add(48*time.Hour), task.Todo)
	fmt.Printf("Task 1: %s - %s (Deadline: %s, Status: %s)\n", t1.ID, t1.Title, t1.Deadline.Format("2006-01-02"), t1.Status)
}