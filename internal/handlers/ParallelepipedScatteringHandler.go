package handlers

import (
	"SaxsSpot.ScatteringCalculationWorker/external/clients"
	"SaxsSpot.ScatteringCalculationWorker/internal/config"
	"SaxsSpot.ScatteringCalculationWorker/internal/models"
	"SaxsSpot.ScatteringCalculationWorker/internal/workers"
	"context"
	"encoding/json"
	"fmt"
	"log"
)
import "github.com/segmentio/kafka-go"

func CalculateParallelepipedScatteringHandler(config *config.KafkaOptions, context context.Context) {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  config.Brokers,
		GroupID:  config.GroupID,
		Topic:    config.Topic,
		MaxBytes: 10e6, // 10MB
	})
	req, res := worker(context)

	go func() {
		<-context.Done()
		if err := r.Close(); err != nil {
			log.Fatal("failed to close reader:", err)
		}
	}()

	for {
		m, err := r.FetchMessage(context)
		if err != nil {
			log.Println(err)
			break
		}
		log.Println("received message: ", string(m.Key), "at ", m.Topic)
		message := models.CalculateScatteringRequest{}
		err = json.Unmarshal(m.Value, &message)

		if err != nil {
			log.Println(err)
			break
		}

		req <- message
		result := <-res
		err = r.CommitMessages(context, m)
		if err != nil {
			log.Println(err)
		} else {
			log.Println("message proceed", string(m.Key), "at ", m.Topic)
			fmt.Println(result)
		}

	}

	if err := r.Close(); err != nil {
		log.Fatal("failed to close reader:", err)
	}
}

func worker(ctx context.Context) (chan models.CalculateScatteringRequest, chan *models.ScatteringResult) {
	requests := make(chan models.CalculateScatteringRequest)
	client := clients.NewNanosystemServiceClient(config.GetClientOptions())
	w := workers.NewCalculateParallelepipedScatteringWorker(client, ctx, requests)

	go w.Start()
	return requests, w.Results
}
