package api

import (
	"main/pkg/db"
	"net/http"
)

func getTaskHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		writeJSON(w, map[string]string{"error": "Метод не поддерживается"}, http.StatusMethodNotAllowed)
		return
	}

	var id string
	id = r.URL.Query().Get("id")
	//pars_id, err := strconv.Atoi(id)
	if id == "" {
		writeJSON(w, map[string]string{"error": "Не верны идентификатор"}, http.StatusMethodNotAllowed)
		return
	}
	task, err := db.GetTask(id)
	if err != nil {
		writeJSON(w, map[string]string{"error": "Не верны идентификатор"}, http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, task, http.StatusOK)
}
