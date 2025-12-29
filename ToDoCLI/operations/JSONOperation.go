package operations

import (
	"encoding/json"
	"fmt"
	"time"
)

type JSONOperation struct {
	FileNameWithPath string `json:"file_name_with_path"`
}

func Init(fileName string) *JSONOperation {
	return &JSONOperation{
		FileNameWithPath: fileName,
	}
}

func (jsonOp *JSONOperation) AddTask(desc string) error {
	count, err := Count(jsonOp.FileNameWithPath)
	if err != nil {
		return fmt.Errorf("error while getting the count of tasks : %w", err)
	}
	newTask := Task{
		Id:          fmt.Sprintf("%d", count+1),
		Description: desc,
		Status:      StatusToDo,
		CreatedAt:   time.Now().Format("2025-12-01T15:06:55Z"),
		UpdatedAt:   time.Now().Format("2025-12-01T15:06:55Z"),
	}
	tasks, err := ReadJSONFromFile(jsonOp.FileNameWithPath)
	if err != nil {
		return fmt.Errorf("error while reading JSON file : %w", err)
	}
	tasks = append(tasks, newTask)
	jsonData, err := json.Marshal(tasks)
	if err != nil {
		return fmt.Errorf("error while Marshalling data : %w", err)
	}
	err = WriteJSONToFile(jsonData, jsonOp.FileNameWithPath)
	if err != nil {
		return fmt.Errorf("error while writing JSON file : %w", err)
	}
	return nil
}

func (jsonOp *JSONOperation) UpdateTask(id, description, status string) error {
	if id == "" {
		return fmt.Errorf("there is no Id provided to update")
	}
	if description == "" && status == "" {
		return fmt.Errorf("either of description or status should be provided and status should be either : done, in-progress or todo")
	}
	tasks, err := ReadJSONFromFile(jsonOp.FileNameWithPath)
	if err != nil {
		return fmt.Errorf("error while reading from JSON file %s : %w", jsonOp.FileNameWithPath, err)
	}
	for i, task := range tasks {
		if task.Id == id {
			if description != "" {
				tasks[i].Description = description
			}
			if status != "" {
				tasks[i].Status = Status(status)
			}
			tasks[i].UpdatedAt = time.Now().Format("2025-12-01T15:06:55Z")
			break
		}
	}
	jsonData, err := json.Marshal(tasks)
	if err != nil {
		return fmt.Errorf("error while marshalling data %w", err)
	}
	err = WriteJSONToFile(jsonData, jsonOp.FileNameWithPath)
	if err != nil {
		return fmt.Errorf("error while writing data to file %s : %w", jsonOp.FileNameWithPath, err)
	}
	return nil
}

func (jsonOp *JSONOperation) DeleteTask(id string) error {
	if id == "" {
		return fmt.Errorf("id cannot be empty")
	}
	tasks, err := ReadJSONFromFile(jsonOp.FileNameWithPath)
	if err != nil {
		return fmt.Errorf("error while reading JSON from file %s : %w", jsonOp.FileNameWithPath, err)
	}
	var updatedTasks []Task
	for _, task := range tasks {
		if task.Id != id {
			updatedTasks = append(updatedTasks, task)
		}
	}
	data, err := json.Marshal(updatedTasks)
	if err != nil {
		return fmt.Errorf("error while marshalling data %w", err)
	}
	err = WriteJSONToFile(data, jsonOp.FileNameWithPath)
	if err != nil {
		return fmt.Errorf("error while writing data to file %s : %w", jsonOp.FileNameWithPath, err)
	}
	return nil
}

func (jsonOp *JSONOperation) GetTask(id string) (*Task, error) {
	tasks, err := ReadJSONFromFile(jsonOp.FileNameWithPath)
	if err != nil {
		return nil, fmt.Errorf("error while reading from file %s : %w", jsonOp.FileNameWithPath, err)
	}
	for _, task := range tasks {
		if task.Id == id {
			return &task, nil
		}
	}
	return nil, fmt.Errorf("task with id %s not found", id)
}

func (jsonOp *JSONOperation) ListTasks() ([]Task, error) {
	tasks, err := ReadJSONFromFile(jsonOp.FileNameWithPath)
	if err != nil {
		return nil, fmt.Errorf("error while reading JSON from file %s : %w", jsonOp.FileNameWithPath, err)
	}
	return tasks, nil
}
