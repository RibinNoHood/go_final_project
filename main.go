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

	err = server.Run()
	if err != nil {
		panic(err)
	}
	fmt.Println("Завершаем работу")
	defer db.Close()
}
