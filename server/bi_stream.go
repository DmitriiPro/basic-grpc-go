package main

import (
	"io"
	"log"

	pb "github.com/DmitriiPro/grpc-demo-YT/proto"
)

//* двустороння передача данных

func (s *helloServer) SayHelloBidirectionalStreaming(stream pb.GreetService_SayHelloBidirectionalStreamingServer) error {

	for {
		req, err := stream.Recv()

		if err == io.EOF {
			return nil
		}

		if err != nil {
			return err
		}

		log.Printf("Got request with name %s", req.Name)

		respName := &pb.HelloResponse{
			Message: "Cool Mushroom " + req.Name,
		}

		if err := stream.Send(respName); err != nil {
			return err
		}
	}

}
