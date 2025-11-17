package main

import (
	"context"
	"log"
	"net"
	"os"

	pb "grpc-server/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type server struct {
	pb.UnimplementedReplicaServiceServer
	replicaNumber string
}

func (s *server) GetReplica(ctx context.Context, req *pb.Empty) (*pb.ReplicaResponse, error) {
	return &pb.ReplicaResponse{
		ReplicaNumber: s.replicaNumber,
		Hostname:      os.Getenv("HOSTNAME"),
	}, nil
}

func main() {
	replicaNumber := os.Getenv("REPLICA_NUMBER")
	if replicaNumber == "" {
		replicaNumber = "unknown"
	}

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterReplicaServiceServer(s, &server{replicaNumber: replicaNumber})
	reflection.Register(s)

	log.Printf("gRPC server listening on :50051 (replica: %s)", replicaNumber)
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
