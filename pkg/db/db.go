package db

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

const schema string = `CREATE TABLE scheduler (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    date VARCHAR(8) NOT NULL DEFAULT '',
    title VARCHAR(64) NOT NULL DEFAULT '',
    comment TEXT NOT NULL DEFAULT '',
    repeat VARCHAR(128) NOT NULL DEFAULT ''
);
CREATE INDEX scheduler_date ON scheduler (date);`

var db *sql.DB

func Init(dbFile string, install bool) error {
	var err error
	fmt.Println("Открываем ДБ")
	db, err = sql.Open("sqlite", "../"+dbFile)
	if err != nil {

		fmt.Println("Не открылся ДБ")
	}

	if install {
		fmt.Println("Создаем ДБ")
		_, err = db.Exec(schema)
		if err != nil {
			fmt.Println(err)
		}
	}
	fmt.Println("ДБ открыто")
	return nil
}

func Close() {
	fmt.Println("ДБ закрыто")
	db.Close()
}
