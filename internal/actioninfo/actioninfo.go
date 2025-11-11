package actioninfo

import (
	"log"
)

type DataParser interface {
	Parse(string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for _, ch := range dataset {
		err := dp.Parse(ch)
		if err != nil {
			log.Printf("Ошибка парсинга: %v\n", err)
			continue
		}

		info, err := dp.ActionInfo()
		if err != nil {
			log.Printf("Ошибка при получении информации: %v\n", err)
			continue
		}
		log.Println(info)
	}
}
