# Projeto GRPC - Conversor de Vídeo para GIF

## Autores

- João Pedro Carlos da Silva
- Augusto Gonçalves Satiro

**Disciplina:** Computação Paralela e Distribuída

## Objetivo

Entender a comunicação via gRPC através de um projeto que implementa um servidor capaz de receber vídeos no formato `.mp4` e convertê-los para o formato `.gif`.

## Como Executar

### Servidor

1. Navegue até a pasta `server`
2. Execute o comando:

```bash
go run main.go converter.go
```

### Cliente

1. Navegue até a pasta `cliente`
2. Execute o comando:

```bash
go run main.go
```

**Funcionamento do Cliente:**

- O programa solicitará o caminho absoluto de um arquivo `.mp4`
- Realizará o envio para o servidor
- Exibirá mensagem de sucesso ou erro ao finalizar
