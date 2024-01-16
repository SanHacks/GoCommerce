/*
 * Copyright (c) 2023.
 */

package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strings"
	"time"
)

func authFactory(integration *template.Template) {
	http.HandleFunc("/integration", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			err := integration.Execute(w, nil)
			if err != nil {
				log.Println(err)
				return
			}
			return
		}

		details := Products{
			Time:     time.Time{},
			QueryIn:  r.FormValue("channel"),
			shopName: r.FormValue("shopName"),
		}
		// do something with details
		_ = details
		//generateImage from submitted form query
		var productId = details.QueryIn
		var shop = details.shopName
		//Log entry of all the search queries
		log.Println("Search Query: ", details.QueryIn)
		//Get Authorization Code from 3rd Party Platform based on the platform selected from the form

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
			//TODO:: oauth Step 1, Trigger Flow to request access tokens
			shop = strings.Replace(shop, "https://", "", -1)
			shop = strings.Replace(shop, "http://", "", -1)
			shop = strings.Replace(shop, "www.", "", -1)
			//
			redirectUrl := "https://mulalo-6254.myshopify.com/admin/oauth/install_custom_app?client_id=ab96ac342ad1898410ec3ecabfd7576a&signature=eyJfcmFpbHMiOnsibWVzc2FnZSI6ImV5SmxlSEJwY21WelgyRjBJam94TmpjM01EQTBOREl4TENKd1pYSnRZVzVsYm5SZlpHOXRZV2x1SWpvaWJYVnNZV3h2TFRZeU5UUXViWGx6YUc5d2FXWjVMbU52YlNJc0ltTnNhV1Z1ZEY5cFpDSTZJbUZpT1RaaFl6TTBNbUZrTVRnNU9EUXhNR1ZqTTJWallXSm1aRGMxTnpaaElpd2ljSFZ5Y0c5elpTSTZJbU4xYzNSdmJWOWhjSEFpZlE9PSIsImV4cCI6IjIwMjMtMDItMjhUMTg6MzM6NDEuNDQ4WiIsInB1ciI6bnVsbH19--0a250599019666ddfee35edf22a97ab5519c2cb9"

			log.Println("Redirecting to: ", redirectUrl)
			http.Redirect(w, r, redirectUrl, http.StatusSeeOther)
			integration.Execute(w, struct {
				Success     bool
				ChannelData any
			}{Success: true, ChannelData: redirectUrl})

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
			//TODO:Oauth Step 1, Trigger Flow to request access tokens
			redirectURL := "https://www.wix.com/installer/install?appId=250142eb-051f-44c2-a209-43229b74c05e&redirectUrl=https://313ad44f11db.in.ngrok.io/wix/auth"
			http.Redirect(w, r, redirectURL, http.StatusSeeOther)

			integration.Execute(w, struct {
				Success     bool
				ChannelData any
			}{Success: true, ChannelData: redirectURL})

		} else {
			fmt.Println("No Platform Selected")
		}
	})
}

func wixAuth() {
	//TODO::Step 2, Oauth, Now Use The Code received to fetch Tokens
	http.HandleFunc("/wix/auth", func(w http.ResponseWriter, r *http.Request) {
		//Log request info
		WixLogger(r)

		//Get Code
		var WixCode = r.URL.Query().Get("code")

		println("Wix Code: ", WixCode)

		//TODO:Step 3, Use Code and redirect after storing to db
		goGetTokens := getWixTokens(WixCode)
		if goGetTokens != "" {
			redirectURL := "/integration"
			//Readirect to platform after successfull oAuth
			http.Redirect(w, r, redirectURL, http.StatusSeeOther)

		} else {
			fmt.Println("No Store ID")
		}

	})
}

func shopifyAuth() {
	//TODO:: Step 2, Oauth, Now Use The Code received to fetch Tokens
	http.HandleFunc("/shopify/auth", func(w http.ResponseWriter, r *http.Request) {
		//Log request info

		//Get Code
		var ShopifyCode = r.URL.Query().Get("code")

		println("Shopify Code: ", ShopifyCode)

		//TODO::Step 2 of 2, Use Code and redirect after storing to db
		goGetTokens := getShopifyTokens()
		log.Println("Shopify Tokens: ", goGetTokens)
		if goGetTokens != "" {
			redirectURL := "/integration"
			//Redirect to platform after successful oAuth
			http.Redirect(w, r, redirectURL, http.StatusSeeOther)

		} else {
			fmt.Println("No Store ID")
		}

	})
}
