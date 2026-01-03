package main

import (
	"fmt"
	"os"
	"text/tabwriter"
	"todo/function"
)

func main(){
	command := os.Args[1]

	switch command{
		case "add":
			if len(os.Args) < 3 {
				println("Need Task Name as 3rd Argument")
				os.Exit(1)
			}
			task := os.Args[2]
			if err:= function.AddTask(task);err != nil {
				fmt.Println("Error adding task",err)
				os.Exit(1)
			}
			fmt.Printf("Task added %s\n",task)
		case "update":
			if len(os.Args) < 4 {
				fmt.Println(`Usage: projectName update <task_id> "new description"`)
				os.Exit(1)
			}
			taskId := os.Args[2]
			newName := os.Args[3]
			err := function.UpdateTask(taskId,newName,"")
			if err != nil {
				fmt.Println("Error Updating task",err)
			}
			fmt.Println("Updated Succesfully")
		case "delete":
			if len(os.Args) < 3 {
				fmt.Println("Usage: projectName delete <task_id>")
				os.Exit(1)
			}
			taskID := os.Args[2]

			if err := function.DeleteTaskById(taskID);err != nil {
				fmt.Println("Error in deleting value in tasks")
				os.Exit(1)
			}
			fmt.Println("Succesfully deleted")
		case "list":
			var option string
			if len(os.Args) > 2 {
				option = os.Args[2]
			}

			var (
				tasks []function.Task
				err   error
			)

			switch option {
			case "done":
				tasks, err = function.GetTaskByStatus(function.StatusDone)
			case "in-progress":
				tasks, err = function.GetTaskByStatus(function.StatusInProgress)
			case "todo":
				tasks, err = function.GetTaskByStatus(function.StatusTodo)
			default:
				tasks, err = function.GetAllTask()
			}

			if err != nil {
				fmt.Println("Error retrieving tasks:", err)
				os.Exit(1)
			}

			if len(tasks) == 0 {
				fmt.Println("No tasks found.")
				os.Exit(0)
			}

		// ---- tabwriter output ----
			w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
			defer w.Flush()

			fmt.Fprintln(w, "ID\tNAME\tSTATUS\tCREATED\tUPDATED")

			for _, task := range tasks {
				fmt.Fprintf(
					w,
					"%s\t%s\t%s\t%s\t%s\n",
					task.Id,
					task.Name,
					task.Status,
					task.CreatedAt,
					task.UpdatedAt,
				)
			}
		case "mark-done":
		if len(os.Args) < 3 {
			fmt.Println("Usage: projectName mark-done <task_id>")
			os.Exit(1)
		}

		taskID := os.Args[2]

		if err := function.UpdateTask(taskID, "", function.StatusDone); err != nil {
			fmt.Println("Error marking task as done:", err)
			os.Exit(1)
		}

		fmt.Printf("Marked task %s as done\n", taskID)

	case "mark-in-progress":
		if len(os.Args) < 3 {
			fmt.Println("Usage: projectName mark-in-progress <task_id>")
			os.Exit(1)
		}

		taskID := os.Args[2]

		if err := function.UpdateTask(taskID, "", function.StatusInProgress); err != nil {
			fmt.Println("Error marking task as in-progress:", err)
			os.Exit(1)
		}

		fmt.Printf("Marked task %s as in-progress\n", taskID)

	default:
		fmt.Println("Unknown command:", command)
		os.Exit(1)
	}
}
