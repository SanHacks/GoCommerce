package main

import (
	"fmt"
	"strings"
	"time"
)

func removeBob(Bob string) string {
	return strings.TrimPrefix(Bob, "Bob_")
}

func testUtils() {
	var removesBob = "Bob_5352_21"
	var stripped = removeBob(removesBob)

	fmt.Println("Str" + stripped)
}

func currentTime() int64 {
	t := time.Now().UTC()

	// Calling Unix method
	currentTime := t.Unix()

	return currentTime
}
