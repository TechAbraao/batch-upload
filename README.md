# Batch Upload

Experimento para entender como o envio de dados em lote pode tornar a ingestão de registros mais eficiente e previsível.

## Intenção

A proposta é comparar duas formas de cadastrar usuários:

- **Envio individual:** cada usuário é enviado em uma requisição separada.
- **Envio em lote:** vários usuários são enviados juntos em uma única requisição.

O projeto explora validação dos registros, tratamento de dados duplicados, processamento parcial, persistência de histórico e clareza das respostas da API.

## Funcionalidades

- Consulta de disponibilidade da API.
- Listagem e consulta de usuários por ID.
- Cadastro individual com validação e verificação de duplicidade.
- Exclusão de usuários por ID.
- Cadastro de 1 a 100 usuários por lote, com processamento parcial.
- Registro do status e consulta do histórico resumido dos uploads em lote.
- Migração automática das tabelas de usuários e histórico ao iniciar a aplicação.

## Tecnologias

- Go
- Gin para a API HTTP
- GORM para acesso ao banco de dados
- PostgreSQL para persistência
- Bruno para exercitar as requisições
- Docker Compose para executar o PostgreSQL localmente

## Estrutura do projeto

```text
batch-upload/
├── bruno/                  # Requisições de exemplo para testar a API
├── .circleci/
│   └── config.yml          # Pipeline de testes e build no CircleCI
├── .vscode/                # Configuração reservada para o VS Code
├── cmd/
│   └── main.go             # Inicialização, conexão e migrações do banco
├── docs/
│   └── collections/        # Exemplos de payloads
├── infra/
│   └── composes/
│       └── docker-compose-dev.yml
├── tests/                  # Testes de validação
├── internal/
│   ├── database.go         # Conexão com PostgreSQL
│   ├── http.go             # Configuração das rotas
│   ├── methods.go          # Handlers e operações da API
│   ├── models.go           # Modelos persistidos pelo GORM
│   ├── requests.go         # Estruturas e regras de validação de entrada
│   ├── responses.go        # Formatos de resposta
│   ├── schemas.go          # Estruturas auxiliares
│   ├── settings.go         # Configuração por variáveis de ambiente
│   ├── status.go           # Constantes de status de lote
│   ├── utils.go            # Utilitários de validação
│   └── validators.go       # Arquivo reservado para validadores
├── .env.example            # Exemplo de configuração local
├── LICENSE
├── Makefile                # Comandos de desenvolvimento e banco
├── go.mod
├── go.sum
└── README.md
```

## Integração contínua

O pipeline do CircleCI está definido em `.circleci/config.yml`. Após conectar o repositório ao CircleCI, o workflow executa `go test ./...` e `go build ./...` usando Go 1.27.4. As dependências e o cache de build do Go são armazenados entre execuções para acelerar o pipeline.

## Como executar

É necessário ter Go, Docker e Docker Compose disponíveis. Crie um arquivo `.env` com base no `.env.example` e configure a conexão com PostgreSQL:

```env
POSTGRES_HOST=localhost
POSTGRES_PORT=5432
POSTGRES_DB=batch_upload_db
POSTGRES_USER=postgres
POSTGRES_PASSWORD=postgres
```

Os comandos disponíveis no `Makefile` são:

| Comando | Descrição |
| --- | --- |
| `make` ou `make help` | Mostra os comandos disponíveis. |
| `make test` | Executa todos os testes Go (`go test ./...`). |
| `make start-db` | Inicia o PostgreSQL em segundo plano com Docker Compose. |
| `make start-dev` | Inicia a API na porta `8080`; o banco deve estar em execução. |
| `make stop-db` | Para o banco, preservando os dados. |
| `make remove-db` | Remove o container e os volumes do banco; **apaga os dados**. |
| `make reset-db` | Remove os dados existentes e inicia um banco limpo. |
| `make logs-db` | Exibe os logs do banco e continua acompanhando a saída. |
| `make psql` | Abre o `psql` no container do PostgreSQL em execução. |

Os comandos do Docker Compose usam o arquivo `.env` para configurar o banco. Execute `make start-db` antes de `make start-dev`. Na inicialização, a aplicação conecta ao banco e executa as migrações de usuários e histórico.

