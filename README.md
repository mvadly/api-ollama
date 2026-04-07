# API-Ollama Documentation

## Table of Contents

1. [Overview](#overview)
2. [Prerequisites](#prerequisites)
3. [Installation & Setup](#installation--setup)
4. [Configuration](#configuration)
5. [API Endpoints](#api-endpoints)
6. [Service Flow](#service-flow)
7. [Prompt Templates](#prompt-templates)
8. [Usage Examples](#usage-examples)
9. [Troubleshooting](#troubleshooting)
10. [Future Improvements](#future-improvements)

---

## Overview

### Apa itu API-Ollama?

API-Ollama adalah REST API yang mengintegrasikan **Ollama (LLM Local)** dengan **MySQL** dan **Elasticsearch** untuk memungkinkan user melakukan query database menggunakan natural language.

### Tujuan

- Memungkinkan query database MySQL tanpa perlu mengetahui SQL
- Mengintegrasikan Elasticsearch search dengan Ollama AI
- Menyediakan API terpusat untuk akses multiple database services
- Easy-to-use untuk data analyst dan developer

### Architecture Diagram

```
┌─────────────┐      ┌─────────────────┐      ┌──────────────┐
│    User     │ ───► │  Go API Server  │ ───► │   MySQL      │
│ (HTTP/JSON) │      │  (Gin Framework)│      │ (localhost:3306)
│             │      └────────┬────────┘      └──────────────┘
│             │               │
│             │      ┌────────▼────────┐      ┌──────────────┐
│             │      │   Ollama       │ ───► │Elasticsearch │
│             │      │ (llama3.2:1b)   │      │ (localhost:9200)
└─────────────┘      └─────────────────┘      └──────────────┘
```

---

## Prerequisites

Berikut adalah软件 dan layanan yang diperlukan:

| Service | Version | Port | Status |
|---------|---------|------|--------|
| Go | 1.26.1 | - | Required |
| Ollama | Latest | 11434 | Required |
| MySQL | Latest | 3306 | Required |
| Elasticsearch | Latest | 9200 | Optional |

### Install Go (jika belum terinstall)

```bash
# Install Go via snap (sudah terinstall di sistem ini)
snap install go

# Verify installation
go version
# Output: go1.26.1 linux/amd64
```

### Install Ollama

```bash
# Pull model llama3.2:1b (ringan dan cepat)
~/bin/ollama pull llama3.2:1b

# Verify model
~/bin/ollama list
```

### Services yang Diperlukan

Pastikan services berikut sudah running:

```bash
# Check MySQL
podman ps | grep mysql

# Check Elasticsearch
curl -s http://localhost:9200

# Check Ollama
curl -s http://localhost:11434/api/tags
```

---

## Installation & Setup

### Step 1: Copy Project

```bash
# Project sudah tersedia di ~/src/api-ollama
ls -la ~/src/api-ollama/
```

### Step 2: Build Binary

```bash
# Navigate ke project directory
cd ~/src/api-ollama

# Install dependencies (jika diperlukan)
go mod tidy

# Build binary
go build -o go-api-ollama ./cmd/server
```

### Step 4: Generate Swagger Documentation

Setiap kali ada perubahan di handler atau endpoint, swagger perlu di-regenerate:

```bash
# Install swag CLI (one time)
curl -L "https://github.com/swaggo/swag/releases/download/v1.16.6/swag_1.16.6_Linux_x86_64.tar.gz" -o swag.tar.gz
tar -xzf swag.tar.gz
chmod +x swag
mv swag ~/bin/

# Generate swagger docs
cd ~/src/api-ollama
swag init -g cmd/server/main.go -o docs

# Rebuild aplikasi dengan swagger
go build -o go-api-ollama ./cmd/server
```

**Catatan:**
- File swagger akan di-generate di folder `docs/` (docs.go, swagger.json, swagger.yaml)
- Swagger UI akan otomatis tersedia di `/swagger/index.html` saat server running
- Jika menambahkan endpoint baru, tambahkan annotations di handler lalu regenerate swagger

**Catatan:**
- File swagger akan di-generate di folder `docs/` (docs.go, swagger.json, swagger.yaml)
- Swagger UI akan otomatis tersedia di `/swagger/index.html` saat server running
- Jika menambahkan endpoint baru, tambahkan annotations di handler lalu regenerate swagger

### Step 3: Run Server

```bash
# Run server di background
cd ~/src/api-ollama
nohup ./go-api-ollama > /tmp/api-ollama.log 2>&1 &

# Check jika server sudah running
curl -s http://localhost:8080/health
```

Output yang diharapkan:
```json
{"elasticsearch":true,"mysql":"connected","ollama":true,"status":"ok"}
```

### Step 4: Access Swagger UI

Setelah server running, akses Swagger UI di browser:

```
http://localhost:8080/swagger/index.html
```

---

## Configuration

Konfigurasi ada di file `config.yaml`:

```yaml
server:
  host: "0.0.0.0"    # Host untuk server
  port: 8080         # Port untuk server

mysql:
  host: "localhost"  # MySQL host
  port: 3306         # MySQL port
  username: "root"  # MySQL username
  password: ""      # MySQL password (empty)
  database: ""      # Default database (kosong)
  max_open_conns: 25  # Maksimum koneksi simultan
  max_idle_conns: 5   # Maksimum koneksi idle

elasticsearch:
  url: "http://localhost:9200"  # Elasticsearch URL

ollama:
  url: "http://localhost:11434"  # Ollama API URL
  model: "llama3.2:1b"          # Model yang digunakan
  timeout: 120                  # Timeout dalam detik
```

### Penjelasan Konfigurasi

| Section | Field | Description |
|---------|-------|-------------|
| server | host | IP address yang digunakan server (0.0.0.0 = semua interface) |
| server | port | Port HTTP server |
| mysql | host | Hostname MySQL server |
| mysql | port | Port MySQL server |
| mysql | username | Username untuk koneksi MySQL |
| mysql | password | Password untuk koneksi MySQL (kosong = no password) |
| mysql | max_open_conns | Maksimum jumlah koneksi yang terbuka |
| mysql | max_idle_conns | Maksimum jumlah koneksi idle |
| elasticsearch | url | URL lengkap Elasticsearch |
| ollama | url | URL Ollama API server |
| ollama | model | Nama model yang digunakan untuk generate SQL |
| ollama | timeout | Timeout untuk request ke Ollama dalam detik |

---

## API Endpoints

### 1. Health Check

**Endpoint:** `GET /health`

Memeriksa status koneksi ke semua services.

**Response:**
```json
{
  "elasticsearch": true,
  "mysql": "connected",
  "ollama": true,
  "status": "ok"
}
```

### 2. List Databases

**Endpoint:** `GET /api/v1/databases`

Mendapatkan list semua database yang tersedia di MySQL.

**Response:**
```json
{
  "success": true,
  "data": [
    {"name": "infolelang"},
    {"name": "another_db"}
  ]
}
```

### 3. List Tables

**Endpoint:** `GET /api/v1/databases/:name/tables`

Mendapatkan list semua tabel dalam database tertentu.

**Parameters:**
- `name` (path): Nama database

**Response:**
```json
{
  "success": true,
  "data": [
    {"Name": "users", "Type": "BASE TABLE"},
    {"Name": "orders", "Type": "BASE TABLE"}
  ]
}
```

### 4. Execute MySQL Query

**Endpoint:** `POST /api/v1/mysql/query`

Menjalankan query SQL secara langsung.

**Request Body:**
```json
{
  "database": "infolelang",
  "query": "SELECT * FROM users LIMIT 5"
}
```

**Response:**
```json
{
  "success": true,
  "data": {
    "columns": ["id", "pernr", "name", "status"],
    "rows": [
      [1, "001", "John Doe", "active"],
      [2, "002", "Jane Smith", "active"]
    ],
    "rows_affected": 2
  }
}
```

### 5. Elasticsearch Search

**Endpoint:** `POST /api/v1/es/search`

Melakukan search di Elasticsearch.

**Request Body:**
```json
{
  "index": "logs",
  "query": "error",
  "from": 0,
  "size": 10
}
```

**Response:**
```json
{
  "success": true,
  "data": {
    "hits": {
      "total": {"value": 100, "relation": "eq"},
      "hits": [
        {
          "_id": "1",
          "_index": "logs",
          "_score": 1.0,
          "_source": {"message": "error occurred", "level": "error"}
        }
      ]
    },
    "total": 100
  }
}
```

### 6. Analyze (Natural Language to SQL)

**Endpoint:** `POST /api/v1/analyze`

Mengubah natural language menjadi SQL, execute, dan analyze hasilnya menggunakan Ollama.

**Request Body:**
```json
{
  "database": "infolelang",
  "prompt": "show me 3 users"
}
```

**Response:**
```json
{
  "success": true,
  "data": {
    "sql_generated": "SELECT * FROM users LIMIT 3",
    "result": {
      "columns": ["id", "pernr", "name"],
      "rows": [[1, "001", "John"], [2, "002", "Jane"], [3, "003", "Bob"]],
      "rows_affected": 3
    },
    "analysis": "There are 3 users in the database. The users are John, Jane, and Bob."
  }
}
```

---

## Service Flow

### Alur Kerja Lengkap (Endpoint /analyze)

```
┌─────────────────────────────────────────────────────────────┐
│                      USER REQUEST                           │
│  POST /api/v1/analyze                                      │
│  {database: "infolelang", prompt: "show me 3 users"}       │
└─────────────────────────┬───────────────────────────────────┘
                          │
                          ▼
┌─────────────────────────────────────────────────────────────┐
│                   HANDLER LAYER                             │
│  AnalyzeHandler.Analyze(c *gin.Context)                    │
│  - Parse request JSON                                       │
│  - Validate input                                           │
└─────────────────────────┬───────────────────────────────────┘
                          │
                          ▼
┌─────────────────────────────────────────────────────────────┐
│                   USECASE LAYER                             │
│  AnalyzeUsecase.Analyze(req)                               │
└─────────────────────────┬───────────────────────────────────┘
                          │
          ┌───────────────┴───────────────┐
          │                               │
          ▼                               ▼
┌─────────────────────┐     ┌─────────────────────┐
│  Step 1: Get Schema  │     │  Step 2: Generate SQL│
│  - ListTables()     │     │  - Ollama Generate()│
│  - Get table names  │     │  - Prompt: "You are │
│                     │     │    a SQL expert..." │
└─────────────────────┘     └─────────────────────┘
          │                               │
          │                               ▼
          │                 ┌─────────────────────┐
          │                 │  Step 3: Execute SQL │
          │                 │  - ExecuteQuery()   │
          │                 │  - Return rows       │
          │                 └─────────────────────┘
          │                               │
          ▼                               ▼
┌─────────────────────────────────────────────────────────────┐
│  Step 4: Analyze Result                                    │
│  - Ollama Generate()                                       │
│  - Prompt: "You are a data analyst..."                     │
└─────────────────────────┬───────────────────────────────────┘
                          │
                          ▼
┌─────────────────────────────────────────────────────────────┐
│                   RESPONSE                                  │
│  {sql_generated, result, analysis}                          │
└─────────────────────────────────────────────────────────────┘
```

### Penjelasan Setiap Layer (Clean Architecture)

#### 1. Domain Layer (internal/domain/)
- **Entity**: Struct data seperti `QueryRequest`, `QueryResult`, `ESSearchRequest`
- **Repository Interface**: Kontrak untuk MySQL, ES, Ollama

#### 2. Infrastructure Layer (internal/infrastructure/)
- **MySQL Client**: Koneksi dan eksekusi query ke MySQL
- **ES Client**: Koneksi dan search ke Elasticsearch
- **Ollama Client**: HTTP client untuk komunikasi dengan Ollama API

#### 3. Usecase Layer (internal/usecase/)
- **Business Logic**: Transformasi data dan validasi
- **Orchestration**: Mengatur flow antara repository

#### 4. Handler Layer (internal/handler/)
- **HTTP Handlers**: Menerima request, memanggil usecase, mengembalikan response
- **Response Helper**: Format JSON response yang konsisten

---

## Prompt Templates

### 1. SQL Generation Prompt

Prompt ini digunakan untuk mengkonversi natural language ke SQL query.

```prompt
You are a SQL expert. Given a database schema, generate a SQL query.

Database Schema:
{schema_context}

User Request: {user_prompt}

Respond ONLY with the SQL query, no explanation. If the request cannot be answered with SQL, respond with "CANNOT_SQL"
```

**Contoh lengkap:**
```
You are a SQL expert. Given a database schema, generate a SQL query.

Database Schema:
Database: infolelang
Tables: users, orders, products, categories

User Request: show me 3 users

Respond ONLY with the SQL query, no explanation. If the request cannot be answered with SQL, respond with "CANNOT_SQL"
```

**Response yang diharapkan:**
```sql
SELECT * FROM users LIMIT 3
```

### 2. Analysis Prompt

Prompt ini digunakan untuk menganalisa hasil query dan memberikan insight dalam natural language.

```prompt
You are a data analyst. Based on this SQL query and its result:

Query: {generated_sql}
Result: {query_result}

Provide a brief analysis of the data in natural language.
```

**Contoh lengkap:**
```
You are a data analyst. Based on this SQL query and its result:

Query: SELECT * FROM users LIMIT 3
Result: [[1, "001", "John"], [2, "002", "Jane"], [3, "003", "Bob"]]

Provide a brief analysis of the data in natural language.
```

**Response yang diharapkan:**
```
There are 3 users in the database. The users are John, Jane, and Bob. All users have IDs 1, 2, and 3 respectively.
```

### Catatan Penting

- **Model Constraints**: Model `llama3.2:1b` adalah model ringan. Kadang bisa menghasilkan SQL yang tidak valid atau tidak tepat.
- **Improvement**: Untuk hasil yang lebih akurat, gunakan model lebih besar seperti `llama3.2:3b` atau `codellama`.
- **Error Handling**: Jika Ollama mengembalikan "CANNOT_SQL", API akan mengembalikan pesan yang sesuai.

---

## Usage Examples

### Contoh 1: Health Check

```bash
curl -X GET http://localhost:8080/health
```

Response:
```json
{"elasticsearch":true,"mysql":"connected","ollama":true,"status":"ok"}
```

### Contoh 2: List Databases

```bash
curl -X GET http://localhost:8080/api/v1/databases
```

Response:
```json
{"success":true,"data":[{"name":"infolelang"}]}
```

### Contoh 3: List Tables

```bash
curl -X GET http://localhost:8080/api/v1/databases/infolelang/tables
```

Response:
```json
{
  "success": true,
  "data": [
    {"Name": "users", "Type": "BASE TABLE"},
    {"Name": "orders", "Type": "BASE TABLE"}
  ]
}
```

### Contoh 4: Execute SQL Query

```bash
curl -X POST http://localhost:8080/api/v1/mysql/query \
  -H "Content-Type: application/json" \
  -d '{
    "database": "infolelang",
    "query": "SELECT * FROM users LIMIT 2"
  }'
```

Response:
```json
{
  "success": true,
  "data": {
    "columns": ["id", "pernr", "name", "status"],
    "rows": [
      [1, "001", "John Doe", null],
      [2, "002", "Jane Smith", null]
    ],
    "rows_affected": 2
  }
}
```

### Contoh 5: Elasticsearch Search

```bash
curl -X POST http://localhost:8080/api/v1/es/search \
  -H "Content-Type: application/json" \
  -d '{
    "index": "logs",
    "query": "error",
    "size": 5
  }'
```

### Contoh 6: Analyze (Natural Language)

```bash
curl -X POST http://localhost:8080/api/v1/analyze \
  -H "Content-Type: application/json" \
  -d '{
    "database": "infolelang",
    "prompt": "how many users are there?"
  }'
```

Response:
```json
{
  "success": true,
  "data": {
    "sql_generated": "SELECT COUNT(*) FROM users",
    "result": {
      "columns": ["COUNT(*)"],
      "rows": [[100]],
      "rows_affected": 1
    },
    "analysis": "There are 100 users in the database."
  }
}
```

---

## Cara Akses Swagger UI

Setelah server running, Swagger UI dapat diakses melalui browser:

```
http://localhost:8080/swagger/index.html
```

### Generate Ulang Swagger

Jika ada perubahan di endpoint atau handler, perlu regenerate swagger:

```bash
# Install swag (one time)
curl -L "https://github.com/swaggo/swag/releases/download/v1.16.6/swag_1.16.6_Linux_x86_64.tar.gz" -o /tmp/swag.tar.gz
tar -xzf /tmp/swag.tar.gz -C /tmp/
chmod +x /tmp/swag && mv /tmp/swag ~/bin/

# Generate swagger docs
cd ~/src/api-ollama
~/bin/swag init -g cmd/server/main.go -o docs

# Rebuild aplikasi
go build -o go-api-ollama ./cmd/server

# Restart server
pkill -f go-api-ollama
./go-api-ollama &
```

### Menambahkan Endpoint Baru dengan Swagger

1. Tambah annotations di handler:
```go
// @Summary Nama endpoint
// @Description Deskripsi endpoint
// @Tags Namatag
// @Accept json
// @Produce json
// @Param request body entity.RequestStruct true "Request"
// @Success 200 {object} response.Response
// @Router /path [post]
func (h *Handler) Endpoint(c *gin.Context) { ... }
```

2. Regenerate swagger: `swag init -g cmd/server/main.go -o docs`

3. Rebuild dan restart server

---

## Troubleshooting

### Issue 1: Server Tidak Bisa Start

**Symptoms:**
```
Failed to start server: address already in use
```

**Solution:**
```bash
# Check port 8080 usage
lsof -i :8080

# Kill existing process
pkill -f go-api-ollama

# Start again
cd ~/src/api-ollama
./go-api-ollama
```

### Issue 2: MySQL Connection Failed

**Symptoms:**
```
Failed to initialize MySQL: dial tcp 127.0.0.1:3306: connection refused
```

**Solution:**
```bash
# Check MySQL container
podman ps | grep mysql

# Start MySQL if not running
podman start mysql

# Verify connection
podman exec -it mysql mysql -u root -e "SELECT 1;"
```

### Issue 3: Ollama Tidak Merespons

**Symptoms:**
```
failed to generate SQL: context deadline exceeded
```

**Solution:**
```bash
# Check Ollama status
curl -s http://localhost:11434/api/tags

# Restart Ollama
pkill -f ollama
~/bin/ollama serve

# Check model
~/bin/ollama list
```

### Issue 4: Elasticsearch Tidak Ter konek

**Symptoms:**
```
Warning: Failed to initialize Elasticsearch
```

**Solution:**
```bash
# Check ES container
podman ps | grep elastic

# Start ES if not running
podman start elasticsearch

# Verify
curl -s http://localhost:9200
```

### Issue 5: SQL Generation Error

**Symptoms:**
```
SQL generated but failed to execute: Error 1064 (42000)
```

**Cause:** Model Ollama menghasilkan SQL dengan syntax error.

**Solution:**
- Gunakan model lebih besar (llama3.2:3b)
- Atau execute query langsung menggunakan `/api/v1/mysql/query`
- Update prompt di `internal/usecase/analyze_usecase.go`

---

## Future Improvements

### 1. Upgrade Model Ollama

Saat ini menggunakan `llama3.2:1b` (1.3GB) yang ringan tapi kurang akurat. Upgrade ke:

```bash
# Install model lebih besar
~/bin/ollama pull llama3.2:3b
~/bin/ollama pull codellama:7b
```

Update `config.yaml`:
```yaml
ollama:
  model: "llama3.2:3b"  # Lebih akurat untuk SQL generation
```

### 2. Tambah Support Database Lain

- **PostgreSQL**: Tambah repository untuk PostgreSQL
- **MongoDB**: Tambah repository untuk MongoDB
- **SQLite**: Untuk development local

### 3. Authentication & Authorization

- Tambah JWT authentication
- API key untuk akses
- Rate limiting

### 4. Improve SQL Generation

- Custom prompt yang lebih robust
- Use different model (codellama lebih bagus untuk coding)
- Error handling yang lebih baik

### 5. Monitoring & Logging

- Add structured logging
- Add metrics (Prometheus/Grafana)
- Add tracing (Jaeger)

### 6. Docker Compose

Buat docker-compose.yml untuk mudah deployment:

```yaml
version: '3.8'
services:
  api-ollama:
    build: .
    ports:
      - "8080:8080"
  ollama:
    image: ollama/ollama
    ports:
      - "11434:11434"
```

---

## Credits

- **Developer**: [Your Name]
- **Framework**: Go + Gin
- **LLM**: Ollama (llama3.2:1b)
- **Documentation**: Generated with opencode

---

## License

MIT License - Feel free to use and modify.