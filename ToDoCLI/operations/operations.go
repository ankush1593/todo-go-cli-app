package operations

type Operations interface {
	// Adds task to the repo based with a given title and returns an auto-generated task id
	AddTask(description string) error
	// Updates task description for a given id
	UpdateTask(id, description, status string) error
	// Deletes a task with the provided id
	DeleteTask(id string) error
	// Get task based on task id
	GetTask(id string) (*Task, error)
	// Get list of all tasks
	ListTasks() ([]Task, error)
}

type Task struct {
	Id          string `json:"id"`
	Description string `json:"description"`
	Status      Status `json:"status"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

type Status string

const (
	StatusToDo       Status = "todo"
	StatusInProgress Status = "in-progress"
	StatusDone       Status = "done"
)
