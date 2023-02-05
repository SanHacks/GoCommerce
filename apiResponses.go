package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
)

func apiResponse() string {
	var joke jokes
	err := json.Unmarshal([]byte(jokesOnYou()), &joke)
	if err != nil {
		fmt.Println(err)
	}
	//Insert joke into database
	// Inserts our data into the users table and returns with the result and a possible error.
	// The result contains information about the last inserted id (which was auto-generated for us) and the count of rows this query affected.
	jokeType := joke.Type
	setup := joke.Setup
	punchline := joke.Punchl
	db, err := sql.Open("mysql", "root:root@tcp(127.0.0.1:8889)/goweb")
	if err != nil {
		panic(err.Error())
	}
	defer db.Close()
	_, err = db.Exec(`INSERT INTO jokes (type, setup, punchline) VALUES (?, ?, ?)`, jokeType, setup, punchline)

	// If there was an error, we return it
	return "Setup: \n" + joke.Setup + " \n \n Punchline: " + joke.Punchl
}

func GeneratorResponse(Prompt string) string {
	var image GenerateImages
	err := json.Unmarshal([]byte(GenerateImage(Prompt)), &image)
	if err != nil {
		fmt.Println(err)
	}

	//save and account for 1 or more images
	if len(image.Data) == 0 {
		return "No image found"
	} else {
		for i := 0; i < len(image.Data); i++ {
			fmt.Println(image.Data[i].Url)

			db, err := sql.Open("mysql", "root:root@tcp(127.0.0.1:8889)/goweb")
			if err != nil {
				panic(err.Error())
			}
			defer db.Close()

			_, err = db.Exec(`INSERT INTO GenerateImages (url) VALUES (?)`, image.Data[i].Url)
			log.Fatalln(err)
			//save image to file
			//var imageFile = image.Data[i].Url
			//var fileName = "image" + string(i) + ".png"
		}
	}

	return "<html><img src=\"" + image.Data[0].Url + "\" alt=\"Image of a random meme\"></html>"
}

// EcwidGenerator GET PRODUCTS FROM ECWID AND MAGENTO
func EcwidGenerator() any {
	//create a struct to hold the products
	var products ecwidProducts
	//Get the products from the API and unmarshal them into the struct
	err := json.Unmarshal([]byte(getEcwidProducts()), &products)
	if err != nil {
		fmt.Println(err)
	}
	db, err := sql.Open("mysql", "root:root@tcp(127.0.0.1:8889)/goweb")
	if err != nil {
		panic(err.Error())
	}
	defer db.Close()
	//Insert products into database
	for i := 0; i < len(products.Items); i++ {
		_, err := db.Exec(`INSERT INTO ecwid_products (id, name, sku, price, quantity, weight, description, image, url) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			products.Items[i].Id, products.Items[i].Name, products.Items[i].Sku, products.Items[i].Price, products.Items[i].Quantity, products.Items[i].Weight, products.Items[i].Description, products.Items[i].ThumbnailUrl, products.Items[i].Url)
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
	for i := 0; i < len(products.Items); i++ {
		fmt.Println(products.Items[i].Name)
		db, err := sql.Open("mysql", "root:root@tcp(127.0.0.1:8889)/goweb")
		//check of the product already exists
		//if it does, update the product
		//if it doesn't, insert the product
		_, err = db.Exec(`SELECT * FROM products WHERE sku = ?`, products.Items[i].Sku)
		if err != nil {
			_, err = db.Exec(`UPDATE products SET name = ?, sku = ?, price = ?, quantity = ?, weight = ?, description = ?, image = ? WHERE sku = ?`,
				products.Items[i].Name, products.Items[i].Sku, products.Items[i].Price, products.Items[i].Status, products.Items[i].Weight, products.Items[i].Name, products.Items[i].CreatedAt, products.Items[i].Sku, products.Items[i].Sku)
		} else {
			_, err = db.Exec(`INSERT INTO products (name, sku, price, quantity, weight, description, image,url_key ) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
				products.Items[i].Name, products.Items[i].Sku, products.Items[i].Price, products.Items[i].Price, products.Items[i].Weight, products.Items[i].Name, products.Items[i].CreatedAt, products.Items[i].Sku)
		}

		defer db.Close()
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
	db, err := sql.Open("mysql", "root:root@tcp(127.0.0.1:8889)/goweb")
	if err != nil {
		panic(err.Error())
	}
	defer db.Close()
	//Insert joke into database
	// Inserts our data into the users table and returns with the result and a possible error.
	_, err = db.Exec(`INSERT INTO jokes (type, setup, punchline) VALUES (?, ?, ?)`, joke.Type, joke.Setup, joke.Punchl)
	// If there was an error, we return it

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

func getAccessedCode() string {
	var code AccessCode
	err := json.Unmarshal([]byte(getEcwidCode()), &code)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(code.AccessCode)
	var hisCode = "Code: " + code.AccessCode
	getAccessTokens(code.AccessCode)
	return hisCode
}

func getAccessTokens(code string) string {
	var token storeAccessToken
	err := json.Unmarshal(getAccessToken(code), &token)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(token.AccessToken)
	var hisToken = "Token: " + token.AccessToken
	return hisToken
}
