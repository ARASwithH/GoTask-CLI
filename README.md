# GoTask CLI 🧠✅

GoTask is a simple **Command-Line Task Manager** written in **Go**.  
It allows you to manage tasks directly from your terminal with features like task statuses, deadlines, filtering, searching, and persistent storage using JSON.

---

## ✨ Features

- Add tasks with title, description, and optional deadline
- Task statuses: **TODO**, **Doing**, **Done**
- List tasks with advanced filters:
  - By status
  - Overdue tasks
  - Upcoming tasks
  - Tasks due today
  - Tasks due this week
- Search tasks by:
  - ID
  - Keyword in title
  - Status
- Update task title, description, or deadline
- Delete tasks
- Mark tasks as *doing* or *done*
- Persistent storage using JSON (`data/tasks.json`)
- Built-in help (`-h`) for all commands

---

## 📦 Project Structure

```
gotask/
│
├── go.mod
├── go.sum
│
├── cmd
│   └──main.go
│
├── task/
│   ├── task.go
│   └── status.go
│
├── manager/
│   └── taskmanager.go
│
└── data/
    └── tasks.json
```

---

## 🚀 Installation

```bash
git clone https://github.com/ARASwithH/gotask.git
cd gotask
go build -o gotask
```

---

## 🛠 Usage

```bash
./gotask <command> [flags]
```

To see help:

```bash
./gotask
./gotask <command> -h
```

---

## 📌 Commands

### Add Task
```bash
./gotask add --title "Learn Go" --desc "Practice CLI projects" --deadline "2026-02-15 18:00"
```

### List Tasks
```bash
./gotask list
./gotask list --status todo
./gotask list --overdue
./gotask list --today
```

### Search Tasks
```bash
./gotask search --id <task-id>
./gotask search --keyword "go"
./gotask search --status done
```

### Update Task
```bash
./gotask update --id <task-id> --title "New Title"
```

### Mark Doing / Done
```bash
./gotask doing --id <task-id>
./gotask done --id <task-id>
```

### Delete Task
```bash
./gotask delete --id <task-id>
```

### Status Overview
```bash
./gotask status
```

---

## 💾 Data Storage

All tasks are stored in:

```
data/tasks.json
```

---

## 👤 Author

Arash  
Computer Science Student  
