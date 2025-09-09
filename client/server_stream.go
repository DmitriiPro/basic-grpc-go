package main

import (
	"context"
	"io"
	"log"

	pb "github.com/DmitriiPro/grpc-demo-YT/proto"
)

func callSayHelloServerStream(names *pb.NamesList, client pb.GreetServiceClient) {
	log.Printf("Streaming started")
	
	stream, err := client.SayHelloServerStreaming(context.Background(), names)

	if err != nil {
		log.Fatalf("could not greet: %v", err)
	}

	for {
		res, err := stream.Recv()
		if err == io.EOF {
			break
		}

		if err != nil {
			log.Fatalf("Error while streaming: %v", err)
		}

		log.Printf("%s", res.Message)
	}

	log.Printf("Streaming finished")
}