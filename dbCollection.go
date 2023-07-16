/*
 * Copyright (c) 2023.
 */

package main

import "database/sql"

func sortProductData(productsData *sql.Rows) []Product {
	var products []Product
	for productsData.Next() {
		var product Product
		productsData.Scan(&product.Id, &product.Name, &product.Price, &product.Channel, &product.Quantity, &product.Sku, &product.Description)
		//Add The Pointed Data To Payload
		products = append(products, product)
	}
	return products
}
