package personaldata

import "fmt"

type Personal struct {
	// TODO: добавить поля
	Name   string  // имя пользователя
	Weight float64 // вес в килограммах
	Height float64 // рост в метрах
}

func (p Personal) Print() {
	// TODO: реализовать функцию
	fmt.Printf("Имя: %s\nВес: %.2f кг.\nРост: %.2f м.\n", p.Name, p.Weight, p.Height)
}
