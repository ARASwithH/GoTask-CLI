package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/ARASwithH/gotask/manager"
	"github.com/ARASwithH/gotask/task"
)

const dataFile = "data/tasks.json"

func main() {
	if len(os.Args) < 2 {
		printHelp()
		return
	}

	tm := manager.NewTaskManager()
	_ = tm.LoadFromFile(dataFile)

	switch os.Args[1] {
	case "add":
		handleAdd(tm)
	case "list":
		handleList(tm)
	case "done":
		handleDone(tm)
	case "doing":
		handleDoing(tm)
	case "update":
		HandleUpdate(tm)
	case "delete":
		handleDelete(tm)
	case "search":
		handleSearch(tm)
	case "status":
		status(tm)
	default:
		printHelp()
	}


	os.MkdirAll("data", 0755)
	_ = tm.SaveToFile(dataFile)
}

func printHelp() {
	fmt.Println(`GoTask CLI

	Commands:
	status    Show task statistics
	add       Add a new task
	list      List tasks
	doing     Mark task as doing
	done      Mark task as done
	update    Update task details
	search    Search tasks by title or ID
	delete    Delete task
	Use "gotask <command> -h" for more information about a command.
  `)
}

func status(tm *manager.TaskManager) {
	fmt.Println("GoTask CLI - Version 1.0")
	fmt.Printf("Current Time: %s\n", time.Now().Format("2006-01-02 15:04:05"))

	total := len(tm.GetAllTasks())
	todo := len(tm.GetTasksByStatus(task.Todo))
	doing := len(tm.GetTasksByStatus(task.Doing))
	done := len(tm.GetTasksByStatus(task.Done))

	fmt.Printf("Total Tasks: %d\n", total)
	fmt.Printf("Todo Tasks: %d\n", todo)
	fmt.Printf("Doing Tasks: %d\n", doing)
	fmt.Printf("Done Tasks: %d\n", done)

	}

func handleAdd(tm *manager.TaskManager) {
	fs := flag.NewFlagSet("add", flag.ExitOnError)

	title := fs.String("title", "", "Task Title")
	desc := fs.String("desc", "", "Task Description")
	deadline := fs.String("deadline", "", "Task Deadline (YYYY-MM-DD HH:MM)")

	fs.Parse(os.Args[2:])

	var deadlineTime time.Time
	if *deadline != "" {
		d, err := time.Parse("2006-01-02 15:04", *deadline)

		if err != nil {
			fmt.Printf("Invalid deadline format: %v\n", err)
			return
		}

		deadlineTime = d
	}

	t := task.NewTask(*title, *desc, deadlineTime, task.Todo)
	tm.AddTask(t)

	fmt.Println(t)
}

func handleList(tm *manager.TaskManager) {
	fs := flag.NewFlagSet("list", flag.ExitOnError)
	status := fs.String("status", "", "all | todo | doing | done")
	Overdue := fs.Bool("overdue", false, "Filter overdue tasks")
	Upcoming := fs.Bool("upcoming", false, "Filter upcoming tasks")
	Today := fs.Bool("today", false, "Filter tasks due today")
	ThisWeek := fs.Bool("thisweek", false, "Filter tasks due this week")
	fs.Parse(os.Args[2:])

	if status != nil && (*Overdue || *Upcoming || *Today || *ThisWeek) {
		fmt.Println("Cannot combine status filter with date filters")
		return
	}

	sum := 0 
	for _, v := range []*bool{Overdue, Upcoming, Today, ThisWeek} {
		if *v {
			sum++
		}
	}

	if sum > 1 {
		fmt.Println("Cannot combine multiple date filters")
		return
	}

	if status != nil {
		if *status == "all" {
			fmt.Println("All Tasks:")
			tm.ListTasks()
			return
		}

		var filterStatus task.Status

		switch *status {
		case "todo":
			filterStatus = task.Todo
		case "doing":
			filterStatus = task.Doing
		case "done":
			filterStatus = task.Done
		default:
			fmt.Println("Invalid status filter. Use: all | todo | doing | done")
			return
		}

		list := tm.GetTasksByStatus(filterStatus)
		for _, t := range list {
			fmt.Println(t)
			fmt.Println("-----")
		}
		return
	}

	if *Overdue {
		list := tm.GetOverdueTasks()
		fmt.Println("Overdue Tasks:")

		for _, t := range list {
			fmt.Println(t)
			fmt.Println("-----")
		}
		return
	}

	if *Upcoming {
		list := tm.GetUpcomingTasks()
		fmt.Println("Upcoming Tasks:")

		for _, t := range list {
			fmt.Println(t)
			fmt.Println("-----")
		}
		return
	}

	if *Today {
		list := tm.GetTasksDueToday()
		fmt.Println("Tasks Due Today:")

		for _, t := range list {
			fmt.Println(t)
			fmt.Println("-----")
		}
		return
	}

	if *ThisWeek {
		list := tm.GetTasksDueThisWeek()
		fmt.Println("Tasks Due This Week:")

		for _, t := range list {
			fmt.Println(t)
			fmt.Println("-----")
		}
		return
	}
}

