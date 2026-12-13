# Batch Upload

Experimento para entender como o envio de dados em lote pode tornar a ingestão de registros mais eficiente e previsível.

## Intenção

A proposta é comparar duas formas de cadastrar usuários:

- **Envio individual:** cada usuário é enviado em uma requisição separada.
- **Envio em lote:** vários usuários são enviados juntos em uma única requisição.

Essa comparação deve ajudar a observar o impacto de cada abordagem no número de requisições, no tempo de processamento e na experiência de quem consome a API. O projeto também serve para explorar decisões importantes desse tipo de operação: validação dos registros, tratamento de dados duplicados, consistência do processamento e clareza dos erros retornados.

O foco não é apenas aceitar uma lista de objetos, mas investigar como processá-la de forma confiável à medida que o volume de dados cresce.

## Escopo atual

A API já oferece operações para consultar usuários, cadastrar um usuário e removê-lo. O endpoint de cadastro em lote está registrado, mas seu processamento ainda não foi implementado. Portanto, o formato abaixo representa o contrato desejado para a experimentação, não uma funcionalidade concluída.

## Tecnologias

- Go
- Gin para a API HTTP
- PostgreSQL para persistência
- Bruno para exercitar as requisições

## Como executar

É necessário ter Go e PostgreSQL disponíveis. Configure as variáveis de conexão em um arquivo `.env` com base no `.env.example` e execute:

```bash
go run ./cmd
```

Por padrão, a API inicia na porta `8080`.

## API

| Método | Endpoint | Situação | Objetivo |
| --- | --- | --- | --- |
| `GET` | `/api/ping` | Disponível | Verificar se a API está respondendo. |
| `GET` | `/api/users` | Disponível | Consultar os usuários cadastrados. |
| `GET` | `/api/users/:id` | Disponível | Consultar um usuário pelo identificador. |
| `POST` | `/api/users` | Disponível | Cadastrar um usuário individualmente. |
| `DELETE` | `/api/users/:id` | Disponível | Remover um usuário pelo identificador. |
| `POST` | `/api/users/batch` | Em desenvolvimento | Enviar vários usuários em uma requisição. |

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

### Formato proposto para envio em lote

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

Ao implementar esse fluxo, será necessário definir e documentar como a API responde a listas com registros inválidos ou duplicados e se o processamento será integral ou poderá aceitar resultados parciais.
