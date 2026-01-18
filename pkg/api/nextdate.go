package api

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	// если повторение не нужно то возвратим пустую строку
	if repeat == "" {
		return "", nil
	}

	// парсим время выполненой задачи
	d, err := time.Parse(date_format, dstart)
	//fmt.Printf("Дата спарсена:%s", dstart)
	if err != nil {
		fmt.Printf("Дата не спарсена:%s", dstart)
		return "", err
	}
	/* if d.Equal(now.Truncate(24 * time.Hour)) {
		return d.Format(date_format), nil
	} */

	// делим на слайс наш repeat
	r := strings.Split(repeat, " ")

	switch r[0] {
	case "d":
		if len(r) == 2 {
			days, err := strconv.Atoi(r[1])
			if err != nil {
				return "", err
			} else if days > 400 || days < 1 {

				return "", err
			}
			fmt.Printf("Дней: %d и Прошло дальше \n", days)
			for {
				d = d.AddDate(0, 0, days)
				if afterNow(d, now) {
					break
				}
			}

		} else {
			return "", err
		}
	case "y":
		for {
			d = d.AddDate(1, 0, 0)
			if afterNow(d, now) {
				break
			}
		}
	default:
		return "", fmt.Errorf("некорректный формат повторения")
	}

	//var data time.Time

	//fmt.Println(now.Format(date_format))
	fmt.Println("Итоговое время = ", d.Format(date_format))
	return d.Format(date_format), nil
}

func afterNow(date, now time.Time) bool {
	return date.After(now)
}
