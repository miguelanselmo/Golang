# Golang

A collection of small Go projects demonstrating core language features.

## Projects

### [hello-world](./hello-world)
A minimal "Hello, World!" program — the classic starting point for any new language.

```
cd hello-world
go run main.go
# Hello, World!
```

### [calculator](./calculator)
A command-line calculator that supports addition, subtraction, multiplication and division.

```
cd calculator
go run main.go 10 + 5   # 10 + 5 = 15
go run main.go 8 / 2    # 8 / 2 = 4
go test ./...           # run unit tests
```

### [http-server](./http-server)
A simple HTTP web server with two endpoints:

| Endpoint  | Description                        |
|-----------|------------------------------------|
| `/`       | Displays request info and the time |
| `/health` | Returns `200 OK` for health checks |

```
cd http-server
go run main.go          # listens on :8080
```

## Requirements

- Go 1.21+
