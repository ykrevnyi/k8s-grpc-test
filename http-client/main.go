package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	pb "http-client/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

var (
	grpcClient pb.ReplicaServiceClient
	grpcConn   *grpc.ClientConn
)

type Response struct {
	ReplicaNumber string `json:"replica_number"`
	Hostname      string `json:"hostname"`
}

func main() {
	grpcServerAddr := os.Getenv("GRPC_SERVER_ADDR")
	if grpcServerAddr == "" {
		grpcServerAddr = "grpc-server:50051"
	}

	var err error
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	grpcConn, err = grpc.DialContext(ctx, grpcServerAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
	)
	if err != nil {
		log.Fatalf("Failed to connect to gRPC server: %v", err)
	}
	defer grpcConn.Close()

	grpcClient = pb.NewReplicaServiceClient(grpcConn)
	log.Printf("Connected to gRPC server at %s", grpcServerAddr)

	http.HandleFunc("/", handleRoot)
	http.HandleFunc("/call", handleCall)
	http.HandleFunc("/call-multiple", handleCallMultiple)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("HTTP server listening on :%s", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("Failed to start HTTP server: %v", err)
	}
}

func handleRoot(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "gRPC Load Balancing Test Client\n\n")
	fmt.Fprintf(w, "Endpoints:\n")
	fmt.Fprintf(w, "  GET /call - Make a single gRPC call\n")
	fmt.Fprintf(w, "  GET /call-multiple?count=10 - Make multiple gRPC calls\n")
}

func handleCall(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	resp, err := grpcClient.GetReplica(ctx, &pb.Empty{})
	if err != nil {
		http.Error(w, fmt.Sprintf("gRPC call failed: %v", err), http.StatusInternalServerError)
		return
	}

	response := Response{
		ReplicaNumber: resp.ReplicaNumber,
		Hostname:      resp.Hostname,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func handleCallMultiple(w http.ResponseWriter, r *http.Request) {
	countStr := r.URL.Query().Get("count")
	count := 10
	if countStr != "" {
		fmt.Sscanf(countStr, "%d", &count)
	}

	results := make(map[string]int)
	var responses []Response

	for i := 0; i < count; i++ {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		resp, err := grpcClient.GetReplica(ctx, &pb.Empty{})
		cancel()

		if err != nil {
			http.Error(w, fmt.Sprintf("gRPC call failed: %v", err), http.StatusInternalServerError)
			return
		}

		results[resp.ReplicaNumber]++
		responses = append(responses, Response{
			ReplicaNumber: resp.ReplicaNumber,
			Hostname:      resp.Hostname,
		})
	}

	output := map[string]interface{}{
		"total_calls":  count,
		"distribution": results,
		"calls":        responses,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(output)
}
