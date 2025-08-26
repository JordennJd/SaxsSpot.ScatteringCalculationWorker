package handlers

import (
	"SaxsSpot.ScatteringCalculationWorker/external/clients"
	"SaxsSpot.ScatteringCalculationWorker/internal/config"
	"SaxsSpot.ScatteringCalculationWorker/internal/models"
	"SaxsSpot.ScatteringCalculationWorker/internal/workers"
	pb "SaxsSpot.ScatteringCalculationWorker/proto/progress-tracker/api/proto/models"
	pbservice "SaxsSpot.ScatteringCalculationWorker/proto/progress-tracker/api/proto/service"
	"context"
	"fmt"
	"google.golang.org/protobuf/types/known/wrapperspb"

	"encoding/json"
	"log"
)
import "github.com/segmentio/kafka-go"

func CalculateParallelepipedScatteringHandler(config *config.KafkaOptions, tracker pbservice.JobServiceClient, context context.Context,
	result chan *models.ScatteringResult) {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        config.Brokers,
		GroupID:        config.GroupID,
		Topic:          config.Topic,
		MaxBytes:       10e6, // 10MB
		CommitInterval: 0,
		Logger: kafka.LoggerFunc(func(msg string, args ...interface{}) {
			log.Printf("KAFKA: "+msg, args...)
		}),
		ErrorLogger: kafka.LoggerFunc(func(msg string, args ...interface{}) {
			log.Printf("KAFKA-ERROR: "+msg, args...)
		}),
	})
	errs := make(chan models.ScatteringError)
	defer close(errs)
	req, res := worker(context, &errs)
	defer func() {
		log.Println("CalculateParallelepipedScatteringHandler shut down")
		if err := r.Close(); err != nil {
			log.Printf("failed to close kafka writer: %v", err)
		}
	}()
	go func() {
		for {
			select {
			case scatteringError := <-errs:
				_, err := tracker.CompleteJob(context, &pb.CompleteJobQuery{JobId: scatteringError.RequestId, Message: wrapperspb.String(scatteringError.Err.Error()), IsFailed: true})
				if err != nil {
					log.Println(err)
				}
			case msg := <-res:
				log.Printf("result with id: %v handled", msg.Request.RequestID)
				result <- msg
			case <-context.Done():
				if err := r.Close(); err != nil {
					log.Fatal("failed to close reader:", err)
				}
			}
		}

	}()

	for {
		m, err := r.FetchMessage(context)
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

		_, err = tracker.StartJob(context, &pb.StartJobQuery{JobId: message.RequestID})
		req <- message
		if err != nil {
			log.Println(err)
		}
		if err := r.CommitMessages(context, m); err != nil {
			fmt.Printf("failed to commit message: %v\n", err)
		}
		log.Println("message proceed", string(m.Key), "at ", m.Topic)

	}
}

func worker(ctx context.Context, errs *chan models.ScatteringError) (chan models.CalculateScatteringRequest, chan *models.ScatteringResult) {
	requests := make(chan models.CalculateScatteringRequest)
	client := clients.NewNanosystemServiceClient(config.GetClientOptions())
	w := workers.NewCalculateParallelepipedScatteringWorker(client, ctx, requests, errs)

	go w.Start()
	return requests, w.Results
}
