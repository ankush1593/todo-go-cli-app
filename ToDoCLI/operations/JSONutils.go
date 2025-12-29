package operations

import (
	"encoding/json"
	"fmt"
	"os"
)

func Count(fileName string) (int, error) {
	data, err := os.ReadFile(fileName)
	if err != nil {
		return 0, fmt.Errorf("error while reading file %s : %w", fileName, err)
	}
	var tasks []Task
	if len(data) > 0 {
		err = json.Unmarshal(data, &tasks)
		if err != nil {
			return 0, fmt.Errorf("error while unmarshalling data : %w", err)
		}
	}
	return len(tasks), nil
}

func ReadJSONFromFile(fileName string) ([]Task, error) {
	var tasks []Task
	data, err := os.ReadFile(fileName)
	if err != nil {
		return nil, fmt.Errorf("error while reading data from file %s : %w", fileName, err)
	}
	if len(data) > 0 {
		if err := json.Unmarshal(data, &tasks); err != nil {
			return nil, fmt.Errorf("error while unmarshalling data : %w", err)
		}
	}
	return tasks, nil
}

func WriteJSONToFile(data []byte, fileName string) error {
	err := os.WriteFile(fileName, data, 0644)
	if err != nil {
		return fmt.Errorf("error while writing data to JSON file %s : %w", fileName, err)
	}
	return nil
}
