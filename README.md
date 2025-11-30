# SDCS — Simple Distributed Cache System

This project is a distributed cache system implemented as the final assignment for the Distributed Systems course at UESTC.

The system provides a lightweight distributed key–value cache with the following features:

## Features
- **HTTP REST API** for external clients (GET / POST / DELETE)
- **gRPC communication between cache nodes**
- **Consistent hashing** for key distribution across nodes
- **Local LRU in-memory cache** to speed up 

## How to Build
```bash
cd src
go mod tidy
go build -o sdcs main.go
```

## How to Run (Docker Compose)
```bash
docker compose up -d
```

This will automatically start multiple nodes and form a distributed cache cluster.

## Example Usage
Server Start:
```bash
./main --config ../config/nodes.json --port=9527
```