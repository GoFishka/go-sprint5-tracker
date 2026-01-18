package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	// TODO: добавить методы
	Parse(datastring string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	// TODO: реализовать функцию

	for _, data := range dataset {
		err := dp.Parse(data)
		if err != nil {
			log.Println("Ошибка парсинга данных:", err.Error())
			continue
		}

		info, err := dp.ActionInfo()
		if err != nil {
			log.Println("Ошибка получения информации:", err.Error())
			continue
		}

		fmt.Println(info)
	}
}
