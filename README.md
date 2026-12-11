# Batch Upload

## Sobre o projeto

O **Batch Upload** é um experimento em Go para estudar o envio e o processamento de usuarios em lote. O projeto usa a API do Gin para disponibilizar endpoints HTTP simples que podem evoluir para cenarios de upload individual e batch.

O objetivo do experimento e comparar o envio de um usuario por requisicao com o envio de varios usuarios em uma unica requisicao, observando a forma de organizacao da API, o payload e o tratamento das respostas.

## Tecnologias

- Go
- Gin
- Bruno, para colecao e testes dos endpoints

## Executando o projeto

O servidor inicia na porta `8080`:

```bash
go run ./cmd
```

A API ficara disponivel em `http://localhost:8080`.

## Endpoints

| Metodo | Endpoint | Descricao |
| --- | --- | --- |
| `GET` | `/api/ping` | Verifica se a API esta respondendo. |
| `GET` | `/api/users` | Retorna a lista de usuarios cadastrados no experimento. |
| `POST` | `/api/users` | Envia e cadastra um usuario. |
| `POST` | `/api/users/batch` | Envia e processa varios usuarios em uma unica requisicao. |

> Atualmente, a implementacao disponibiliza os endpoints `GET /api/ping` e `GET /api/users`. Os endpoints `POST` abaixo documentam o contrato planejado para o experimento de batch upload.

### GET Ping

```http
GET /api/ping
```

Resposta:

```json
{
  "message": "pong",
  "data": null
}
```

### GET Users

```http
GET /api/users
```

Resposta:

```json
{
  "message": "Users retrieved successfully",
  "data": [
    "Alice",
    "Bob",
    "Charlie"
  ]
}
```

### POST User

```http
POST /api/users
Content-Type: application/json
```

Body:

```json
{
  "name": "Diana"
}
```

Resposta esperada:

```json
{
  "message": "User created successfully",
  "data": {
    "name": "Diana"
  }
}
```

### POST Users Batch

```http
POST /api/users/batch
Content-Type: application/json
```

Body:

```json
{
  "users": [
    {
      "name": "Diana"
    },
    {
      "name": "Edward"
    },
    {
      "name": "Fiona"
    }
  ]
}
```

Resposta esperada:

```json
{
  "message": "Users uploaded successfully",
  "data": {
    "received": 3,
    "processed": 3
  }
}
```