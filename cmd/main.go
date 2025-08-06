package main

import (
	"SaxsSpot.ScatteringCalculationWorker/internal/config"
	"SaxsSpot.ScatteringCalculationWorker/internal/handlers"
	"SaxsSpot.ScatteringCalculationWorker/internal/models"
	"SaxsSpot.ScatteringCalculationWorker/internal/producers"
	"context"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
)

func main() {
	config.LoadConfig()

	wg := &sync.WaitGroup{}
	kafka, err := config.GetKafkaOptions()

	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	results := make(chan *models.ScatteringResult)
	defer close(results)
	go func() {
		wg.Add(1)
		producers.StartResultProducer(kafka, results, ctx)
		wg.Done()
	}()
	go func() {
		wg.Add(1)
		handlers.CalculateParallelepipedScatteringHandler(kafka, ctx, results)
		wg.Done()
	}()

	quit := make(chan os.Signal, 1)

	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down gracefully...")
	cancel()

	wg.Wait()
}
