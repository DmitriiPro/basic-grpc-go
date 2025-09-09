package main

import (
	"context"
	 pb "github.com/DmitriiPro/grpc-demo-YT/proto"
)

//* одноноправленное апи

func (s *helloServer) SayHello(ctx context.Context, req *pb.NoParam) (*pb.HelloResponse, error) {

	return &pb.HelloResponse{
		Message: "привет дружочек, вот ты и попался!",
	}, nil
}