package main

import (
	"fmt"
	"strings"
	"time"
)

func removeStrip(Bob string) string {
	return strings.TrimPrefix(Bob, "Bob_")
}

func testUtils() {
	var removesBob = "Bob_5352_21"
	var stripped = removeStrip(removesBob)

	fmt.Println("Str" + stripped)
}

func currentTime() int64 {
	t := time.Now().UTC()

	// Calling Unix method
	currentTime := t.Unix()

	return currentTime
}

func shopifySanitizer(details Products) any {
	//Get the shop name from the user
	//if shop is not empty then redirect to /integration
	//get name from input field strip the .myshopify.com and anything that is not wanted
	shop := strings.SplitAfterN(details.shopName, ".", 2)[0]
	//redirect to the shopify url, remove https:// or http:// from the shop name
	shop = strings.Replace(shop, "https://", "", -1)
	shop = strings.Replace(shop, "http://", "", -1)
	shop = strings.Replace(shop, "www.", "", -1)
	return shop
}
