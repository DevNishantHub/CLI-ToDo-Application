---

````md
# 📝 Todo CLI App (Go)

A simple command-line Todo application written in Go.
It allows you to add, update, delete, list, and track tasks by status using a local JSON file, with clean tabular output in the terminal.

---

## ✨ Features

- Add new tasks
- Update task name or status
- Delete tasks by ID
- List all tasks
- Filter tasks by status (`todo`, `in-progress`, `done`)
- Persistent storage using a JSON file
- Clean, aligned table output using `tabwriter`

---

## 🛠️ Tech Stack

- **Language:** Go
- **Storage:** JSON file
- **CLI Output:** `text/tabwriter`

---

## 📦 Installation

Clone the repository:

```bash
git clone https://github.com/your-username/todo-cli.git
cd todo-cli
````

Build the project:

```bash
go build -o todo
```

---

## 🚀 Usage

Run the CLI using:

```bash
./todo <command> [arguments]
```

---

## 📌 Commands

### Add a task

```bash
./todo add "Learn Go"
```

### Update a task name

```bash
./todo update <task_id> "New task name"
```

### Delete a task

```bash
./todo delete <task_id>
```

### List all tasks

```bash
./todo list
```

### List tasks by status

```bash
./todo list todo
./todo list in-progress
./todo list done
```

### Mark task as done

```bash
./todo mark-done <task_id>
```

### Mark task as in progress

```bash
./todo mark-in-progress <task_id>
```

---

## 📂 Project Structure

```text
.
├── main.go            # CLI entry point
├── function/
│   └── function.go    # Task logic and file handling
├── functions/
│   └── task.json      # Task storage (auto-created)
└── README.md
```

---

## 🗃️ Task Model

Each task contains:

* `id`
* `name`
* `status` (`todo`, `in-progress`, `done`)
* `createdAt`
* `updatedAt`

---

## ⚠️ Notes

* Tasks are stored locally in a JSON file.
* IDs are auto-generated.
* This project is intended as a learning-focused CLI tool.

---

## 📈 Possible Improvements

* Use UUIDs instead of incremental IDs
* Add `--json` output mode
* Add sorting and pagination
* Add unit tests
* Replace `os.Args` with the `flag` package

---

