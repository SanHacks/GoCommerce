package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"time"
)

func templates() (*template.Template, *template.Template, *template.Template, *template.Template, *template.Template) {
	tmpl := template.Must(template.ParseFiles("frontend/index.html"))
	platform := template.Must(template.ParseFiles("frontend/channels.html"))
	products := template.Must(template.ParseFiles("frontend/sync.html"))
	inventory := template.Must(template.ParseFiles("frontend/inventory.html"))
	integration := template.Must(template.ParseFiles("frontend/authentication.html"))
	return tmpl, platform, products, inventory, integration
}

// Execute the templates functions and push the data to the to templates
func templateHandler(tmpl *template.Template, platform *template.Template, products *template.Template, inventory *template.Template, integration *template.Template) {
	//AIGEN HOMEPAGE ROUTER
	http.HandleFunc("/aigen", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			tmpl.Execute(w, nil)
			return
		}

		details := search{
			Time:    time.Time{},
			QueryIn: r.FormValue("search"),
		}
		// do something with details
		_ = details
		//generateImage from submitted form query
		var imageURL = GenerateImage(details.QueryIn)
		//Log entry of all the search queries
		log.Println("Search Query: ", details.QueryIn)
		//display the image on the home page
		var imageOut GenerateImages
		getJsonValues := json.Unmarshal([]byte(imageURL), &imageOut)
		if getJsonValues != nil {
			log.Println("Error in Unmarshalling JSON")
		}

		tmpl.Execute(w, struct {
			Success  bool
			ImageURL string
		}{Success: true, ImageURL: imageOut.Data[0].Url})
		log.Println("Image URL: ", imageURL)

	})

	http.HandleFunc("/platform", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			platform.Execute(w, nil)
			return
		}

		details := Channels{
			Time:    time.Time{},
			QueryIn: r.FormValue("channel"),
		}
		// do something with details
		_ = details
		//generateImage from submitted form query
		var platformId = details.QueryIn
		//Log entry of all the search queries
		log.Println("Search Query: ", details.QueryIn)
		//get products from the platform

		//getAllProducts := GetProducts(platformId)
		//Check For Platform ID and pull products from the platform
		if platformId == "Ecwid" {
			//fmt.Println(EcwidGenerator())
			var ecwidURL = EcwidGenerator()
			if ecwidURL != "" {
				log.Printf("Product Count: %s", ecwidURL)
			}
			platform.Execute(w, struct {
				Success     bool
				ChannelData any
			}{Success: true, ChannelData: ecwidURL})

		} else if platformId == "woocommerce" {
			WoocommerceGenerator()
		} else if platformId == "Shopify" {
			var shopifyData = shopifyGenerator()
			if shopifyData != "" {
				//log count and store id
				log.Println("Number Of Products Synced: ", shopifyData)
			}

			integration.Execute(w, struct {
				Success     bool
				ChannelData any
			}{Success: true, ChannelData: shopifyData})
		} else if platformId == "Magento" {
			var MagentoData = MagentoGenerator()
			if MagentoData != "" {
				//log count and store id
				log.Printf("Product Count: %s", MagentoData)
			}

			platform.Execute(w, struct {
				Success     bool
				ChannelData any
			}{Success: true, ChannelData: MagentoData})

		} else if platformId == "Wix" {
			var wixData = WixGenerator()
			if wixData != "" {
				//log count and store id
				log.Println("Product Count: ", wixData)
			}

			platform.Execute(w, struct {
				Success     bool
				ChannelData any
			}{Success: true, ChannelData: wixData})

		} else {
			log.Println("No Platform Selected")
		}

		//display the image on the home page
		//var imageOut GenerateImages
		//getJsonValues := json.Unmarshal([]byte(imageURL), &imageOut)
		//if getJsonValues != nil {
		//	log.Println("Error in Unmarshalling JSON")
		//}

		log.Println("Channel Synced: ", platformId)

	})

	http.HandleFunc("/products", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			products.Execute(w, nil)
			return
		}

		details := Products{
			Time:    time.Time{},
			QueryIn: r.FormValue("channel"),
		}
		// do something with details
		_ = details
		//generateImage from submitted form query
		var productId = details.QueryIn
		//Log entry of all the search queries
		log.Println("Search Query: ", details.QueryIn)
		//get products from the platform

		//getAllProducts := GetProducts(platformId)
		//Check For Platform ID and pull products from the platform
		if productId == "Ecwid" {
			//fmt.Println(EcwidGenerator())
			var ecwidURL = EcwidGenerator()
			if ecwidURL != "" {
				//log count and store id
				fmt.Println("Store ID: ", ecwidURL)
			}
			products.Execute(w, struct {
				Success     bool
				ChannelData any
			}{Success: true, ChannelData: ecwidURL})

		} else if productId == "woocommerce" {
			WoocommerceGenerator()

		} else if productId == "Shopify" {
			var shopifyData = shopifyGenerator()
			if shopifyData != "" {
				//log count and store id
				fmt.Println("Number Of Products Synced: ", shopifyData)
			}

			products.Execute(w, struct {
				Success     bool
				ChannelData any
			}{Success: true, ChannelData: shopifyData})

		} else if productId == "Magento" {
			var MagentoData = MagentoGenerator()
			if MagentoData != "" {
				//log count and store id
				fmt.Println("Number Of Products Synced: ", MagentoData)
			}

			products.Execute(w, struct {
				Success     bool
				ChannelData any
			}{Success: true, ChannelData: MagentoData})
		}
	})

	http.HandleFunc("/inventory", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {

			db, _ := sql.Open("mysql", "root:root@tcp(127.0.0.1:8889)/goweb")

			productsData, _ := db.Query("SELECT id, name, price, channel, quantity, sku, description FROM products") // WHERE id = ?", id)
			//Display all the products in the database to .html page for inventory management
			products := []Product{}
			for productsData.Next() {
				var product Product
				productsData.Scan(&product.Id, &product.Name, &product.Price, &product.Channel, &product.Quantity, &product.Sku, &product.Description)
				products = append(products, product)
			}

			//inventory.Execute(w, products)
			log.Println("Inventory Page Loaded")
			//log.Println("Products: ", products)

			inventory.Execute(w, struct {
				Success     bool
				ChannelData any
			}{Success: false, ChannelData: products})

			return
		}

		if r.Method == http.MethodPost {
			db, _ := sql.Open("mysql", "root:root@tcp(127.0.0.1:8889)/goweb")

			productsData, _ := db.Query("SELECT id, name, price, channel, quantity, sku, description FROM products") // WHERE id = ?", id)
			//Display all the products in the database to .html page for inventory management
			products := []Product{}
			for productsData.Next() {
				var product Product
				productsData.Scan(&product.Id, &product.Name, &product.Price, &product.Channel, &product.Quantity, &product.Sku, &product.Description)
				products = append(products, product)
			}

			details := Products{
				Time:    time.Time{},
				QueryIn: r.FormValue("action"),
			}
			// do something with details
			_ = details
			//generateImage from submitted form query
			var productId = details.QueryIn
			//Log entry of all the search queries
			log.Println("Search Query: ", details.QueryIn)
			var GeneratePush = ""
			if productId == "push" {
				var GeneratePush = pushGenerator(w)
				if GeneratePush != "" {
					log.Println(GeneratePush)
				}
			}

			//inventory.Execute(w, products)
			log.Println("Inventory Page Loaded")
			//log.Println("Products: ", products)

			inventory.Execute(w, struct {
				Success     bool
				Channel     any
				ChannelData any
			}{Success: true, Channel: GeneratePush, ChannelData: products})

			return
		}

	})

	http.HandleFunc("/integration", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			integration.Execute(w, nil)
			return
		}

		details := Products{
			Time:    time.Time{},
			QueryIn: r.FormValue("channel"),
		}
		// do something with details
		_ = details
		//generateImage from submitted form query
		var productId = details.QueryIn
		//Log entry of all the search queries
		log.Println("Search Query: ", details.QueryIn)
		//Get Authoization Code from 3rd Party Platform based on the platform selected from the form

		//Check For Platform ID and pull products from the platform
		if productId == "Ecwid" {
			//fmt.Println(EcwidGenerator())
			var ecwidURL = EcwidGenerator()
			if ecwidURL != "" {
				//log count and store id
				fmt.Println("Store ID: ", ecwidURL)
			}
			//OUTPUT TO TEMPLATE
			integration.Execute(w, struct {
				Success     bool
				ChannelData any
			}{Success: true, ChannelData: ecwidURL})

			//redict to the ecwid url

		} else if productId == "woocommerce" {
			WoocommerceGenerator()

		} else if productId == "Shopify" {

			var shopifyData = shopifyGenerator()
			if shopifyData != "" {
				//log count and store id
				log.Println("Number Of Products Synced: ", shopifyData)
			}

			integration.Execute(w, struct {
				Success     bool
				ChannelData any
			}{Success: true, ChannelData: shopifyData})

		} else if productId == "Magento" {
			var MagentoData = MagentoGenerator()
			if MagentoData != "" {
				//log count and store id
				log.Println("Number Of Products: ", MagentoData)
			}

			integration.Execute(w, struct {
				Success     bool
				ChannelData any
			}{Success: true, ChannelData: MagentoData})

		} else if productId == "Wix" {
			redirectURL := "https://www.wix.com/installer/install?appId=250142eb-051f-44c2-a209-43229b74c05e&redirectUrl=https://cbc78689981f.in.ngrok.io/wix/auth"
			http.Redirect(w, r, redirectURL, http.StatusSeeOther)

			integration.Execute(w, struct {
				Success     bool
				ChannelData any
			}{Success: true, ChannelData: redirectURL})

		} else {
			fmt.Println("No Platform Selected")
		}
	})

	http.HandleFunc("/wix/auth", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("Wix Auth")
		fmt.Println(r.URL.Query())

		fmt.Println(r.URL.Query().Get("code"))
		fmt.Println(r.URL.Query().Get("state"))

		var WixCode = r.URL.Query().Get("code")

		println("Wix Code: ", WixCode)

		goGetTokens := getWixTokens(WixCode)
		if goGetTokens != "" {
			redirectURL := "/integration"
			http.Redirect(w, r, redirectURL, http.StatusSeeOther)

		} else {
			fmt.Println("No Store ID")
		}

	})
}
