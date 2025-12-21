package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"SaxsSpot.ScatteringCalculationWorker/internal/config"
	"SaxsSpot.ScatteringCalculationWorker/internal/handlers"
	"SaxsSpot.ScatteringCalculationWorker/internal/models"
	"SaxsSpot.ScatteringCalculationWorker/internal/producers"
	pbservice "SaxsSpot.ScatteringCalculationWorker/proto/progress-tracker/api/proto/service"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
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
	tracker, err := config.GetTrackerOptions()
	if err != nil {
		log.Fatal(err)
	}
	ctx = metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+tracker.Token)
	grpcTracker := InitGrpcTracker(tracker, ctx)
	if grpcTracker == nil {
		log.Fatal("Failed to initialize gRPC tracker client")
	}

	results := make(chan *models.ScatteringResult)
	defer close(results)
	go func() {
		wg.Add(1)
		producers.StartResultProducer(kafka, *grpcTracker, results, ctx)
		wg.Done()
	}()
	go func() {
		wg.Add(1)
		handlers.CalculateScatteringHandler(kafka, *grpcTracker, ctx, results)
		wg.Done()
	}()

	quit := make(chan os.Signal, 1)

	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down gracefully...")
	cancel()

	wg.Wait()
}

func InitGrpcTracker(options *config.TrackerOptions, ctx context.Context) *pbservice.JobServiceClient {
	conn, err := grpc.NewClient(
		options.URL,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)

	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}

	go func() {
		<-ctx.Done()
		conn.Close()
	}()
	client := pbservice.NewJobServiceClient(conn)
	return &client
}
