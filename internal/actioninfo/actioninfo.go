package actioninfo

import "log"

type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

// вывод о всех тренировках и прогулках
func Info(dataset []string, dp DataParser) {
	for _, v := range dataset {
		if err := dp.Parse(v); err != nil {
			log.Println("error parse:", err)
			continue
		}
		info, err := dp.ActionInfo()
		if err != nil {
			log.Panicln("information generation error:", err)
		}
		log.Println(info)
	}
}
