# Batch Upload

Experimento para entender como o envio de dados em lote pode tornar a ingestão de registros mais eficiente e previsível.

## Intenção

A proposta é comparar duas formas de cadastrar usuários:

- **Envio individual:** cada usuário é enviado em uma requisição separada.
- **Envio em lote:** vários usuários são enviados juntos em uma única requisição.

Essa comparação deve ajudar a observar o impacto de cada abordagem no número de requisições, no tempo de processamento e na experiência de quem consome a API. O projeto também serve para explorar decisões importantes desse tipo de operação: validação dos registros, tratamento de dados duplicados, consistência do processamento e clareza dos erros retornados.

O foco não é apenas aceitar uma lista de objetos, mas investigar como processá-la de forma confiável à medida que o volume de dados cresce.

## Escopo atual

A API oferece operações para consultar usuários, cadastrar um usuário individualmente, removê-lo e processar cadastros em lote. O envio em lote aceita entre 1 e 100 usuários por requisição e permite processamento parcial: registros válidos são criados mesmo quando outros registros falham.

## Tecnologias

- Go
- Gin para a API HTTP
- PostgreSQL para persistência
- Bruno para exercitar as requisições

## Como executar

É necessário ter Go e PostgreSQL disponíveis. Configure as variáveis de conexão em um arquivo `.env` com base no `.env.example` e execute:

```bash
make start-db
make start-dev
```

Por padrão, a API inicia na porta `8080`.

`make start-db` inicia o PostgreSQL em um container Docker. `make stop-db` para o banco mantendo os dados, enquanto `make reset-db` recria o banco do zero.

## API

| Método | Endpoint | Situação | Objetivo |
| --- | --- | --- | --- |
| `GET` | `/api/ping` | Disponível | Verificar se a API está respondendo. |
| `GET` | `/api/users` | Disponível | Consultar os usuários cadastrados. |
| `GET` | `/api/users/:id` | Disponível | Consultar um usuário pelo identificador. |
| `POST` | `/api/users` | Disponível | Cadastrar um usuário individualmente. |
| `DELETE` | `/api/users/:id` | Disponível | Remover um usuário pelo identificador. |
| `POST` | `/api/users/batch` | Disponível | Cadastrar vários usuários em uma requisição. |

### Cadastro individual

```http
POST /api/users
Content-Type: application/json
```

```json
{
  "name": "Diana",
  "email": "diana@example.com"
}
```

O nome deve ter pelo menos três caracteres e o e-mail deve ser válido. Nome e e-mail não podem estar duplicados.

### Cadastro em lote

```http
POST /api/users/batch
Content-Type: application/json
```

```json
{
  "users": [
    {
      "name": "Diana",
      "email": "diana@example.com"
    },
    {
      "name": "Edward",
      "email": "edward@example.com"
    },
    {
      "name": "Fiona",
      "email": "fiona@example.com"
    }
  ]
}
```

O lote deve conter de 1 a 100 usuários. Cada item deve informar `name` e um `email` válido. O processamento é parcial: usuários novos são inseridos no banco e falhas por nome duplicado, e-mail duplicado ou erro de criação são informadas na resposta.

Exemplo de resposta:

```json
{
  "batch_id": "",
  "total": 3,
  "success": 2,
  "failed": 1,
  "errors": [
    {
      "index": 2,
      "reason": "E-mail 'diana@example.com' já cadastrado"
    }
  ]
}
```

O campo `index` corresponde à posição do usuário dentro do array `users`, iniciando em `0`. Atualmente a resposta usa status HTTP `200` mesmo quando parte dos registros falha.
