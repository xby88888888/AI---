package services

import (
	"sync"
	"time"

	"github.com/google/uuid"
)

type AsyncTask struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Status    string    `json:"status"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

var asyncTasks = struct {
	sync.RWMutex
	items map[string]*AsyncTask
}{items: map[string]*AsyncTask{}}

func StartAsyncTask(name string, fn func() error) *AsyncTask {
	task := &AsyncTask{ID: uuid.NewString(), Name: name, Status: "running", Message: "任务执行中", CreatedAt: time.Now(), UpdatedAt: time.Now()}
	asyncTasks.Lock()
	asyncTasks.items[task.ID] = task
	asyncTasks.Unlock()

	go func() {
		err := fn()
		asyncTasks.Lock()
		defer asyncTasks.Unlock()
		if err != nil {
			task.Status = "failed"
			task.Message = err.Error()
		} else {
			task.Status = "success"
			task.Message = "任务执行完成"
		}
		task.UpdatedAt = time.Now()
	}()

	return task
}

func GetAsyncTask(id string) (*AsyncTask, bool) {
	asyncTasks.RLock()
	defer asyncTasks.RUnlock()
	task, ok := asyncTasks.items[id]
	return task, ok
}
