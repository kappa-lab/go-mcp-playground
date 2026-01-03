package main

import (
	"context"
	"log"
	"math/rand"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Input struct {
	Name string `json:"name" jsonschema:"the name of the person to greet"`
}

type Output struct {
	Greeting string `json:"greeting" jsonschema:"the greeting to tell to the user"`
}

func SayHi(ctx context.Context, req *mcp.CallToolRequest, input Input) (
	*mcp.CallToolResult,
	Output,
	error,
) {
	return nil, Output{Greeting: "Hi " + input.Name}, nil
}

func main() {
	// Create a server with a single tool.
	server := mcp.NewServer(&mcp.Implementation{Name: "greet and weather", Version: "v1.0.0"}, nil)
	mcp.AddTool(server, &mcp.Tool{Name: "greet", Description: "say hi"}, SayHi)
	mcp.AddTool(server, &mcp.Tool{Name: "weather", Description: "get weather information"}, Weather)
	// Run the server over stdin/stdout, until the client disconnects.
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}

type InputWeather struct {
	Location string `json:"location" jsonschema:"the location to get the weather for"`
}

type OutputWeather struct {
	Location string `json:"location" jsonschema:"the location to get the weather for"`
	Weather  string `json:"weather" jsonschema:"the weather information for the location"`
}

func Weather(ctx context.Context, req *mcp.CallToolRequest, input InputWeather) (
	*mcp.CallToolResult,
	OutputWeather,
	error,
) {
	w := []string{
		"Sunny",
		"Cloudy",
		"Rainy",
		"Windy",
		"Stormy",
	}
	return nil, OutputWeather{Weather: w[rand.Intn(5)], Location: input.Location}, nil
}
