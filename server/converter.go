package main

import (
	"context"
	"io"
	"log"
	"os"
	"os/exec"
	video "video2gif/video/proto"
)

type ServidorGRPC struct {
	video.UnimplementedVideoConverterServer
}

func (s *ServidorGRPC) ConvertToGif(stream video.VideoConverter_ConvertToGifServer) error {
	log.Println("[Servidor] Recebendo solicitação de conversão...")

	input := "input.mp4"
	output := "output.gif"
	os.Remove(input)
	os.Remove(output)

	file, err := os.Create(input)
	if err != nil {
		return err
	}
	defer file.Close()

	for {
		chunk, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		file.Write(chunk.Data)
	}

	cmd := exec.CommandContext(context.Background(), "ffmpeg", "-i", input, output)
	if err := cmd.Run(); err != nil {
		return err
	}

	gifData, _ := os.ReadFile(output)

	log.Println("[Servidor] Devolvendo resposta...")
	return stream.SendAndClose(&video.GifFile{GifData: gifData})
}
