package main

import (
	"log"

	"Primrose/repo"
)

func main() {
	// подключение к бд
	r := repo.New()
	defer r.DB.Close()

	// таблицы
	r.InitTables()

	log.Println("Программа успешно запущена. База готова к работе.")
}
