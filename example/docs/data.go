package main

import (
	_ "embed"
	"encoding/json"
)

//go:embed components.json
var componentJSON []byte

type docComponent struct {
	Category    string `json:"category"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Code        string `json:"code"`
}

var docComponents []docComponent

func init() {
	if err := json.Unmarshal(componentJSON, &docComponents); err != nil {
		panic(err)
	}
}
