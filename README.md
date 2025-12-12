# Simple Persistent Key-Value Store

A simple HTTP-based persistent key-value store implemented in Go, as specified in the Distributed Systems course project (Phase 1).

## Features

- **PUT /objects** - Store arbitrary JSON values with a key
- **GET /objects/{key}** - Retrieve stored values by key
- **Persistent storage** - Data survives program restarts using a JSON file
- **Thread-safe** - Concurrent read/write operations are handled safely
- **Dockerized** - Optimized Docker image for easy deployment

## Requirements

- Go 1.21 or higher
- Docker (optional, for containerized deployment)

## Running Locally

### 1. Install Dependencies

```bash
go mod download
```

### 2. Run the Server

```bash
go run main.go
```

The server will start on `http://localhost:8080` and display:
```
Server starting on 0.0.0.0:8080
```

## API Usage

### Store a Value (PUT)

Store a JSON object with a key:

```bash
curl -X PUT http://localhost:8080/objects \
  -H "Content-Type: application/json" \
  -d '{
    "key": "user:1234",
    "value": {
      "name": "Amin Alavi",
      "age": 23,
      "email": "a.alavi@fum.ir"
    }
  }'
```

**Response:**
```
HTTP/1.1 200 OK
```

### Retrieve a Value (GET)

Retrieve a stored value by its key:

```bash
curl http://localhost:8080/objects/user:1234
```

**Response (if key exists):**
```
HTTP/1.1 200 OK
Content-Type: application/json

{"name":"Amin Alavi","age":23,"email":"a.alavi@fum.ir"}
```

**Response (if key does not exist):**
```
HTTP/1.1 404 Not Found
```

## Additional Examples

### Store a simple string value

```bash
curl -X PUT http://localhost:8080/objects \
  -H "Content-Type: application/json" \
  -d '{
    "key": "greeting",
    "value": "Hello, World!"
  }'
```

### Store an array

```bash
curl -X PUT http://localhost:8080/objects \
  -H "Content-Type: application/json" \
  -d '{
    "key": "numbers",
    "value": [1, 2, 3, 4, 5]
  }'
```

### Retrieve stored values

```bash
curl http://localhost:8080/objects/greeting
curl http://localhost:8080/objects/numbers
```

## Persistence

All data is automatically saved to `store.json` in the current directory. The file is created automatically on first use and updated with each PUT operation. When the server restarts, it loads all existing data from this file.

## Docker Deployment

### Build the Docker Image

```bash
docker build -t kvstore:latest .
```

### Run the Container

```bash
docker run -d -p 8080:8080 --name kvstore kvstore:latest
```

### With Persistent Storage (Volume Mount)

To preserve data across container restarts, mount a volume:

```bash
docker run -d -p 8080:8080 -v $(pwd)/data:/app --name kvstore kvstore:latest
```

This mounts the local `data` directory to `/app` in the container, where `store.json` is stored.

### Stop the Container

```bash
docker stop kvstore
```

### Remove the Container

```bash
docker rm kvstore
```

## Docker Image Size

The Docker image uses a multi-stage build with Alpine Linux to minimize size:
- Build stage: Uses `golang:1.21-alpine` for compilation
- Runtime stage: Uses `alpine:latest` (minimal base image)
- Final image size: ~15-20 MB

## Implementation Details

- **Language**: Go 1.21
- **HTTP Router**: Gorilla Mux
- **Storage**: JSON file (`store.json`)
- **Concurrency**: Thread-safe with `sync.RWMutex`
- **Server**: Binds to `0.0.0.0:8080` for Docker compatibility

## Error Handling

- Returns `415 Unsupported Media Type` if Content-Type is not `application/json`
- Returns `400 Bad Request` for invalid JSON or missing key
- Returns `404 Not Found` when requested key doesn't exist
- Returns `500 Internal Server Error` for storage failures

## Project Structure

```
.
├── main.go          # Main application code
├── go.mod           # Go module dependencies
├── go.sum           # Dependency checksums
├── store.json       # Persistent data storage (auto-generated)
├── Dockerfile       # Docker build configuration
└── README.md        # This file
```

## License

Educational project for the Distributed Systems course – Phase 1.
