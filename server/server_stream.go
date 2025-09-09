package main

import (
	"log"
	"time"

	pb "github.com/DmitriiPro/grpc-demo-YT/proto"
)

func (s *helloServer) SayHelloServerStreaming(req *pb.NamesList, stream pb.GreetService_SayHelloServerStreamingServer) ( error) {
	log.Printf("got request with names: %v", req.Names)

	for _, name := range req.Names {
		respName := &pb.HelloResponse{
			Message: "Hello " + name,
		}

		if err := stream.Send(respName); err != nil {
			return err
		}
		time.Sleep(time.Second * 2)
	}	

	return nil
}