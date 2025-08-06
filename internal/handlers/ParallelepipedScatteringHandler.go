package handlers

import (
	"SaxsSpot.ScatteringCalculationWorker/external/clients"
	"SaxsSpot.ScatteringCalculationWorker/internal/config"
	"SaxsSpot.ScatteringCalculationWorker/internal/models"
	"SaxsSpot.ScatteringCalculationWorker/internal/workers"
	"context"
	"encoding/json"
	"log"
)
import "github.com/segmentio/kafka-go"

func CalculateParallelepipedScatteringHandler(config *config.KafkaOptions, context context.Context,
	result chan *models.ScatteringResult) {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  config.Brokers,
		GroupID:  config.GroupID,
		Topic:    config.Topic,
		MaxBytes: 10e6, // 10MB
		Logger: kafka.LoggerFunc(func(msg string, args ...interface{}) {
			log.Printf("KAFKA: "+msg, args...)
		}),
		ErrorLogger: kafka.LoggerFunc(func(msg string, args ...interface{}) {
			log.Printf("KAFKA-ERROR: "+msg, args...)
		}),
	})
	req, res := worker(context)

	defer func() {
		log.Println("CalculateParallelepipedScatteringHandler shut down")
		if err := r.Close(); err != nil {
			log.Printf("failed to close kafka writer: %v", err)
		}
	}()
	go func() {
		<-context.Done()
		if err := r.Close(); err != nil {
			log.Fatal("failed to close reader:", err)
		}
	}()

	for {
		m, err := r.ReadMessage(context)
		if err != nil {
			log.Println(err)
			break
		}
		log.Println("received message: ", string(m.Key), "at ", m.Topic)
		message := models.CalculateScatteringRequest{RequestID: string(m.Key)}
		err = json.Unmarshal(m.Value, &message)

		if err != nil {
			log.Println(err)
			break
		}

		req <- message
		result <- <-res
		if err != nil {
			log.Println(err)
		} else {
			log.Println("message proceed", string(m.Key), "at ", m.Topic)
		}
	}
}

func worker(ctx context.Context) (chan models.CalculateScatteringRequest, chan *models.ScatteringResult) {
	requests := make(chan models.CalculateScatteringRequest)
	client := clients.NewNanosystemServiceClient(config.GetClientOptions())
	w := workers.NewCalculateParallelepipedScatteringWorker(client, ctx, requests)

	go w.Start()
	return requests, w.Results
}
