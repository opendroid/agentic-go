# agentic-go
This repository explores and implements various agentic design patterns using large language models (LLMs) with Go (Golang). It aims to provide practical examples and reusable components for building intelligent, autonomous agents that can reason, plan, and act based on LLM capabilities. The focus is on demonstrating how to integrate LLMs into Go applications to create robust and scalable agent systems.


Note that create a key in the [Google AI Studio](https://aistudio.google.com/app/api-keys) and set it as an environment variable before running the code.

```sh
# Have this line in your .env file
export GOOGLE_API_KEY=<your-key>
```
## Project Structure

```
agentic-go/
├── gensers/          # Example of a simple agent
├── main.go           # Entry point of the application
├── go.mod            # Go module file
└── README.md         # This file
```

## Frequent go commands

```sh
# Install dependencies
$ go mod tidy

# Run source on .env file, sets ups GOOGLE_API_KEY
$ source .env

# Build the application
$ go build -o $GOPATH/bin/agentic-go
$ go test -cover ./... # See test coverage
$ go test -coverprofile=coverage.out ./... # Generate coverage profile
$ go tool cover -html=coverage.out # Visualize coverage

# go module updates
$ go get -u ./...
$ go mod tidy

# Run the application
$ agentic-go
``` 
