package server

import (
	"fmt"
	"main/pkg/api"
	"net/http"
)

func Run() error {
	api.Init()

	port := ":7540"

	fmt.Printf("Запускаем сервер на порту %s\n", port)
	err := http.ListenAndServe(port, nil)
	return err
}
