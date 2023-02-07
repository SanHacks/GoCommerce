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

func templates() (*template.Template, *template.Template, *template.Template, *template.Template) {
	tmpl := template.Must(template.ParseFiles("frontend/index.html"))
	platform := template.Must(template.ParseFiles("frontend/channels.html"))
	products := template.Must(template.ParseFiles("frontend/products.html"))
	inventory := template.Must(template.ParseFiles("frontend/inventory.html"))
	return tmpl, platform, products, inventory
}

// Execute the templates functions and push the data to the to templates
func templateHandler(tmpl *template.Template, platform *template.Template, products *template.Template, inventory *template.Template) {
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
		} else if platformId == "shopify" {
			ShopifyGenerator()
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
				log.Printf("Product Count: %s", wixData)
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

		} else if productId == "shopify" {
			ShopifyGenerator()
		} else if productId == "Magento" {
			var MagentoData = MagentoGenerator()
			if MagentoData != "" {
				//log count and store id
				fmt.Println("Store ID: ", MagentoData)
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
			var id int
			var name string
			var price int
			var channel string
			var sku string
			var quantity int
			var description string
			for productsData.Next() {

				productData := productsData.Scan(&id, &name, &price, &channel, &quantity, &sku, &description)
				if productData != nil {
					panic(productData.Error())
				}
				fmt.Println(id)
				fmt.Println(name)
				fmt.Println(price)
				fmt.Println(channel)
				fmt.Println(sku)
				fmt.Println(quantity)
				fmt.Println(description)
			}
			//execute data to template/HTML image , name, price, channel, quantity, sku, description
			inventory.Execute(w, struct {
				Data any
			}{Data: productsData})
			return
		}

		details := Products{
			Time:    time.Time{},
			QueryIn: r.FormValue("channel"),
		}

		// do something with details
		_ = details
		//generateImage from submitted form query
		//var productId = details.QueryIn
		//Log entry of all the search queries
		log.Println("Search Query: ", details.QueryIn)

	})
}
