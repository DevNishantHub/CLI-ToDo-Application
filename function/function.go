package function

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

type Task struct{
	Id			string `json:"id"`
	Name		string `json:"name"`
	Status		Status `json:"status"`
	CreatedAt	string `json:"createdAt"`
	UpdatedAt	string `json:"UpdatedAt"`
}

type Status string

const(
	StatusTodo	Status = "todo"
	StatusInProgress	Status = "InProgress"
	StatusDone	Status = "Done"
)
var filename = "function/task.json"
func MarshalJSON(task []Task) ([]byte,error){
	jsonData,err := json.MarshalIndent(task,"","  ")
	if err != nil {
		return nil, fmt.Errorf("error marshaling JSON: %w", err)
	}
	return jsonData, nil
}

func ReadJSONFile() ([]Task,error){

	var tasks []Task
	data,err := os.ReadFile(filename)
	if err != nil{
		fmt.Println("There is some err in reading file",err)
	}
	if len(data)>0{
		if err:= json.Unmarshal(data,&tasks); err != nil{
			fmt.Println("There is some error in unmarshaling",err)
		}
	}
	return tasks,nil
}

func WriteJSONFile(jsonData []byte) error{
	err := os.WriteFile(filename,jsonData,777)
	if err != nil {
		panic(err)
	}
	return nil
}

func Count() (int, error){
	tasks,err := ReadJSONFile()
	if err != nil{
		panic(err)
	}
	return len(tasks),nil
}

func AddTask(Name string) error {
	count,err := Count()
	if err != nil {
		return fmt.Errorf("error counting tasks: %w", err)
	}

	task := Task {
		Id: fmt.Sprintf("%d",count+1),
		Name: Name,
		Status: StatusTodo,
		CreatedAt:   time.Now().Format("2006-01-02T15:04:05Z"),
		UpdatedAt:   time.Now().Format("2006-01-02T15:04:05Z"),
	}
	tasks, err := ReadJSONFile()
	if err != nil {
		panic(err)
	}
	tasks = append(tasks,task)
	jsonData, err := MarshalJSON(tasks)

	if err != nil {
		return err
	}

	err = WriteJSONFile(jsonData)

	if err != nil {
		return err
	}
	return nil
}

func UpdateTask(id string,name string,status Status)(error){
	tasks, err := ReadJSONFile()
	if err != nil {
		return err
	}
	if len(tasks) == 0{
		return fmt.Errorf("Cannot be empty")
	}
	if id == "" {
		return fmt.Errorf("Id cannot be Empty")
	}
	if name == "" && status == "" {
		return fmt.Errorf("Name and status cannot be empty")
	}
	for i,task := range tasks {
		if task.Id == id {
			if name != "" {
				tasks[i].Name = name
			}
			if status != ""{
				tasks[i].Status = status
			}
			tasks[i].UpdatedAt = time.Now().Format("2006-01-02T15:04:05Z")
		}
	}
	jsonData,err := MarshalJSON(tasks)

	if err != nil {
		return err
	}
	err = WriteJSONFile(jsonData)

	if err != nil {
		return err
	}
	return nil
}

func GetAllTask()([]Task, error) {
	tasks,err := ReadJSONFile()
	if err != nil {
		return nil,fmt.Errorf("Error reading task",err)
	}
	return tasks,nil
}

func GetTaskById(id string) (*Task,error){
	tasks,err := ReadJSONFile()
	if err != nil {
		panic(err)
	}
	for _,task := range tasks {
		if task.Id == id{
			return &task,nil
		}
	}
	return nil,fmt.Errorf("Task with id %s not found",id)
}
func GetTaskByStatus(status Status)([]Task,error){
	tasks,err := ReadJSONFile()
	if err != nil {
		return nil,fmt.Errorf("Error in reading a json file")
	}
	var filter []Task
	for _,task := range tasks {
		if task.Status != status {
			filter = append(filter,task)
		}
	}
	return filter,nil
}

func DeleteTaskById(id string) error {
	tasks,err := ReadJSONFile()
	if err != nil {
		return fmt.Errorf("Error Reading Tasks: %w",err)
	}
	var updatedTask []Task
	for _,task := range tasks {
		if task.Id != id {
			updatedTask = append(updatedTask, task)
		}
	}
	jsonData,err := MarshalJSON(updatedTask)

	if err != nil {
		return fmt.Errorf("Error In Json Marshaling: %w",jsonData)
	}
	err = WriteJSONFile(jsonData)
	if err != nil {
		return fmt.Errorf("error writing to file: %w", err)
	}
	return nil
}
