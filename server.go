package main

import (
	"fmt"
	"net/http"

	_ "github.com/gorilla/websocket"
)

/*
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hello, you've requested: %s\n", r.URL.Path)
	})
*/
func indexHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	_, err := fmt.Fprint(w, getValues(), "\n"+"Requested URL IS :"+r.URL.Path)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}

	//fs := http.FileServer(http.Dir("static/"))
	//http.Handle("/static/", http.StripPrefix("/static/", fs))

}
func mainHandler(w http.ResponseWriter, r *http.Request) {

	_, err := fmt.Fprint(w, getValues(), "\n"+"Requested URL IS :"+r.URL.Path)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}

	//fs := http.FileServer(http.Dir("static/"))
	//http.Handle("/static/", http.StripPrefix("/static/", fs))

}

func searchHandler(w http.ResponseWriter, _ *http.Request) {
	_, err := fmt.Fprint(w, searchResponse())
	apiOut(w, 200, 1)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}

func apiHandler(w http.ResponseWriter, _ *http.Request) {
	_, err := fmt.Fprint(w, apiResponse())
	//Send Requested Data As JSON
	apiOut(w, 200, 1)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}

func productsHandler(w http.ResponseWriter) {
	_, err := fmt.Fprint(w, MagentoGenerator())
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}

func productHandler(w http.ResponseWriter, r *http.Request) {
	_, err := fmt.Fprint(w, "Requested URL IS :"+r.URL.Path)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}
func imageHandler(w http.ResponseWriter, _ *http.Request) {
	_, err := fmt.Fprint(w, GeneratorResponse("A product image"))
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}

func EcwidHandler(w http.ResponseWriter, _ *http.Request) {
	_, err := fmt.Fprint(w, EcwidGenerator())
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}

func EcwidOrdersHandler(w http.ResponseWriter, _ *http.Request) {
	_, err := fmt.Fprint(w, EcwidOrdersGenerator())
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}

func magentoHandler(w http.ResponseWriter, _ *http.Request) {
	_, err := fmt.Fprint(w, MagentoGenerator())
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}

func woocommerceHandler(w http.ResponseWriter, _ *http.Request) {
	_, err := fmt.Fprint(w, WoocommerceGenerator())
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}

func WoocommerceGenerator() any {
	return nil

}

func shopifyHandler(w http.ResponseWriter, _ *http.Request) {
	_, err := fmt.Fprint(w, shopifyGenerator())
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}

func webhookHandler(w http.ResponseWriter, r *http.Request) {
	_, err := fmt.Fprint(w, "Requested URL IS :"+r.URL.Path)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}

func wixHandler(w http.ResponseWriter, _ *http.Request) {
	_, err := fmt.Fprint(w, WixGenerator())
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}

// AuthHandler Get Requested Access Tokens :: Step 1
func AuthHandler(w http.ResponseWriter, _ *http.Request) {
	_, err := fmt.Fprint(w, getAccessedCode())
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}

// MagentoOrderHandler Get orders from Magento and Store To DB
func MagentoOrderHandler(w http.ResponseWriter, _ *http.Request) {
	_, err := fmt.Fprint(w, MagentoOrderGen())
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
	//Send Requested Data As JSON
	apiOut(w, 200, 1)
}

func AccessTokenHandler(w http.ResponseWriter, r *http.Request) {
	_, err := fmt.Fprint(w, "Requested URL IS :"+r.URL.Path)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}

func RatesAtCheckout(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, err := fmt.Fprintf(w, `{
        "rates": [
            {
                "id": 339,
                "service_name": "Express shipping",
                "service_code": "bobgo_339_4_0",
                "total_price": 700,
                "description": "Default express shipping",
                "currency": "ZAR",
                "min_delivery_date": "2024-05-23",
                "max_delivery_date": "2024-05-24",
                "base_rate": 700,
                "liability_cover": {
                    "declared_value": 0,
                    "price": 0,
                    "provider_liability_cover": false
                },
                "surcharges": [],
                "type": "door",
                "service_level_priority": 1,
                "provider_slug": "sandbox",
                "service_level_code": "LSX"
            },
            {
                "id": 334,
                "service_name": "Standard shipping",
                "service_code": "bobgo_334_34_1",
                "total_price": 107,
                "description": "Default standard shipping",
                "currency": "ZAR",
                "min_delivery_date": "2024-05-24",
                "max_delivery_date": "2024-05-27",
                "base_rate": 106.25,
                "liability_cover": {
                    "declared_value": 0,
                    "price": 0,
                    "provider_liability_cover": false
                },
                "surcharges": [],
                "type": "door",
                "service_level_priority": 2,
                "provider_slug": "sandbox",
                "service_level_code": "ECO"
            }
        ],
        "count": 2
    }`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// Push products as requested from endpoint as JSON
func pushHandler(w http.ResponseWriter, _ *http.Request) {
	_, err := fmt.Fprint(w, pushGenerator(w))

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}
