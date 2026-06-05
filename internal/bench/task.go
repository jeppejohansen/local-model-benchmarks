package bench

import (
	"encoding/json"
	"fmt"
	"os"
)

type TaskFile struct {
	Tasks []Task `json:"tasks"`
}

type Task struct {
	Name        string            `json:"name"`
	Tier        int               `json:"tier"`
	Language    string            `json:"language"`
	Prompt      string            `json:"prompt"`
	SetupFiles  map[string]string `json:"setup_files"`
	Verify      VerifySpec        `json:"verify"`
	TestCommand string            `json:"test_command,omitempty"`
}

type VerifySpec struct {
	Command        string `json:"command"`
	TimeoutSeconds int    `json:"timeout_seconds,omitempty"`
}

func LoadTaskFile(path string) ([]Task, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var file TaskFile
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, err
	}
	for i := range file.Tasks {
		if file.Tasks[i].Name == "" {
			return nil, fmt.Errorf("task %d has empty name", i)
		}
		if file.Tasks[i].Prompt == "" {
			return nil, fmt.Errorf("task %s has empty prompt", file.Tasks[i].Name)
		}
		if file.Tasks[i].SetupFiles == nil {
			file.Tasks[i].SetupFiles = map[string]string{}
		}
	}
	return file.Tasks, nil
}
