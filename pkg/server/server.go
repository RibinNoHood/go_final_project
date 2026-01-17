package server

import (
	"fmt"
	"main/pkg/api"
	"net/http"
)

func Run() error {
	api.Init()

	fmt.Println("Запускаем сервер")
	err := http.ListenAndServe(":7540", nil)
	return err
}
