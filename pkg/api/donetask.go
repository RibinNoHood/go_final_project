package api

import (
	"fmt"
	"main/pkg/db"
	"net/http"
	"time"
)

func doneTaskHandler(w http.ResponseWriter, r *http.Request) {

	var id string
	id = r.URL.Query().Get("id")

	if id == "" {
		writeJSON(w, map[string]string{"error": "Не верны идентификатор"}, http.StatusMethodNotAllowed)
		return
	}
	task, err := db.GetTask(id)
	if err != nil {
		writeJSON(w, map[string]string{"error": "Не верны идентификатор"}, http.StatusMethodNotAllowed)
		return
	}
	err = checkRepeat(task)
	if err != nil {
		writeJSON(w, map[string]string{"error": "Не верны идентификатор"}, http.StatusMethodNotAllowed)
	}
	writeJSON(w, map[string]int64{}, http.StatusOK)
}

func checkRepeat(task *db.Task) error {
	if task.Repeat != "" {
		newdate, err := NextDate(time.Now().Truncate(24*time.Hour), task.Date, task.Repeat)
		if err != nil {
			return err
		}
		fmt.Println(newdate)
		// task.Date = newdate
		db.UpdateDate(newdate, task.ID)
		return nil
	}
	err := db.DeleteTask(task.ID)
	if err != nil {
		return err
	}
	return nil
}
