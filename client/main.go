package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"strings"

	video "video2gif/video/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	os.Remove("saida.gif")

	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Digite o caminho absoluto do arquivo de vídeo: ")
	filePath, _ := reader.ReadString('\n')
	filePath = strings.TrimSpace(filePath)
	filePath = strings.Trim(filePath, `"`)
	filePath = strings.ReplaceAll(filePath, `\`, `/`)

	file, err := os.Open(filePath)
	if err != nil {
		log.Fatalf("Erro ao abrir arquivo: %v", err)
	}
	defer file.Close()

	limite100MB := 1024 * 1024 * 100
	conn, err := grpc.NewClient("localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultCallOptions(
			grpc.MaxCallRecvMsgSize(limite100MB),
			grpc.MaxCallSendMsgSize(limite100MB),
		),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	client := video.NewVideoConverterClient(conn)

	stream, err := client.ConvertToGif(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	log.Println("[Cliente] Enviando vídeo para conversão...")

	buf := make([]byte, 1024)
	for {
		n, err := file.Read(buf)
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatal(err)
		}

		stream.Send(&video.VideoChunk{Data: buf[:n]})
	}

	result, err := stream.CloseAndRecv()
	if err != nil {
		log.Fatal(err)
	}

	log.Println("[Cliente] Download concluído: saida.gif")

	os.WriteFile("saida.gif", result.GifData, 0644)
}
