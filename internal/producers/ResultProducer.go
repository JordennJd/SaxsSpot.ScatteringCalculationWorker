package producers

import (
	"SaxsSpot.ScatteringCalculationWorker/internal/config"
	"SaxsSpot.ScatteringCalculationWorker/internal/models"
	pb "SaxsSpot.ScatteringCalculationWorker/proto/progress-tracker/api/proto/models"
	pbservice "SaxsSpot.ScatteringCalculationWorker/proto/progress-tracker/api/proto/service"
	"context"
	"encoding/json"
	"google.golang.org/protobuf/types/known/wrapperspb"

	"github.com/segmentio/kafka-go"
	"log"
	"time"
)

func StartResultProducer(config *config.KafkaOptions, tracker pbservice.JobServiceClient, results chan *models.ScatteringResult, ctx context.Context) {
	w := &kafka.Writer{
		Addr:         kafka.TCP(config.Brokers...),
		Topic:        config.ResultTopic,
		Balancer:     &kafka.LeastBytes{},
		BatchSize:    100,
		BatchTimeout: 100 * time.Millisecond,
		RequiredAcks: kafka.RequireOne,
		Logger: kafka.LoggerFunc(func(msg string, args ...interface{}) {
			log.Printf("KAFKA: "+msg, args...)
		}),
		ErrorLogger: kafka.LoggerFunc(func(msg string, args ...interface{}) {
			log.Printf("KAFKA-ERROR: "+msg, args...)
		}),
	}

	defer func() {
		if err := w.Close(); err != nil {
			log.Printf("failed to close kafka writer: %v", err)
		}
	}()

	for {
		select {
		case result, ok := <-results:
			if !ok {
				return
			}
			value, err := json.Marshal(result)
			if err != nil {
				log.Printf("failed to marshal result: %v", err)
				_, err := tracker.CompleteJob(ctx, &pb.CompleteJobQuery{JobId: result.Request.RequestID, Message: wrapperspb.String(err.Error()), IsFailed: true})
				if err != nil {
					log.Printf("failed to notify jobservice: %v", err)
				}
				continue
			}

			msg := kafka.Message{
				Key:   []byte(result.Request.RequestID),
				Value: value,
				Time:  time.Now(),
			}

			writeCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
			err = w.WriteMessages(writeCtx, msg)

			cancel()

			if err != nil {
				log.Printf("failed to write message: %v", err)
				_, err := tracker.CompleteJob(ctx, &pb.CompleteJobQuery{JobId: result.Request.RequestID, Message: wrapperspb.String(err.Error()), IsFailed: true})
				if err != nil {
					log.Printf("failed to notify jobservice: %v", err)
				}
			}

		case <-ctx.Done():
			log.Println("stopping ResultProducer due to context cancellation")
			return
		}
	}
}
