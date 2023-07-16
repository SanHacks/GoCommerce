/*
 * Copyright (c) 2023.
 */

package main

import "database/sql"

// GetProductsSelection gets all the products from the database
func GetProductsSelection() (*sql.DB, *sql.Rows) {
	db, _ := startDB()

	productsData, _ := db.Query("SELECT id, name, price, channel, quantity, sku, description FROM products limit 20")
	//Display all the products in the database to .html page for inventory management
	return db, productsData
}

// GetOrdersSelection gets all the orders from the database
func GetOrdersSelection() (*sql.DB, *sql.Rows) {
	db, _ := startDB()
	ordersData, _ := db.Query("SELECT id, increment_id, state, status, coupon_code, protect_code, shipping_description, is_virtual, store_id, customer_id, base_discount_amount, base_discount_canceled, base_discount_invoiced, base_discount_refunded, base_grand_total, base_discount_tax_compensation_amount, base_discount_tax_compensation_invoiced, base_discount_tax_compensation_refunded, base_shipping_amount, base_shipping_canceled, base_shipping_discount_amount, base_shipping_discount_tax_compensation_amnt, base_shipping_incl_tax, base_shipping_invoiced, base_shipping_refunded, base_shipping_tax_amount, base_shipping_tax_refunded, base_subtotal, base_subtotal_canceled, base_subtotal_incl_tax, base_subtotal_invoiced, base_subtotal_refunded, base_tax_amount, shipping_methods, base_tax_canceled, base_tax_invoiced FROM orders")
	//Display all the orders in the database to .html page for inventory management
	return db, ordersData
}
