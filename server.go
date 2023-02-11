package main

import (
	"fmt"
	_ "github.com/gorilla/websocket"
	"net/http"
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

func searchHandler(w http.ResponseWriter, r *http.Request) {
	_, err := fmt.Fprint(w, searchResponse())
	apiOut(w)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}

func apiHandler(w http.ResponseWriter, r *http.Request) {
	_, err := fmt.Fprint(w, apiResponse())
	//Send Requested Data As JSON
	apiOut(w)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}

func productsHandler(w http.ResponseWriter, r *http.Request) {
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
func imageHandler(w http.ResponseWriter, r *http.Request) {
	_, err := fmt.Fprint(w, GeneratorResponse("A product image"))
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}

func EcwidHandler(w http.ResponseWriter, r *http.Request) {
	_, err := fmt.Fprint(w, EcwidGenerator())
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}

func magentoHandler(w http.ResponseWriter, r *http.Request) {
	_, err := fmt.Fprint(w, MagentoGenerator())
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}

func woocommerceHandler(w http.ResponseWriter, r *http.Request) {
	_, err := fmt.Fprint(w, WoocommerceGenerator())
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}

//func listenerHandler(w http.ResponseWriter, r *http.Request) {
//	_, err := fmt.Fprint(w, ListenerGenerator())
//	if err != nil {
//		w.WriteHeader(http.StatusInternalServerError)
//	}
//}

//func ListenerGenerator() any {
//	http.HandleFunc("/echo", func(w http.ResponseWriter, r *http.Request) {
//		conn, _ := upgrader.Upgrade(w, r, nil) // error ignored for sake of simplicity
//
//		for {
//			// Read message from browser
//			msgType, msg, err := conn.ReadMessage()
//			if err != nil {
//				return
//			}
//
//			// Print the message to the console
//			fmt.Printf("%s sent: %s\n", conn.RemoteAddr(), string(msg))
//
//			// Write message back to browser
//			if err = conn.WriteMessage(msgType, msg); err != nil {
//				return
//			}
//		}
//	})
//	http.HandleFunc("/echo", func(w http.ResponseWriter, r *http.Request) {
//		conn, _ := upgrader.Upgrade(w, r, nil) // error ignored for sake of simplicity
//
//		for {
//			// Read message from browser
//			msgType, msg, err := conn.ReadMessage()
//			if err != nil {
//				return
//			}
//
//			// Print the message to the console
//			fmt.Printf("%s sent: %s\n", conn.RemoteAddr(), string(msg))
//
//			// Write message back to browser
//			if err = conn.WriteMessage(msgType, msg); err != nil {
//				return
//			}
//		}
//	})
//
//	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
//		http.ServeFile(w, r, "websockets.html")
//	})
//
//	return nil
//}

func WoocommerceGenerator() any {
	return nil

}

func shopifyHandler(w http.ResponseWriter, r *http.Request) {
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

func wixHandler(w http.ResponseWriter, r *http.Request) {
	_, err := fmt.Fprint(w, WixGenerator())
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}

// AuthHandler Get Requested Access Tokens :: Step 1
func AuthHandler(w http.ResponseWriter, r *http.Request) {
	_, err := fmt.Fprint(w, getAccessedCode())
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}

// MagentoOrderHandler Get orders from Magento and Store To DB
func MagentoOrderHandler(w http.ResponseWriter, r *http.Request) {
	_, err := fmt.Fprint(w, MagentoOrderGen())
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}

func AccessTokenHandler(w http.ResponseWriter, r *http.Request) {
	_, err := fmt.Fprint(w, "Requested URL IS :"+r.URL.Path)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}

// Push products as requested from endpoint as JSON
func pushHandler(w http.ResponseWriter, r *http.Request) {
	_, err := fmt.Fprint(w, pushGenerator(w))

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}
