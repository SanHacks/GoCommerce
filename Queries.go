package main

import (
	"database/sql"
	"fmt"
	"log"
	"time"
)

// Get Products from Shopify Store using API Key
// Insert Product into database
// Inserts our data into the users table and returns with the result and a possible error.
// Check if product already exists. If it does, update it
func pullProducts(products shopifyProducts) {
	//Loop Through Products
	for i := 0; i < len(products.Products); i++ {
		fmt.Println(products.Products[i].Title)
		db, err := startDB()
		if err != nil {
			panic(err.Error())
		}

		collection := db.QueryRow(`SELECT sku FROM products WHERE sku = ?`, products.Products[i].Id)
		var sku string
		// Defining t in UTC for Unix method
		currentTime := currentTime()
		FoundProducts := collection.Scan(&sku)

		if FoundProducts == nil {
			fmt.Println("Product already exists")
			//Update product
			_, err = db.Exec(`UPDATE products SET name = ?, price = ?, quantity = ?, weight = ?, description = ?,
                    image = ?, updated_at = ? WHERE sku = ?`,
				products.Products[i].Title, products.Products[i].Variants[0].Price,
				products.Products[i].Variants[0].InventoryQuantity, products.Products[i].Variants[0].Weight,
				products.Products[i].BodyHtml, products.Products[i].Image.Src, currentTime, products.Products[i].Id)
			//Update variants as well if they exist
			if len(products.Products[i].Variants) > 1 {
				//Loop through variants
				for j := 0; j < len(products.Products[i].Variants); j++ {
					//if product already exists with variant, update it
					_, err = db.Exec(`UPDATE products SET name = ?, price = ?, quantity = ?, 
                    weight = ?, updated_at = ? WHERE sku = ?`,
						products.Products[i].Variants[j].Title, products.Products[i].Variants[j].Price,
						products.Products[i].Variants[j].InventoryQuantity, products.Products[i].Variants[j].Weight,
						currentTime, products.Products[i].Variants[j].Id)
				}
			}

		} else {
			//If product doesn't exist, insert it
			_, err = db.Exec(`INSERT INTO products (name, sku, price, quantity, weight, description,
                      image,url_key,channel ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				products.Products[i].Title, products.Products[i].Id, products.Products[i].Variants[0].Price,
				products.Products[i].Variants[0].InventoryQuantity, products.Products[i].Variants[0].Weight,
				products.Products[i].BodyHtml, products.Products[i].Image.Src, products.Products[i].Handle, "Shopify")
		}

		//If there are variants, insert them as well
		for j := 0; j < len(products.Products[i].Variants); j++ {
			fmt.Println(products.Products[i].Variants[j].Title)
			fmt.Println(products.Products[i].Variants[j].Price)
			_, err = db.Exec(`INSERT INTO products (name, sku, price, quantity, weight, description,
				image,url_key,channel, parent_sku ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				products.Products[i].Variants[j].Title, products.Products[i].Variants[j].Id,
				products.Products[i].Variants[j].Price, products.Products[i].Variants[j].InventoryQuantity,
				products.Products[i].Variants[j].Weight, products.Products[i].BodyHtml, products.Products[i].Image.Src,
				products.Products[i].Id, "Shopify", products.Products[i].Id)
		}

	}
}

// Pull Magento Products from Magneto Through API and insert into database
// PullMagento checks if the product already exists in the database
// Check if the product already exists
// If it does, update the product
// If it doesn't, insert the product
func pullMagento(products magentoProducts, db *sql.DB, err error) {
	for i := 0; i < len(products.Items); i++ {
		fmt.Println(products.Items[i].Name)
		//TODO:: REVISIT THIS LOGIC IN TERMS OF UPDATING EXISTING PRODUCTS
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

			_, err = db.Exec(`UPDATE products SET name = ?, sku = ?, price = ?, quantity = ?, weight = ?, 
                    description = ?, updated_at = ? WHERE sku = ?`,
				products.Items[i].Name, products.Items[i].Sku, products.Items[i].Price, products.Items[i].Status,
				products.Items[i].Weight, products.Items[i].Name, currentTime, products.Items[i].Sku)

		} else {
			//TODO::Inject Image Downloader
			MagentoID := "Magento"

			_, err = db.Exec(`INSERT INTO products (name, sku, price, quantity, weight, description,
                      image,url_key,channel ) 
						VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,

				products.Items[i].Name, products.Items[i].Sku, products.Items[i].Price, products.Items[i].Price,
				products.Items[i].Weight, products.Items[i].Name, products.Items[i].CreatedAt,
				products.Items[i].Sku, MagentoID)

			fmt.Println("Product added", products.Items[i].Name, "", products.Items[i].Sku)
		}

	}
	log.Println("Pushing Products to RabbitMQ")
	//This is just a test for this functionality if it is even going to work when applied this way
	//still need to find a better place to put this :(
	PushToRabbitQueue()
}

// Last Step of the Wix Oauth process
func saveTokens(err error, Tokens WixOauth) error {
	db, err := startDB()
	if err != nil {
		panic(err.Error())
	}
	defer func(db *sql.DB) {
		err := db.Close()
		if err != nil {
		}
	}(db)
	_, err = db.Exec(`INSERT INTO access_tokens (access_token, refresh_token) VALUES (?, ?)`, Tokens.AccessToken,
		Tokens.RefreshToken)
	return err
}