func handleSearch(tm *manager.TaskManager) {
	fs := flag.NewFlagSet("search", flag.ExitOnError)

	keyword := fs.String("keyword", "", "Keyword to search in task titles")
	id := fs.String("id", "", "Task ID")
	status := fs.String("status", "", "todo | doing | done")

	fs.Parse(os.Args[2:])

	sum := 0
	for _, v := range []*string{keyword, id, status} {
		if *v != "" {
			sum++
		}
	}

	if sum > 1 {
		fmt.Println("Cannot combine multiple search filters")
		return
	}

	if *id != "" {
		t, err := tm.GetTaskByID(*id)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			return
		}

		fmt.Println(t)
		return
	}

	if *keyword != "" {
		results := tm.GetTasksByTitle(*keyword)
		fmt.Printf("Search Results for \"%s\":\n", *keyword)

		for _, t := range results {
			fmt.Println(t)
			fmt.Println("-----")
		}

		return
	}

	if *status != "" {
		var filterStatus task.Status

		switch *status {
		case "todo":
			filterStatus = task.Todo
		case "doing":
			filterStatus = task.Doing
		case "done":
			filterStatus = task.Done
		default:
			fmt.Println("Invalid status filter. Use: todo | doing | done")
			return
		}

		results := tm.GetTasksByStatus(filterStatus)
		fmt.Printf("Tasks with Status \"%s\":\n", *status)

		for _, t := range results {
			fmt.Println(t)
			fmt.Println("-----")
		}
		return
	}

}

func handleDone(tm *manager.TaskManager) {
	fs := flag.NewFlagSet("done", flag.ExitOnError)
	id := fs.String("id", "", "Task ID")
	fs.Parse(os.Args[2:])

	if *id == "" {
		fmt.Println("Task ID is required")
		return
	}

	err := tm.UpdateTaskStatus(*id, task.Done)

	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("Task %s marked as done.\n", *id)

}

func handleDoing(tm *manager.TaskManager) {
	fs := flag.NewFlagSet("doing", flag.ExitOnError)
	id := fs.String("id", "", "Task ID")
	fs.Parse(os.Args[2:])

	if *id == "" {
		fmt.Println("Task ID is required")
		return
	}

	err := tm.UpdateTaskStatus(*id, task.Doing)

	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("Task %s marked as doing.\n", *id)

}

func HandleUpdate(tm *manager.TaskManager) {
	fs := flag.NewFlagSet("update", flag.ExitOnError)
	id := fs.String("id", "", "Task ID")
	title := fs.String("title", "", "New Title")
	desc := fs.String("desc", "", "New Description")
	deadline := fs.String("deadline", "", "New Deadline (YYYY-MM-DD HH:MM)")
	fs.Parse(os.Args[2:])

	if *id == "" {
		fmt.Println("Task ID is required")
		return
	}

	if *title != "" {
		if err := tm.RenameTask(*id, *title); err != nil {
			fmt.Printf("Error: %v\n", err)
			return
		}
	}

	if *desc != "" {
		if err := tm.UpdateTaskDescription(*id, *desc); err != nil {
			fmt.Printf("Error: %v\n", err)
			return
		}
	}

	if *deadline != "" {
		d, err_parse := time.Parse("2006-01-02 15:04", *deadline)

		if err_parse != nil {
			fmt.Printf("Invalid deadline format: %v\n", err_parse)
			return
		}	

		if err := tm.UpdateTaskDeadline(*id, d); err != nil {
			fmt.Printf("Error: %v\n", err)
			return
		}
	}	

	fmt.Printf("Task %s updated successfully.\n", *id)

}

func handleDelete(tm *manager.TaskManager) {
	fs := flag.NewFlagSet("delete", flag.ExitOnError)
	id := fs.String("id", "", "Task ID")
	fs.Parse(os.Args[2:])

	if *id == "" {
		fmt.Println("Task ID is required")
		return
	}	

	err := tm.DeleteTask(*id)

	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("Task %s deleted successfully.\n", *id)

}
