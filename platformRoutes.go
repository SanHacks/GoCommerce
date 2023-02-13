package main

import (
	"encoding/json"
	"fmt"
	"github.com/gorilla/mux"
	"html/template"
	"log"
	"net/http"
	"time"
)

// ROUTES FOR PLATFORMS
// THIS IS WHERE THE ROUTES FOR THE PLATFORMS ARE DEFINED
// THESE ROUTES ARE USED TO CALL THE FUNCTIONS IN THE PLATFORMS HANDLERS
// ALL THE METHODS ARE DEFINED IN THE PLATFORMS HANDLERS , THE ROUTES ARE JUST USED TO CALL THE FUNCTIONS
// API Routes
func platfomrRouter(router *mux.Router) {
	//PLATFORM
	router.HandleFunc("/", indexHandler)
	router.HandleFunc("/api", apiHandler).Methods("GET")
	router.HandleFunc("platform/search", searchHandler).Methods("GET")
	router.HandleFunc("/api/products", productHandler)
	router.HandleFunc("/webhooks", webhookHandler).Methods("POST")
	router.HandleFunc("/api/push", pushHandler)
	//TODO: Handle New Routes
	/*	router.HandleFunc("/platform/login", mainHandler).Methods("POST")
		router.HandleFunc("/platform/logout", mainHandler)
		router.HandleFunc("/platform/home", mainHandler)
		router.HandleFunc("/platform/channels", mainHandler)
		router.HandleFunc("/platform/channel", mainHandler)
		router.HandleFunc("/platform/settings", mainHandler)
		router.HandleFunc("/platform/signup", mainHandler)
		router.HandleFunc("/platform/channels/ecwid", mainHandler)
		router.HandleFunc("/platform/channels/magento", mainHandler)
		router.HandleFunc("/platform/channels/shopify", mainHandler)
		router.HandleFunc("/platform/channels/wix", mainHandler)
		router.HandleFunc("/platform/channels/template/{id}/{channel}", mainHandler)
	*/
	//ECWID
	router.HandleFunc("/api/ecwid", EcwidHandler)
	//WOO
	router.HandleFunc("/api/woocommerce", woocommerceHandler)

	//Shopify
	router.HandleFunc("/api/shopify", shopifyHandler)
	//router.HandleFunc("/api/listen", listenerHandler)
	router.HandleFunc("/ecwidtoken", AuthHandler)
	//MAGENTO
	router.HandleFunc("/tokenhandler", AccessTokenHandler).Methods("POST")
	router.HandleFunc("/api/magento", magentoHandler)
	router.HandleFunc("/api/magento/orders", MagentoOrderHandler)

	//WIX
	router.HandleFunc("/api/wix", wixHandler)

}

