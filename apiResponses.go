package main

import (
	"encoding/json"
	"fmt"
)

func apiResponse() string {
	var joke jokes
	err := json.Unmarshal([]byte(jokesOnYou()), &joke)
	if err != nil {
		fmt.Println(err)
	}
	return "Setup: \n" + joke.Setup + " \n \n Punchline: " + joke.Punchl
}

func GeneratorResponse() string {
	var image GenerateImages
	err := json.Unmarshal([]byte(GenerateImage()), &image)
	if err != nil {
		fmt.Println(err)
	}

	//save and account for 1 or more images
	if len(image.Data) == 0 {
		return "No image found"
	} else {
		for i := 0; i < len(image.Data); i++ {
			fmt.Println(image.Data[i].Url)
			//save image to file
			//var imageFile = image.Data[i].Url
			//var fileName = "image" + string(i) + ".png"
		}
	}
	//return html code
	return "<img src=\"" + image.Data[0].Url + "\" alt=\"Image of a random meme\">"
}

// GET PRODUCTS FROM ECWID AND MAGENTO
func EcwidGenerator() any {
	//create a struct to hold the products
	var products ecwidProducts
	//Get the products from the API and unmarshal them into the struct
	err := json.Unmarshal([]byte(getEcwidProducts()), &products)
	if err != nil {
		fmt.Println(err)
	}
	//save and account for 1 or more products
	return products.Count
}

func MagentoGenerator() any {
	//create a struct to hold the products
	var products magentoProducts
	//Get the products from the API and unmarshal them into the struct
	err := json.Unmarshal([]byte(getMagentoProducts()), &products)
	if err != nil {
		fmt.Println(err)
	}
	//save and account for 1 or more products
	return products.TotalCount
}

func getValues() string {
	var joke jokes
	err := json.Unmarshal([]byte(jokesOnYou()), &joke)
	if err != nil {
		fmt.Println(err)
	}
	return "Setup: \n" + joke.Setup + " \n \n Punchline: " + joke.Punchl
}

func displayRonSwanson() string {
	var ron RonSwan
	err := json.Unmarshal([]byte(ronSwanson()), &ron)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(ron.Quote)
	var hisQuote = "Ron Swanson: " + ron.Quote

	return hisQuote
}
