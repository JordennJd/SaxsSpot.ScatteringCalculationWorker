package handlers

import (
	"context"
	"errors"
	"fmt"

	"SaxsSpot.ScatteringCalculationWorker/external/clients"
	models2 "SaxsSpot.ScatteringCalculationWorker/internal/common/models"
	"SaxsSpot.ScatteringCalculationWorker/internal/config"
	"SaxsSpot.ScatteringCalculationWorker/internal/models"
	"SaxsSpot.ScatteringCalculationWorker/internal/workers"
	pb "SaxsSpot.ScatteringCalculationWorker/proto/progress-tracker/api/proto/models"
	pbservice "SaxsSpot.ScatteringCalculationWorker/proto/progress-tracker/api/proto/service"
	"google.golang.org/protobuf/types/known/wrapperspb"

	"encoding/json"
	"log"

	"github.com/segmentio/kafka-go"
)

func CalculateScatteringHandler(config *config.KafkaOptions, tracker pbservice.JobServiceClient, context context.Context,
	result chan *models.ScatteringResult) {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        config.Brokers,
		GroupID:        config.GroupID,
		Topic:          config.Topic,
		MaxBytes:       10e6,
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
	preq, pres := pworker(context, &errs)
	sreq, sres := sworker(context, &errs)

	defer func() {
		log.Println("CalculateScatteringHandler shut down")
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
			case msg := <-pres:
				log.Printf("result with id: %v handled", msg.Request.RequestID)
				result <- msg
			case msg := <-sres:
				log.Printf("result with id: %v handled", msg.Request.RequestID)
				result <- msg
			case <-context.Done():
				return
			}
		}

	}()

	for {
		m, err := r.FetchMessage(context)
		if err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				log.Println("Context canceled, stopping message fetch")
				return
			}
			log.Printf("Error fetching message: %v", err)
			continue
		}
		log.Println("received message: ", string(m.Key), "at ", m.Topic)

		message := models.CalculateScatteringRequest{RequestID: string(m.Key)}
		err = json.Unmarshal(m.Value, &message)

		if err != nil {
			log.Printf("Error unmarshaling message: %v", err)
			// Try to notify tracker about the error
			if message.RequestID != "" {
				_, _ = tracker.CompleteJob(context, &pb.CompleteJobQuery{
					JobId:   message.RequestID,
					Message: wrapperspb.String(fmt.Sprintf("Failed to unmarshal message: %v", err)),
					IsFailed: true,
				})
			}
			// Commit message to avoid reprocessing
			if err := r.CommitMessages(context, m); err != nil {
				log.Printf("failed to commit message after unmarshal error: %v\n", err)
			}
			continue
		}

		_, err = tracker.StartJob(context, &pb.StartJobQuery{JobId: message.RequestID})
		if err != nil {
			log.Printf("Error starting job %s: %v", message.RequestID, err)
			// Don't panic, just log and continue - the job will be marked as failed later
			// Commit message to avoid infinite retry loop
			if err := r.CommitMessages(context, m); err != nil {
				log.Printf("failed to commit message after StartJob error: %v\n", err)
			}
			continue
		}
		
		if message.ParticleKind == models2.Parallelepiped {
			select {
			case <-context.Done():
				return
			case preq <- message:
			}
		}
		if message.ParticleKind == models2.Sphere {
			select {
			case <-context.Done():
				return
			case sreq <- message:
			}
		}

		if err := r.CommitMessages(context, m); err != nil {
			log.Printf("failed to commit message: %v\n", err)
		}
		log.Println("message proceed", string(m.Key), "at ", m.Topic)
	}
}

func pworker(ctx context.Context, errs *chan models.ScatteringError) (chan models.CalculateScatteringRequest, chan *models.ScatteringResult) {
	requests := make(chan models.CalculateScatteringRequest)
	client := clients.NewNanosystemServiceClient(config.GetClientOptions())
	w := workers.NewCalculateParallelepipedScatteringWorker(client, ctx, requests, errs)

	go w.Start()
	return requests, w.Results
}

func sworker(ctx context.Context, errs *chan models.ScatteringError) (chan models.CalculateScatteringRequest, chan *models.ScatteringResult) {
	requests := make(chan models.CalculateScatteringRequest)
	client := clients.NewNanosystemServiceClient(config.GetClientOptions())
	w := workers.NewCalculateSphereScatteringWorker(client, ctx, requests, errs)

	go w.Start()
	return requests, w.Results
}
