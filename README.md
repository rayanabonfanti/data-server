# 📅 Data Server - Events API

Uma API RESTful para gerenciamento de eventos construída em Go, seguindo os princípios de **Clean Architecture** com autenticação JWT.

## 🏗️ Arquitetura

O projeto segue a Clean Architecture, organizando o código em camadas bem definidas:

```
data-server/
├── cmd/
│   └── api/
│       └── main.go              # Ponto de entrada da aplicação
├── internal/
│   ├── delivery/
│   │   └── http/
│   │       ├── dto/             # Data Transfer Objects
│   │       ├── handler/         # HTTP Handlers
│   │       └── router/          # Configuração de rotas
│   ├── domain/
│   │   ├── entity/              # Entidades de domínio
│   │   └── repository/          # Interfaces de repositório
│   ├── infrastructure/
│   │   └── database/            # Configuração do banco de dados
│   ├── middlewares/             # Middlewares de autenticação
│   ├── repository/
│   │   └── sqlite/              # Implementação SQLite dos repositórios
│   ├── security/                # JWT e hash de senhas
│   └── usecase/                 # Casos de uso (regras de negócio)
└── api-rest/                    # Exemplos de requisições HTTP
```

## 🚀 Tecnologias

| Tecnologia | Descrição |
|------------|-----------|
| **Go 1.23** | Linguagem de programação |
| **Gin** | Framework web HTTP |
| **SQLite** | Banco de dados |
| **JWT** | Autenticação via tokens |
| **bcrypt** | Hash seguro de senhas |

## 📋 Pré-requisitos

- Go 1.23 ou superior
- GCC (para compilação do SQLite)

## ⚙️ Instalação

1. Clone o repositório:
```bash
git clone <repository-url>
cd data-server
```

2. Instale as dependências:
```bash
go mod download
```

3. Execute a aplicação:
```bash
go run cmd/api/main.go
```

O servidor iniciará em `http://localhost:8080`

## 🔐 Autenticação

A API utiliza autenticação JWT (JSON Web Token). Os tokens têm validade de **2 horas**.

### Fluxo de Autenticação

1. **Cadastro** (`POST /api/v1/signup`) - Crie uma conta com email e senha
2. **Login** (`POST /api/v1/login`) - Receba um token JWT
3. **Requisições autenticadas** - Inclua o token no header `Authorization`

## 📚 Endpoints

### Autenticação

#### Cadastro de Usuário
```http
POST /api/v1/signup
Content-Type: application/json

{
  "email": "usuario@exemplo.com",
  "password": "senha123"
}
```

**Resposta (201 Created):**
```json
{
  "message": "User created successfully",
  "user": {
    "id": 1,
    "email": "usuario@exemplo.com"
  }
}
```

#### Login
```http
POST /api/v1/login
Content-Type: application/json

{
  "email": "usuario@exemplo.com",
  "password": "senha123"
}
```

**Resposta (200 OK):**
```json
{
  "message": "Login successful",
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

---

### Eventos (Rotas Protegidas 🔒)

> ⚠️ Todas as rotas de eventos requerem o header `Authorization` com o token JWT.

#### Listar Todos os Eventos
```http
GET /api/v1/events
Authorization: <seu-token-jwt>
```

#### Buscar Evento por ID
```http
GET /api/v1/events/:id
Authorization: <seu-token-jwt>
```

#### Criar Evento
```http
POST /api/v1/events
Authorization: <seu-token-jwt>
Content-Type: application/json

{
  "name": "Conferência Go",
  "description": "Evento sobre Golang",
  "location": "São Paulo, SP",
  "dateTime": "2026-06-15T14:00:00.000Z"
}
```

**Resposta (201 Created):**
```json
{
  "message": "Event created successfully",
  "event": {
    "id": 1,
    "name": "Conferência Go",
    "description": "Evento sobre Golang",
    "location": "São Paulo, SP",
    "dateTime": "2026-06-15T14:00:00.000Z",
    "userId": 1
  }
}
```

#### Atualizar Evento
```http
PUT /api/v1/events/:id
Authorization: <seu-token-jwt>
Content-Type: application/json

{
  "name": "Conferência Go 2026",
  "description": "Evento atualizado sobre Golang",
  "location": "Rio de Janeiro, RJ",
  "dateTime": "2026-07-20T10:00:00.000Z"
}
```

> 🔐 Apenas o **dono do evento** pode atualizá-lo.

#### Deletar Evento
```http
DELETE /api/v1/events/:id
Authorization: <seu-token-jwt>
```

> 🔐 Apenas o **dono do evento** pode deletá-lo.

---

## 🗃️ Modelos de Dados

### User (Usuário)
| Campo | Tipo | Descrição |
|-------|------|-----------|
| `id` | int64 | Identificador único |
| `email` | string | Email do usuário (único) |
| `password` | string | Senha (armazenada com hash bcrypt) |

### Event (Evento)
| Campo | Tipo | Descrição |
|-------|------|-----------|
| `id` | int64 | Identificador único |
| `name` | string | Nome do evento |
| `description` | string | Descrição do evento |
| `location` | string | Local do evento |
| `dateTime` | time.Time | Data e hora do evento |
| `userId` | int64 | ID do usuário que criou o evento |

## 🛡️ Middlewares

### AuthMiddleware
Verifica se a requisição possui um token JWT válido no header `Authorization`.

### EventOwnerMiddleware
Garante que apenas o criador do evento possa modificá-lo ou deletá-lo.

## 📁 Exemplos de Requisições

A pasta `api-rest/` contém arquivos `.http` com exemplos de todas as requisições:

- `signup.http` - Cadastro de usuário
- `login.http` - Login
- `create-event.http` - Criar evento
- `get-event.http` - Listar eventos
- `get-event-by-id.http` - Buscar evento por ID
- `update-event.http` - Atualizar evento
- `delete-event.http` - Deletar evento

> 💡 Estes arquivos podem ser executados diretamente em IDEs como VS Code (com extensão REST Client) ou IntelliJ/GoLand.

## 🔧 Desenvolvimento

### Estrutura de Camadas

1. **Entity (Domínio)**: Modelos de negócio puros
2. **Repository (Interface)**: Contratos para acesso a dados
3. **Use Case**: Regras de negócio da aplicação
4. **Handler (Delivery)**: Adapters HTTP
5. **Infrastructure**: Implementações concretas (BD, cache, etc.)

### Comandos Úteis

```bash
# Executar a aplicação
go run cmd/api/main.go

# Build do projeto
go build -o data-server cmd/api/main.go

# Executar testes
go test ./...

# Formatar código
go fmt ./...

# Verificar problemas
go vet ./...
```

## 📝 Códigos de Status HTTP

| Código | Descrição |
|--------|-----------|
| `200` | Sucesso |
| `201` | Recurso criado |
| `400` | Requisição inválida |
| `401` | Não autorizado |
| `403` | Acesso proibido |
| `404` | Recurso não encontrado |
| `409` | Conflito (ex: email duplicado) |
| `500` | Erro interno do servidor |
