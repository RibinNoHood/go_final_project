package api

import (
	"encoding/json"
	"main/pkg/db"
	"net/http"
)

func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	defer r.Body.Close() // Явно закрываем тело запроса

	if r.Method != http.MethodPut {
		writeJSON(w, map[string]string{"error": "Метод не поддерживается"}, http.StatusMethodNotAllowed)
		return
	}

	//  Десериализация JSON из тела запроса
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJSON(w, map[string]string{"error": "Ошибка десериализации JSON"}, http.StatusBadRequest)
		return
	}

	// Проверка обязательного поля title
	if task.Title == "" {
		writeJSON(w, map[string]string{"error": "Не указан заголовок задачи"}, http.StatusBadRequest)
		return
	}

	//  Проверка и корректировка даты
	if err := checkDate(&task); err != nil {
		writeJSON(w, map[string]string{"error": "Некорректная дата или правило повторения"}, http.StatusBadRequest)
		return
	}

	//  Добавление задачи в базу данных
	err := db.UpdateTask(&task)
	if err != nil {
		writeJSON(w, map[string]string{"error": "Ошибка при обновлении задачи"}, http.StatusInternalServerError)
		return
	}

	// Возврат идентификатора задачи
	writeJSON(w, map[string]int64{}, http.StatusOK)
}
