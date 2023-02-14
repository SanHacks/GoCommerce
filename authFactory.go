/*
 * Copyright (c) 2023.
 */

package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"time"
)

func authFactory(integration *template.Template) {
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
}

func wixAuth() {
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
}
