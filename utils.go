package main

import (
	"fmt"
	"strings"
)

func removeBob(Bob string) string {
	return strings.TrimPrefix(Bob, "Bob_")
}

func testUtils() {
	var removesBob = "Bob_5352_21"
	var stripped = removeBob(removesBob)

	fmt.Println("Str" + stripped)
}
