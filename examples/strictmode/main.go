package main

import (
	"fmt"

	"github.com/bpradana/gotoon"
)

func main() {
	doc := "items[2]: 1,2,3"

	_, err := gotoon.DecodeString(doc)
	fmt.Printf("strict decode error: %v\n", err)

	value, err := gotoon.DecodeString(doc, gotoon.WithStrictMode(false))
	if err != nil {
		panic(err)
	}
	root := value.(map[string]any)
	items := root["items"].([]any)
	fmt.Printf("permissive decode length=%d\n", len(items))
}
