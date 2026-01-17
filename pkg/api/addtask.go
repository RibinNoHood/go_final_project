package api

import (
	"encoding/json"
	"fmt"
	"main/pkg/db"
	"net/http"
	"time"
)

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close() // Явно закрываем тело запроса

	if r.Method != http.MethodPost {
		writeJSON(w, map[string]string{"error": "Метод не поддерживается"}, http.StatusMethodNotAllowed)
		return
	}

	var task db.Task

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
	id, err := db.AddTask(&task)
	if err != nil {
		writeJSON(w, map[string]string{"error": "Ошибка при добавлении задачи"}, http.StatusInternalServerError)
		return
	}

	// Возврат идентификатора задачи
	writeJSON(w, map[string]int64{"id": id}, http.StatusCreated)
}

// checkDate — проверяет и корректирует поле Date задачи
func checkDate(task *db.Task) error {
	now := time.Now()
	if task.Date == "" {
		task.Date = now.Format(date_format)
		return nil
	}

	// Парсим дату из строки
	t, err := time.Parse(date_format, task.Date)
	if err != nil {
		return fmt.Errorf("некорректный формат даты: %s. Ожидаемый формат: %s", task.Date, date_format)
	}

	// Если правило повторения указано — проверяем его и вычисляем следующую дату
	var next string
	if task.Repeat != "" {
		if t.Equal(now.Truncate(24 * time.Hour)) {
			return nil
		}
		next, err = NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return fmt.Errorf("некорректный формат повторения: %s", task.Repeat)
		}
	}

	// Проверяем если сегодня (now) больше task.Date (t) (используем afterNow из пакета api)
	if afterNow(now, t) {
		if len(task.Repeat) == 0 {
			// если правила повторения нет, то берём сегодняшнее число
			task.Date = now.Format(date_format)
		} else {
			// в противном случае, берём вычисленную ранее следующую дату
			task.Date = next
		}
	}
	return nil
}

// writeJson отправляет данные в формате JSON
func writeJSON(w http.ResponseWriter, data any, status int) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
