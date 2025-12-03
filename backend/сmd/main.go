package main

import (
	"calc-project/internal/calculationService"
	"calc-project/internal/db"
	"calc-project/internal/handlers"
	"log"
	"net/http"
)

func main() {
	database := db.Connect()

	repo := calculationService.NewCalculationRepository(database)
	service := calculationService.NewCalculationService(repo)

	handler := handlers.NewCalculationHandler(service)

	http.Handle("/calc/", http.HandlerFunc(handler.CalcHandler))

	log.Println("Server started at :9000")
	if err := http.ListenAndServe(":9000", nil); err != nil {
		log.Fatal(err)
	}
}
