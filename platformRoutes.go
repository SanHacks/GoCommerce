/*
 * Copyright (c) 2023.
 */

package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"main/pageRouter"
	"net/http"
	"time"

	"github.com/gorilla/mux"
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
	///*	router.HandleFunc("/platform/login", mainHandler).Methods("POST")
	//	router.HandleFunc("/platform/logout", mainHandler)
	//	router.HandleFunc("/platform/home", mainHandler)
	//router.HandleFunc("/channels", mainHandler)
	//	router.HandleFunc("/channel", mainHandler)
	//	router.HandleFunc("/settings", mainHandler)
	//	router.HandleFunc("/signup", mainHandler)
	//	router.HandleFunc("/channels/ecwid", mainHandler)
	//	router.HandleFunc("/channels/magento", mainHandler)
	//	router.HandleFunc("/channels/shopify", mainHandler)
	//	router.HandleFunc("/channels/wix", mainHandler)
	//	router.HandleFunc("/channels/template/{id}/{channel}", mainHandler)
	//*/
	//ECWID
	router.HandleFunc("/api/ecwid", EcwidHandler)
	router.HandleFunc("/api/ecwid/orders", EcwidOrdersHandler)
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
	router.HandleFunc("api/rates", RatesAtCheckout)

	//WIX
	router.HandleFunc("/api/wix", wixHandler)

}

