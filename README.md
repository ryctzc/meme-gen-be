# meme-gen-be
Meme Generation Backend API

## Setup

1. Install dependencies:
```bash
go mod download
```

2. Install Swagger CLI (if not already installed):
```bash
go install github.com/swaggo/swag/cmd/swag@latest
```

3. Generate Swagger documentation:
```bash
make swagger
# or
./generate-swagger.sh
# or (if swag is in your PATH)
swag init
```

**Note:** If `swag` command is not found, use `make swagger` or `./generate-swagger.sh` which will automatically install swag if needed.

## Running the Server

```bash
go run main.go
# or
make run
```

The server will start on port 9000 (or the port specified in the PORT environment variable).

## API Endpoints

- `GET /api/hello` - Hello world endpoint
- `GET /api/memes/templates` - Get meme templates
- `POST /api/memes` - Create a meme
- `GET /health` - Health check
- `GET /swagger/*` - Swagger UI documentation

## Swagger Documentation

After generating the Swagger docs with `swag init`, you can access the Swagger UI at:
- http://localhost:9000/swagger/index.html

The Swagger documentation is automatically generated from code annotations in the handlers.
