package main

import (
	"fmt"
	"main/pkg/db"
	"main/pkg/server"

	//"net/http"
	"os"
)

func main() {
	dbFile := "scheduler.db"
	_, err := os.Stat(dbFile)

	install := os.IsNotExist(err)

	err = db.Init(dbFile, install)
	if err != nil {
		panic(err)
	}

	defer db.Close()
	err = server.Run()
	if err != nil {
		panic(err)
	}
	fmt.Println("Завершаем работу")
}
