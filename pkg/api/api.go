package api

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

const date_format string = `20060102`

func handleIndex() http.Handler {
	err := os.Chdir("./web")
	if err != nil {
		log.Fatal(err)
	}
	webDir, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}

	return http.FileServer(http.Dir(webDir))
}
func nextDayHandler(res http.ResponseWriter, req *http.Request) {
	var t time.Time
	var err error
	query := req.URL.Query()
	nowStr := query.Get("now")
	//fmt.Println(nowStr)
	dateStr := query.Get("date")
	repeat := query.Get("repeat")

	if nowStr == "" || nowStr == " " {
		t = time.Now()
	} else {
		t, err = time.Parse(date_format, nowStr)
		if err != nil {
			http.Error(res, fmt.Sprintf("Invalid 'now' parameter: %v", err),
				http.StatusBadRequest)
			return
		}
	}

	s, err := NextDate(t, dateStr, repeat)
	if err != nil {
		http.Error(res, err.Error(), http.StatusBadRequest)
		return
	}
	res.Header().Set("Content-Type", "application/json")
	res.WriteHeader(http.StatusOK)
	res.Write([]byte(s))
}

func taskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		addTaskHandler(w, r)
	case http.MethodGet:
		getTaskHandler(w, r)
	case http.MethodPut:
		updateTaskHandler(w, r)
	case http.MethodDelete:
		deleteTaskHandler(w, r)
	default:
		writeJSON(w, map[string]string{"error": "метод не поддерживается"}, http.StatusMethodNotAllowed)
	}
}

func Init() {
	// Временная строка
	http.Handle("/", handleIndex())
	http.HandleFunc("/api/nextdate", nextDayHandler)
	http.HandleFunc("/api/task", taskHandler)
	http.HandleFunc("/api/tasks", respTaskHandler)
	http.HandleFunc("/api/task/done", doneTaskHandler)

}
