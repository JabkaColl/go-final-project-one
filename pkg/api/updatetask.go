package api

import (
	"encoding/json"
	"net/http"
	"time"
	"go_final_project/pkg/db"
	"go_final_project/pkg/scheduler"
)

func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	

	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		writeJson(w, map[string]string{"error": "Invalid JSON format"})
		return
	}


	if task.Title == "" {
		writeJson(w, map[string]string{"error": "Не указан заголовок задачи"})
		return
	}


	err = checkDateForTask(&task)
	if err != nil {
		writeJson(w, map[string]string{"error": err.Error()})
		return
	}

	err = db.UpdateTask(&task)
	if err != nil {
		writeJson(w, map[string]string{"error": err.Error()})
		return
	}

	writeJson(w, map[string]string{})
}

func checkDateForTask(task *db.Task) error {
	now := time.Now()
	

	if task.Date == "" {
		task.Date = now.Format(DateFormat)
		return nil
	}


	t, err := time.Parse(DateFormat, task.Date)
	if err != nil {
		return err
	}


	if !scheduler.AfterNow(now, t) && !now.Equal(t) {
		return nil
	}


	if task.Repeat == "" {

		task.Date = now.Format(DateFormat)
	} else {

		next, err := scheduler.NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return err
		}
		task.Date = next
	}

	return nil
}