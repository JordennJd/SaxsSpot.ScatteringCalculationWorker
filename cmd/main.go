package main

import (
	"SaxsSpot.ScatteringCalculationWorker/internal/config"
	"SaxsSpot.ScatteringCalculationWorker/internal/handlers"
	"context"
	"log"
)

func main() {
	config.LoadConfig()
	//options := config.GetClientOptions()

	kafka, err := config.GetKafkaOptions()

	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	handlers.CalculateParallelepipedScatteringHandler(kafka, ctx)

	//id, err := uuid.Parse("01986799-97f9-7c7d-b39a-f018a96dc5b1")
	//if err != nil {
	//	panic(err)
	//}
	//
	//result, err := client.GetNanosystemCalculationParameters(id, context.TODO())
	//
	//if err != nil {
	//	panic(err)
	//}
}
