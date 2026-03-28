package api

import (
	"net/http"
	"time"
	"go_final_project/pkg/scheduler"
)

func nextDayHandler(w http.ResponseWriter, r *http.Request) {

	nowStr := r.FormValue("now")
	date := r.FormValue("date")
	repeat := r.FormValue("repeat")


	var now time.Time
	var err error

	if nowStr == "" {
		now = time.Now()
	} else {
		now, err = time.Parse(DateFormat, nowStr)
		if err != nil {
    http.Error(w, err.Error(), http.StatusBadRequest)
    return
}
	}


	nextDate, err := scheduler.NextDate(now, date, repeat)
	if err != nil {
    http.Error(w, err.Error(), http.StatusBadRequest)
    return
}

	w.Write([]byte(nextDate))
}