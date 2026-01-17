package api

import (
	"main/pkg/db"
	"net/http"
)

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodDelete {
		writeJSON(w, map[string]string{"error": "Метод не поддерживается"}, http.StatusMethodNotAllowed)
		return
	}

	var id string
	id = r.URL.Query().Get("id")

	if id == "" {
		writeJSON(w, map[string]string{"error": "Не верны идентификатор"}, http.StatusMethodNotAllowed)
		return
	}
	_, err := db.GetTask(id)
	if err != nil {
		writeJSON(w, map[string]string{"error": "Не верны идентификатор"}, http.StatusMethodNotAllowed)
		return
	}
	err = db.DeleteTask(id)
	if err != nil {
		writeJSON(w, map[string]string{"error": "Ошибка при удалении задачи"}, http.StatusMethodNotAllowed)
	}
	writeJSON(w, map[string]int64{}, http.StatusOK)
}
