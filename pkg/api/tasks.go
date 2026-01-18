package api

import (
	"main/pkg/db"
	"net/http"
)

const taskCount = 50

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func respTaskHandler(w http.ResponseWriter, r *http.Request) {
	tasks, err := db.Tasks(taskCount) // в параметре максимальное количество записей
	if err != nil {
		writeJSON(w, map[string]string{"error": "Не указан заголовок задачи"}, http.StatusBadRequest)
		// здесь вызываете функцию, которая возвращает ошибку в JSON
		// её желательно было реализовать на предыдущем шаге
		// ...
		return
	}
	if tasks == nil {
		tasks = []*db.Task{}

	}
	writeJSON(w, TasksResp{
		Tasks: tasks,
	}, 200)
}