// Execute the templates functions and push the data to templates
// Front End routes
func templateHandler(tmpl, platform, products, inventory, integration, searchEngine, product, channels, multiChannel, reports, businessRules, notifications, templatesDesign, templateSchedule *template.Template) {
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

		err := tmpl.Execute(w, struct {
			Success  bool
			ImageURL string
		}{Success: true, ImageURL: imageOut.Data[0].Url})
		if err != nil {
			return
		}
		log.Println("Image URL: ", imageURL)

	})

	http.HandleFunc("/platform", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			err := platform.Execute(w, nil)
			if err != nil {
				return
			}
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
		switch platformId {
		case "Ecwid":
			//fmt.Println(EcwidGenerator())
			var ecwidURL = EcwidGenerator()
			if ecwidURL != "" {
				log.Printf("Product Count: %s", ecwidURL)
			}
			platform.Execute(w, struct {
				Success     bool
				ChannelData any
			}{Success: true, ChannelData: ecwidURL})
		case "woocommerce":
			WoocommerceGenerator()
		case "Wix":
			var wixData = WixGenerator()
			if wixData != "" {
				//log count and store id
				log.Println("Product Count: ", wixData)
			}

			platform.Execute(w, struct {
				Success     bool
				ChannelData any
			}{Success: true, ChannelData: wixData})
		case "Shopify":
			var shopifyData = shopifyGenerator()
			if shopifyData != "" {
				//log count and store id
				log.Println("Number Of Products Synced: ", shopifyData)
			}

			err := integration.Execute(w, struct {
				Success     bool
				ChannelData any
			}{Success: true, ChannelData: shopifyData})
			if err != nil {
				return
			}
		case "Akeneo":
			var AkeneoData = AkeneoGenerator()
			if AkeneoData != "" {
				log.Print("Product Count: %s", AkeneoData)
			}
			err := integration.Execute(w, struct {
				Success     bool
				ChannelData any
			}{Success: true, ChannelData: AkeneoData})
			if err != nil {
				return
			}
		case "Magento":
			var MagentoData = MagentoGenerator()
			if MagentoData != "" {
				//log count and store id
				log.Printf("Product Count: %s", MagentoData)
			}

			platform.Execute(w, struct {
				Success     bool
				ChannelData any
			}{Success: true, ChannelData: MagentoData})
		default:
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
		switch productId {
		case "Ecwid":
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
		case "woocommerce":
			WoocommerceGenerator()
		case "Shopify":
			var shopifyData = shopifyGenerator()
			if shopifyData != "" {
				//log count and store id
				fmt.Println("Number Of Products Synced: ", shopifyData)
			}

			err := products.Execute(w, struct {
				Success     bool
				ChannelData any
			}{Success: true, ChannelData: shopifyData})
			if err != nil {

				return
			}
		case "Magento":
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
			getProducts(w, inventory)
			return
		}

		if r.Method == http.MethodPost {
			db, _ := startDB()

			productsData, _ := db.Query("SELECT id, name, price, channel, quantity, sku, description, COUNT(*) FROM products") // WHERE id = ?", id)
			//Display all the products in the database to .html page for inventory management
			var products []Product
			log.Println(products)
			for productsData.Next() {
				var product Product
				productsData.Scan(&product.Id, &product.Name, &product.Price, &product.Channel, &product.Quantity, &product.Sku, &product.Description, &product.Count)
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

				db, err := startDB()
				if err != nil {
					log.Println(err.Error())
				}

				//Request Products Information From the DB
				productsData, _ := db.Query("SELECT id, name, price, channel, quantity, sku, description FROM products") // WHERE id = ?", id)
				//Display all the products in the database to .html page for inventory management
				var products []openHouseSync

				//Loop through products and get variants
				for productsData.Next() {
					var product openHouseSync
					productsData.Scan(&product.Id, &product.Name, &product.Price, &product.Channel, &product.Quantity, &product.Sku, &product.Description)
					for variants := 0; variants < variants; variants++ {
						variantInfo, err := db.Query("SELECT id, name, price, channel, quantity, sku, description,parent_sku FROM products WHERE parent_sku != nil")

						if err != nil {
							log.Println(err)
						} else {
							for variantInfo.Next() {
								var storeStuff openHouseSync

								variantInfo.Scan(&storeStuff.Variants.Sku, &storeStuff.Variants.Id, &storeStuff.Variants.Price, &storeStuff.Variants.Quantity, &storeStuff.Variants.Description, &storeStuff.Variants.Channel)
								products = append(products, product, storeStuff)

							}
						}

					}

					products = append(products, product)

				}
				//add headers to the response
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				w.WriteHeader(http.StatusCreated)
				productsReadyPush := json.NewEncoder(w).Encode(products)
				log.Println(productsReadyPush)
				pushToParty(products)

				//var GeneratePush = pushGenerator(w)
				//if GeneratePush != "" {
				log.Println(products)

				//}
			}

			//inventory.Execute(w, products)
			log.Println("Inventory Page Loaded")
			//log.Println("Products: ", products)

			inventory.Execute(w, struct {
				Success     bool
				Channel     any
				ChannelData any
			}{Success: true, Channel: GeneratePush, ChannelData: products})
		}
	})

	http.HandleFunc("/search", func(w http.ResponseWriter, r *http.Request) {

		if r.Method == http.MethodGet {
			db, productsData := GetProductsSelection()
			products := sortProductData(productsData)
			platformRequestLogger(db, r)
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
				Action:  r.FormValue("action"),
			}

			// do something with the data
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
				pushToParty(products)
			}
			//inventory.Execute(w, products)
			log.Println("Search Query for " + inputData + " Loaded")
			//log.Println("Products: ", products)
			if actionInput == SYNC {
				err := searchEngine.Execute(w, struct {
					Success     bool
					Channel     any
					ChannelData any
				}{Success: true, Channel: GeneratePush, ChannelData: products})
				if err != nil {
					return
				}
				log.Println("Search Query for " + inputData + " Loaded")
			} else {
				err := searchEngine.Execute(w, struct {
					Success     bool
					Channel     any
					ChannelData any
					Search      string
				}{Success: false, Channel: GeneratePush, ChannelData: products, Search: inputData})
				if err != nil {
					return
				}
			}
			return
		}
	})

	//Order Page , Pull Orders from all the channels
	http.HandleFunc("/orders", func(w http.ResponseWriter, r *http.Request) {

		if r.Method == http.MethodGet {
			err := reports.Execute(w, nil)
			if err != nil {
				return
			}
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

		if r.Method == http.MethodPost {
			switch platformId {
			case "Wix":
				//Get Orders from Wix
				//orders := wixOrders()
				break
			case "shopify":
				//Get Orders from Shopify
				//orders := shopifyOrders()
				break
			case "bigcommerce":
				//Get Orders from BigCommerce
				//orders := bigcommerceOrders()
				break
			case "woocommerce":
				//Get Orders from WooCommerce
				//orders := woocommerceOrders()
				break
			case "magento":
				//Get Orders from Magento
				var MagentoData = MagentoGenerator()
				if MagentoData != "" {
					//log count and store id
					log.Printf("Product Count: %s", MagentoData)
				}

				platform.Execute(w, struct {
					Success     bool
					ChannelData any
				}{Success: true, ChannelData: MagentoData})
				break
			default:
				//Get Orders from all the channels
				log.Println("No Channel Selected")
				break
			}
		}
	})

	AuthCollectionEntryPoints(integration)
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
	//Use pageRouter to handle all the page routes
	//NOTICE::product := pageRouter.PageRoutes("/product", product, http.MethodGet)
	//TODO:: Handle requests for all below routes
	pageRouter.PageRoutes("/channels", channels, http.MethodGet)
	pageRouter.PageRoutes("/multi", multiChannel, http.MethodGet)
	pageRouter.PageRoutes("/templates", templatesDesign, http.MethodGet)
	pageRouter.PageRoutes("/reports", reports, http.MethodGet)
	pageRouter.PageRoutes("/notifications", notifications, http.MethodGet)
	pageRouter.PageRoutes("/settings", templatesDesign, http.MethodGet)
	pageRouter.PageRoutes("/rules", businessRules, http.MethodGet)
	//TODO: ADD Catalogue
	pageRouter.PageRoutes("/catalog", templatesDesign, http.MethodGet)
	//TODO: Add a new page for customers
	//pageRouter.PageRoutes("/orders", templatesDesign, http.MethodGet)
	pageRouter.PageRoutes("/customers", templatesDesign, http.MethodGet)
	pageRouter.PageRoutes("/scheduler", templateSchedule, http.MethodGet)
}

func AuthCollectionEntryPoints(integration *template.Template) {
	//AUTH Pages
	authFactory(integration)
	//Wix Auth
	wixAuth()
	//Shopify Auth
	shopifyAuth()
}

// platformRequestLogger logs all the requests made to the platform
func platformRequestLogger(db *sql.DB, r *http.Request) {
	db.Exec("INSERT INTO PlatformLogs (request, timestamp) VALUES (?, ?)", r, time.Now())
	log.Println("Request Logged")
	//inventory.Execute(w, products)
	log.Println("Inventory Page Loaded")
	//log.Println("Products: ", products)
}

// getProducts gets all the products from the database
func getProducts(w http.ResponseWriter, inventory *template.Template) {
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