// Execute the templates functions and push the data to templates
// Front End routes
func templateHandler(tmpl, platform, products, inventory, integration, searchEngine, product *template.Template) {
	//AIGEN HOMEPAGE ROUTER

	//TODO:: Remove This Route From Project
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

			db, _ := startDB()

			productsData, _ := db.Query("SELECT id, name, price, channel, quantity, sku, description FROM products") // WHERE id = ?", id)
			//Display all the products in the database to .html page for inventory management
			var products []Product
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
			db, _ := startDB()

			productsData, _ := db.Query("SELECT id, name, price, channel, quantity, sku, description FROM products") // WHERE id = ?", id)
			//Display all the products in the database to .html page for inventory management
			var products []Product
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
			if productId == SYNC {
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
	http.HandleFunc("/search", func(w http.ResponseWriter, r *http.Request) {

		if r.Method == http.MethodGet {

			db, _ := startDB()

			productsData, _ := db.Query("SELECT id, name, price, channel, quantity, sku, description FROM products limit 20") // WHERE id = ?", id)
			//Display all the products in the database to .html page for inventory management
			var products []Product
			for productsData.Next() {
				var product Product
				productsData.Scan(&product.Id, &product.Name, &product.Price, &product.Channel, &product.Quantity, &product.Sku, &product.Description)
				//Add The Pointed Data To Payload
				products = append(products, product)
			}
			db.Exec("INSERT INTO PlatformLogs (request, timestamp) VALUES (?, ?)", r, time.Now())
			log.Println("Request Logged")
			//inventory.Execute(w, products)
			log.Println("Inventory Page Loaded")
			//log.Println("Products: ", products)

			searchEngine.Execute(w, struct {
				Success     bool
				ChannelData any
			}{Success: false, ChannelData: products})

			return
		}
		//If Request is post, check for user input
		if r.Method == http.MethodPost {
			//Get Data From Form
			details := Products{
				Time:    time.Time{},
				QueryIn: r.FormValue("seachContext"),
				//Action:  r.FormValue("action"),
			}

			// do something with the data
			//
			_ = details

			var inputData = details.QueryIn
			var actionInput = details.Action

			db, _ := startDB()

			productsData, _ := db.Query("SELECT id, name, price, channel, quantity, sku, description FROM products WHERE name LIKE ?", "%"+inputData+"%") // WHERE id = ?", id)
			//Display all the products in the database to .html page for inventory management
			var products []Product
			for productsData.Next() {
				var product Product
				productsData.Scan(&product.Id, &product.Name, &product.Price, &product.Channel, &product.Quantity, &product.Sku, &product.Description)
				products = append(products, product)
			}

			//Log entry of all the search queries
			log.Println("Search Query: ", actionInput+" "+inputData)
			var GeneratePush = ""
			if actionInput == SYNC {
				var GeneratePush = pushToParty(products)
				if GeneratePush != "" {
					log.Println(GeneratePush)
				}
			}

			//inventory.Execute(w, products)
			log.Println("Search Query for " + inputData + " Loaded")
			//log.Println("Products: ", products)
			if actionInput == SYNC {
				searchEngine.Execute(w, struct {
					Success     bool
					Channel     any
					ChannelData any
				}{Success: true, Channel: GeneratePush, ChannelData: products})
			} else {
				searchEngine.Execute(w, struct {
					Success     bool
					Channel     any
					ChannelData any
					Search      string
				}{Success: false, Channel: GeneratePush, ChannelData: products, Search: inputData})
			}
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
			//TODO:: Oauth Step 1, Trigger Flow to request access tokens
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

	//TODO:: Step 2, Oauth, Now Use The Code received to fetch Tokens
	http.HandleFunc("/wix/auth", func(w http.ResponseWriter, r *http.Request) {
		//Log request info
		WixLogger(r)

		//Get Code
		var WixCode = r.URL.Query().Get("code")

		println("Wix Code: ", WixCode)

		//Step 3, Use Code and redirect after storing to db
		goGetTokens := getWixTokens(WixCode)
		if goGetTokens != "" {
			redirectURL := "/integration"
			//Readirect to platform after successfull oAuth
			http.Redirect(w, r, redirectURL, http.StatusSeeOther)

		} else {
			fmt.Println("No Store ID")
		}

	})
	//Get Product from proudct id and display in template product.html page for inventory management
	http.HandleFunc("/product", func(w http.ResponseWriter, r *http.Request) {
		//Get Product ID from URL
		id := r.URL.Query().Get("id")

		//Get Product Data from Database
		db, _ := startDB()
		productsData, _ := db.Query("SELECT id, name, price, channel, quantity, sku, description, image FROM products WHERE id = ?", id)
		//Display all the products in the database to .html page for inventory management
		var products []Product
		for productsData.Next() {
			var product Product
			productsData.Scan(&product.Id, &product.Name, &product.Price, &product.Channel, &product.Quantity, &product.Sku, &product.Description, &product.Image)
			products = append(products, product)
		}
		log.Println("Product ID: ", id)
		log.Println("Product Data: ", products)
		product.Execute(w, struct {
			Success     bool
			ChannelData any
		}{Success: false, ChannelData: products})
		return
	})

}
