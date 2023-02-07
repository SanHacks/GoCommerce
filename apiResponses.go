package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"time"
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

func GeneratorResponse(Prompt string) any {
	var image GenerateImages
	err := json.Unmarshal([]byte(GenerateImage(Prompt)), &image)
	if err != nil {
		//	fmt.Println(err)
	}
	db, err := sql.Open("mysql", "root:root@tcp(127.0.0.1:8889)/goweb")
	if err != nil {
		panic(err.Error())
	}
	defer db.Close()
	//save and account for 1 or more images
	if len(image.Data) == 0 {
		return "No image found"
	} else {
		for i := 0; i < len(image.Data); i++ {
			//fmt.Println(image.Data[i].Url)

			_, err = db.Exec(`INSERT INTO GenerateImages (url) VALUES (?)`, image.Data[i].Url)
			log.Fatalln(err)
			//save image to file
			//var imageFile = image.Data[i].Url
			//var fileName = "image" + string(i) + ".png"
		}
	}
	return image.Data[0].Url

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
	db, connect := sql.Open("mysql", "root:root@tcp(127.0.0.1:8889)/goweb")
	defer func(db *sql.DB) {
		err := db.Close()
		if err != nil {

		}
	}(db)
	if connect != nil {
		panic(err.Error())
	}

	//Insert products into database
	for i := 0; i < len(products.Items); i++ {
		//Check if the product already exists
		//If it does, update the product
		//If it doesn't, insert the product
		Stuff := db.QueryRow(`SELECT sku FROM products WHERE sku = ?`, products.Items[i].Sku)

		var sku string
		// Defining t in UTC for Unix method
		t := time.Now().UTC()

		// Calling Unix method
		currentTime := t.Unix()

		FoundStuff := Stuff.Scan(&sku)

		fmt.Println("FoundStuff", FoundStuff)

		if FoundStuff == nil {
			fmt.Println("Product already exists")

			_, err = db.Exec(`UPDATE products SET name = ?, sku = ?, price = ?, quantity = ?, weight = ?, description = ?, updated_at = ? WHERE sku = ?`,
				products.Items[i].Name, products.Items[i].Sku, products.Items[i].Price, products.Items[i].Enabled, products.Items[i].Weight, products.Items[i].Name, currentTime, products.Items[i].Sku)

		} else {
			channelID := "Ecwid"

			_, err = db.Exec(`INSERT INTO products (name, sku, price, quantity, weight, description,  updated_at,channel) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
				products.Items[i].Name, products.Items[i].Sku, products.Items[i].Price, products.Items[i].Enabled, products.Items[i].Weight, products.Items[i].Name, currentTime, channelID)
			fmt.Println("Product added", products.Items[i].Name, " ", products.Items[i].Sku)
		}

	}

	return products.Count
}

// WixGenerator :Get products from Wix and insert them into the database
// Get the products from the API and unmarshal them into the struct
// check if the product already exists
// if it does, update the product
// if it doesn't, insert the product
func WixGenerator() any {
	var products wixProducts
	err := json.Unmarshal([]byte(getWixInventory()), &products)
	if err != nil {
		fmt.Println(err)
	}
	//Insert products into database
	db, err := sql.Open("mysql", "root:root@tcp(127.0.0.1:8889)/goweb")
	defer func(db *sql.DB) {
		err := db.Close()
		if err != nil {

		}
	}(db)

	for i := 0; i < len(products.Products); i++ {
		//Check if the product already exists
		//If it does, update the product
		//If it doesn't, insert the product
		Stuff := db.QueryRow(`SELECT sku FROM products WHERE sku = ?`, products.Products[i].Sku)

		var sku string
		// Defining t in UTC for Unix method
		t := time.Now().UTC()

		// Calling Unix method
		currentTime := t.Unix()

		FoundStuff := Stuff.Scan(&sku)

		fmt.Println("FoundStuff", FoundStuff)

		if FoundStuff == nil {
			fmt.Println("Product already exists")

			_, err = db.Exec(`UPDATE products SET name = ?, sku = ?, price = ?, quantity = ?, weight = ?, description = ?, updated_at = ?, image = ? WHERE sku = ?`,
				products.Products[i].Name, products.Products[i].Sku, products.Products[i].Price.Price, len(products.Products[i].ProductOptions), products.Products[i].Weight,
				products.Products[i].Description, currentTime, products.Products[i].Media.MainMedia.Image.Url, products.Products[i].Sku)
		} else {
			channelID := "Wix"

			_, err = db.Exec(`INSERT INTO products (name, sku, price, quantity, weight, description,  updated_at,channel, image) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				products.Products[i].Name, products.Products[i].Sku, products.Products[i].Price.Price, len(products.Products[i].ProductOptions), products.Products[i].Weight,
				products.Products[i].Description, currentTime, channelID, products.Products[i].Media.MainMedia.Image.Url)
			fmt.Println("Product added", products.Products[i].Name, " ", products.Products[i].Sku)
		}

	}

	return products.TotalResults
}

