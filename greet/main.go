package main

import (
	"context"
	"strings"

	"github.com/lunaya-dubai/genius-ai-action-sdk/action"
)

type Input struct {
	Name  string `json:"name" jsonschema:"Who to greet"`
	Mode  string `json:"mode" jsonschema:"Greeting style" enum:"friendly,formal"`
	Shout bool   `json:"shout,omitempty" jsonschema:"Uppercase the result" when:"mode=friendly"`
}

type Output struct {
	Greeting string `json:"greeting"`
}

func main() {
	action.Main(action.Meta{
		Name:        "TestGreet",
		Version:     "1",
		Description: "Greets a person (test action)",
		Categories:  []string{"Utility"},
	}, func(ctx context.Context, in Input) (Output, error) {
		g := "Hello, " + in.Name
		if in.Mode == "formal" {
			g = "Good day, " + in.Name
		}
		if in.Shout {
			g = strings.ToUpper(g)
		}
		return Output{Greeting: g}, nil
	})
}
