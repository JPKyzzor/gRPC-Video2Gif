package main

import (
	"log"
	"net"
	video "video2gif/video/proto"

	"google.golang.org/grpc"
)

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal(err)
	}

	limite100MB := 1024 * 1024 * 100
	grpcServer := grpc.NewServer(
		grpc.MaxRecvMsgSize(limite100MB),
		grpc.MaxSendMsgSize(limite100MB),
	)
	video.RegisterVideoConverterServer(grpcServer, &ServidorGRPC{})

	log.Println("[Servidor] Recebendo solicitações em :50051...")
	grpcServer.Serve(lis)
}
