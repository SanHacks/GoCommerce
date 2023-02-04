package main

import "strings"

func removeBob(Bob string) string {
	return strings.TrimPrefix(Bob, "Bob_")
}
