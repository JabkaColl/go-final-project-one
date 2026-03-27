package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"
	"go_final_project/pkg/db"
	"go_final_project/pkg/scheduler"
)

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	

	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		writeJson(w, map[string]string{"error": "Invalid JSON format"})
		return
	}


	if task.Title == "" {
		writeJson(w, map[string]string{"error": "Title is required"})
		return
	}


	err = checkDate(&task)
	if err != nil {
		writeJson(w, map[string]string{"error": err.Error()})
		return
	}


	id, err := db.AddTask(&task)
	if err != nil {
		writeJson(w, map[string]string{"error": err.Error()})
		return
	}


	writeJson(w, map[string]string{"id": strconv.FormatInt(id, 10)})
}

func checkDate(task *db.Task) error {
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

func writeJson(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	json.NewEncoder(w).Encode(data)
}