## API

Todas as rotas são prefixadas por `/api`.

| Método | Endpoint | Funcionalidade |
| --- | --- | --- |
| `GET` | `/api/ping` | Verifica se a API está respondendo. |
| `GET` | `/api/users` | Lista os usuários cadastrados. |
| `GET` | `/api/users/:id` | Consulta um usuário pelo ID. |
| `POST` | `/api/users` | Cadastra um usuário. |
| `DELETE` | `/api/users/:id` | Exclui fisicamente um usuário pelo ID. |
| `POST` | `/api/users/batch` | Processa um lote de usuários e registra seu histórico. |
| `GET` | `/api/users/batch` | Lista o histórico resumido dos lotes. |
| `GET` | `/api/users/batch/:id` | Consulta o histórico de um lote pelo ID. |

### Formato geral de respostas

As consultas que usam a resposta padrão retornam `message` e `data`. Essa resposta também inclui atualmente um objeto `pagination` com `total`, `page` e `limit` definidos como `0`; esses valores ainda não representam paginação real.

Erros de validação de payload retornam HTTP `400`. A resposta de erro contém `message` e `error`.

### Consultar disponibilidade

```http
GET /api/ping
```

Retorna HTTP `200` com a mensagem `pong`.

### Consultar usuários

```http
GET /api/users
GET /api/users/:id
```

A listagem retorna os usuários cadastrados. A consulta individual recebe o ID no caminho; quando não encontra o usuário, retorna HTTP `404`.

### Cadastrar usuário individualmente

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

Os campos `name` e `email` são obrigatórios, e o e-mail deve ter formato válido. O nome deve ter pelo menos três caracteres e não pode estar vazio. Nome e e-mail já cadastrados são rejeitados com HTTP `409`; o cadastro bem-sucedido retorna HTTP `201`.

### Excluir usuário

```http
DELETE /api/users/:id
```

Remove fisicamente o usuário identificado pelo ID. Retorna HTTP `404` se nenhum registro for removido.

### Cadastrar usuários em lote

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

O array `users` é obrigatório e deve conter de 1 a 100 itens. Cada item exige `name` e um `email` válido. O processamento é parcial: um nome ou e-mail duplicado, ou uma falha ao criar um registro, não impede o processamento dos outros itens. Para esse endpoint, não há a validação de tamanho mínimo do nome usada no cadastro individual.

O campo `status` informa o resultado final do processamento:

| Status | Significado |
| --- | --- |
| `completed` | Todos os usuários do lote foram criados. |
| `partially_completed` | Pelo menos um usuário foi criado e pelo menos um falhou. |
| `failed` | Nenhum usuário do lote foi criado. |

Exemplo de resposta:

```json
{
  "batch_id": "c0a80123-4567-489a-bcde-123456789abc",
  "total": 3,
  "success": 2,
  "failed": 1,
  "status": "partially_completed",
  "errors": [
    {
      "index": 2,
      "reason": "E-mail 'fiona@example.com' já cadastrado"
    }
  ],
  "created": [
    {
      "id": "c0a80123-4567-489a-bcde-123456789abd",
      "name": "Diana",
      "email": "diana@example.com",
      "created_at": "2026-12-19T11:00:00Z",
      "updated_at": "2026-12-19T11:00:00Z"
    }
  ]
}
```

`index` indica a posição do item em `users`, começando em `0`. O endpoint retorna HTTP `200`, inclusive quando há falhas parciais. O histórico é gravado depois do processamento; se a gravação falhar, a API retorna HTTP `500`.

### Consultar histórico de uploads

```http
GET /api/users/batch
GET /api/users/batch/:id
```

Sem ID, retorna os registros de histórico; com ID, consulta um lote específico e retorna HTTP `404` se ele não for encontrado. Cada registro inclui o ID do lote, o total processado, as quantidades de sucessos e falhas, o status final e as datas de criação e atualização. O histórico atual **não** armazena os detalhes de cada item, os motivos de falha nem a lista de usuários criados; esses dados aparecem apenas na resposta do cadastro em lote.

No JSON do histórico, o campo de sucesso é serializado como `success`. A consulta retorna todos os registros, sem paginação.
