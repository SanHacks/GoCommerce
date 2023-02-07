package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"time"
)

func templates() (*template.Template, *template.Template, *template.Template) {
	tmpl := template.Must(template.ParseFiles("frontend/index.html"))
	platform := template.Must(template.ParseFiles("frontend/channels.html"))
	products := template.Must(template.ParseFiles("frontend/products.html"))
	return tmpl, platform, products
}

// Execute the templates functions and push the data to the to templates
func templateHandler(tmpl *template.Template, platform *template.Template, products *template.Template) {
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
				//log count and store id
				fmt.Println("Store ID: ", ecwidURL)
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
				fmt.Println("Store ID: ", MagentoData)
			}

			platform.Execute(w, struct {
				Success     bool
				ChannelData any
			}{Success: true, ChannelData: MagentoData})
		} else if platformId == "wix" {
			WoocommerceGenerator()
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
}
