package main

import (
	"encoding/json"
	"fmt"
)

func getValues() string {
	var joke jokes
	err := json.Unmarshal([]byte(jokesOnYou()), &joke)
	if err != nil {
		fmt.Println(err)
	}
	return joke.Setup + " Punchline: " + joke.Punchl
}