// MagentoGenerator create a struct to hold the products,
// Get the products from the API and unmarshal them into the struct,
// check if the product already exists,
// if it does, update the product
// if it doesn't, insert the product
func MagentoGenerator() any {
	var products magentoProducts
	err := json.Unmarshal([]byte(getMagentoProducts()), &products)
	if err != nil {
		fmt.Println(err)
	}

	db, err := sql.Open("mysql", "root:root@tcp(127.0.0.1:8889)/goweb")

	defer func(db *sql.DB) {
		err := db.Close()
		if err != nil {

		}
	}(db)

	for i := 0; i < len(products.Items); i++ {
		fmt.Println(products.Items[i].Name)
		//Check if the product already exists
		//If it does, update the product
		//If it doesn't, insert the product
		Stuff := db.QueryRow(`SELECT sku FROM products WHERE sku = ?`, products.Items[i].Sku)

		var sku string
		// Defining t in UTC for Unix method
		t := time.Now().UTC()

		// Calling Unix method
		currentTime := t.Unix()

		FoundStuff := Stuff.Scan(&sku)

		fmt.Println("FoundStuff", FoundStuff)

		if FoundStuff == nil {
			fmt.Println("Product already exists")

			_, err = db.Exec(`UPDATE products SET name = ?, sku = ?, price = ?, quantity = ?, weight = ?, description = ?, updated_at = ? WHERE sku = ?`,
				products.Items[i].Name, products.Items[i].Sku, products.Items[i].Price, products.Items[i].Status, products.Items[i].Weight, products.Items[i].Name, currentTime, products.Items[i].Sku)

		} else {
			MagentoID := "Magento"
			_, err = db.Exec(`INSERT INTO products (name, sku, price, quantity, weight, description, image,url_key,channel ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				products.Items[i].Name, products.Items[i].Sku, products.Items[i].Price, products.Items[i].Price, products.Items[i].Weight, products.Items[i].Name, products.Items[i].CreatedAt, products.Items[i].Sku, MagentoID)
			fmt.Println("Product added", products.Items[i].Name, " ", products.Items[i].Sku)
		}

	}
	//save and account for 1 or more products
	return products.TotalCount
}

func MagentoOrderGen() any {
	var Order MagentoOrders
	magentoOrders := json.Unmarshal([]byte(getMagentoOrders()), &Order)
	if magentoOrders != nil {
		return nil
	}
	//Loop Through Orders
	for orders := 0; orders < len(Order.Items); orders++ {
		fmt.Printf(Order.Items[orders].CustomerFirstname)
		//Get Shipping Method
		ShippingMethod := Order.Items[orders].ExtensionAttributes.ShippingAssignments
		//Shipping := Order.Items[orders].ExtensionAttributes.ShippingAssignments[orders].Shipping.Method
		//fmt.Println(Order.Items[orders].ExtensionAttributes.ShippingAssignments[orders].Shipping.Method)
		fmt.Printf("\n")
		//fmt.Println(removeBob(Shipping))
		//
		for i := 0; i < len(ShippingMethod); i++ {
			toStrip := removeBob(ShippingMethod[i].Shipping.Method)
			fmt.Println(toStrip)

		}

		//db, DatabaseConn := sql.Open("mysql", "root:root@tcp(127.0.0.1:8889)/goweb")
		//defer db.Close()
		//if DatabaseConn != nil {
		//	fmt.Println(DatabaseConn)
		//	_, _ = db.Exec(`INSERT INTO orders (store_id, customer_id, shipping_methods, status) VALUES (?, ?, ?, ?)`,
		//		Order.Items[orders].EntityId, Order.Items[orders].CustomerId, removeBob(Shipping), Order.Items[orders].Status)
		//}
		//_, OrderExists := db.Exec(`SELECT * FROM orders WHERE store_id = ?`, Order.Items[orders].EntityId)
		//if OrderExists != nil {
		//	return nil
		//}

	}
	return Order.TotalCount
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

// Step 1: Get Access Code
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

// Step 2: Get Access Token from Access Code That Was Just Received and Return It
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
