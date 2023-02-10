package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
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

			_, err = db.Exec(`UPDATE products SET name = ?, sku = ?, price = ?, quantity = ?, weight = ?, description = ?, updated_at = ?, image = ? WHERE sku = ?`,
				products.Items[i].Name, products.Items[i].Sku, products.Items[i].Price, products.Items[i].Enabled, products.Items[i].Weight, products.Items[i].Name, currentTime, products.Items[i].Sku, products.Items[i].ImageUrl)

		} else {
			channelID := "Ecwid"

			_, err = db.Exec(`INSERT INTO products (name, sku, price, quantity, weight, description,  updated_at,	channel, image) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				products.Items[i].Name, products.Items[i].Sku, products.Items[i].Price, products.Items[i].Enabled, products.Items[i].Weight, products.Items[i].Name, currentTime, channelID, products.Items[i].ImageUrl)
			fmt.Println("Product added", products.Items[i].Name, " ", products.Items[i].Sku, " ", products.Items[i].Price, " ", products.Items[i].Enabled, " ", products.Items[i].Weight, " ", products.Items[i].Name, " ", currentTime, " ", channelID, " ", products.Items[i].ImageUrl)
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

		fmt.Printf("\n")

		for i := 0; i < len(ShippingMethod); i++ {
			toStrip := removeBob(ShippingMethod[i].Shipping.Method)
			fmt.Println(toStrip)

		}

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

func shopifyGenerator() string {
	var products shopifyProducts
	err := json.Unmarshal([]byte(getShopifyProducts()), &products)
	if err != nil {
		fmt.Println(err)
	}
	//Loop Through Products
	for i := 0; i < len(products.Products); i++ {
		fmt.Println(products.Products[i].Title)
		db, err := sql.Open("mysql", "root:root@tcp(127.0.0.1:8889)/goweb")
		if err != nil {
			panic(err.Error())
		}
		defer db.Close()
		//Instert Product into database
		// Inserts our data into the users table and returns with the result and a possible error.
		//Check if product already exists. If it does, update it
		collection := db.QueryRow(`SELECT sku FROM products WHERE sku = ?`, products.Products[i].Id)
		var sku string
		// Defining t in UTC for Unix method
		currentTime := currentTime()
		FoundProducts := collection.Scan(&sku)

		if FoundProducts == nil {
			fmt.Println("Product already exists")
			//Update product
			_, err = db.Exec(`UPDATE products SET name = ?, price = ?, quantity = ?, weight = ?, description = ?, image = ?, updated_at = ? WHERE sku = ?`,
				products.Products[i].Title, products.Products[i].Variants[0].Price, products.Products[i].Variants[0].InventoryQuantity, products.Products[i].Variants[0].Weight, products.Products[i].BodyHtml, products.Products[i].Image, currentTime, products.Products[i].Id)
			//Update variants as well if they exist
			if len(products.Products[i].Variants) > 1 {
				//Loop through variants
				for j := 0; j < len(products.Products[i].Variants); j++ {
					//if product already exists with variant, update it
					_, err = db.Exec(`UPDATE products SET name = ?, price = ?, quantity = ?, weight = ?, updated_at = ? WHERE sku = ?`,
						products.Products[i].Variants[j].Title, products.Products[i].Variants[j].Price, products.Products[i].Variants[j].InventoryQuantity, products.Products[i].Variants[j].Weight, currentTime, products.Products[i].Variants[j].Id)
				}
			}

		} else {
			//If product doesn't exist, insert it
			_, err = db.Exec(`INSERT INTO products (name, sku, price, quantity, weight, description, image,url_key,channel ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				products.Products[i].Title, products.Products[i].Id, products.Products[i].Variants[0].Price, products.Products[i].Variants[0].InventoryQuantity, products.Products[i].Variants[0].Weight, products.Products[i].BodyHtml, products.Products[i].Image, products.Products[i].Handle, "Shopify")
		}
		//If there are variants, insert them as well
		for j := 0; j < len(products.Products[i].Variants); j++ {
			fmt.Println(products.Products[i].Variants[j].Title)
			fmt.Println(products.Products[i].Variants[j].Price)
			_, err = db.Exec(`INSERT INTO products (name, sku, price, quantity, weight, description, image,url_key,channel, parent_sku ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				products.Products[i].Variants[j].Title, products.Products[i].Variants[j].Id, products.Products[i].Variants[j].Price, products.Products[i].Variants[j].InventoryQuantity, products.Products[i].Variants[j].Weight, products.Products[i].BodyHtml, products.Products[i].Image, products.Products[i].Id, "Shopify", products.Products[i].Id)
		}
	}
	return strconv.Itoa(len(products.Products))

}

func pushGenerator(w http.ResponseWriter) any {
	//TODO: get data from database and push to responder
	db, err := sql.Open("mysql", "root:root@tcp(127.0.0.1:8889)/goweb")
	if err != nil {
		panic(err.Error())
	}

	productsData, _ := db.Query("SELECT id, name, price, channel, quantity, sku, description FROM products") // WHERE id = ?", id)
	//Display all the products in the database to .html page for inventory management
	products := []bobSync{}

	for productsData.Next() {
		var product bobSync
		productsData.Scan(&product.Id, &product.Name, &product.Price, &product.Channel, &product.Quantity, &product.Sku, &product.Description)
		products = append(products, product)
		//LOop and search for variants
		variantsData, _ := db.Query("SELECT id, name, price, channel, quantity, sku, description FROM products WHERE parent_sku = ?", product.Sku)
		variants := []pushVariants{}
		for variantsData.Next() {
			var variant pushVariants
			variantsData.Scan(&variant.ID, &variant.Name)
			variants = append(variants, variant)

			//fmt.log(variant)
		}
	}

	//variants := pushVariants{
	//	ID:   0,
	//	Name: "Gundo",
	//}
	//inStuff := bobSync{
	//	Id:          1,
	//	Name:        "This",
	//	Price:       "224",
	//	Channel:     "Wix",
	//	Quantity:    "100",
	//	Sku:         "42425",
	//	Description: "This is the fucking this you are looking for right and I am going to serve it for you right now.",
	//	Image:       "http://somedummyshit.com/dummu.jpg",
	//	Variants:    variants,
	//}

	productsReadyPush := json.NewEncoder(w).Encode(products)

	return productsReadyPush
}

func apiOut(w http.ResponseWriter) {

	inStuff := User{
		Firstname: "API",
		Lastname:  "Testing",
		Age:       27,
	}

	json.NewEncoder(w).Encode(inStuff)
	log.Println(json.NewEncoder(w).Encode(inStuff))
}

func productsPush(w http.ResponseWriter) {
	inStuff := User{
		Firstname: "API",
		Lastname:  "Testing",
		Age:       27,
	}

	json.NewEncoder(w).Encode(inStuff)
	log.Println(json.NewEncoder(w).Encode(inStuff))
}
