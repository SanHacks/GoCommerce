/*
 * Copyright (c) 2023.
 */
package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	_ "github.com/go-sql-driver/mysql"
	"github.com/streadway/amqp"
	"log"
	"time"
)

// PushToRabbitQueue represents the structure of a product
func PushToRabbitQueue() {
	log.Println("Starting up rabbit MQ queue process")
	// Connect to the MySQL database
	db, err := startDB()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Connect to RabbitMQ
	conn, err := amqp.Dial("amqp://guest:guest@localhost:5672/")
	if err != nil {
		log.Fatal(err)
	}
	defer func(conn *amqp.Connection) {
		err := conn.Close()
		if err != nil {
			log.Println(err)
		}
	}(conn)

	// Create a channel
	ch, err := conn.Channel()
	if err != nil {
		log.Fatal(err)
	}
	defer func(ch *amqp.Channel) {
		err := ch.Close()
		if err != nil {
			log.Println(err)
		}
	}(ch)

	// Ensure the RabbitMQ queue exists
	queueName := "gundo_product_queue"
	_, err = ch.QueueDeclare(
		queueName, // queue name
		true,      // durable
		false,     // delete when unused
		false,     // exclusive
		false,     // no-wait
		nil,       // arguments
	)
	if err != nil {
		log.Fatal(err)
	}

	// Fetch products from the database
	products, err := getProductsFromDB(db)
	if err != nil {
		log.Fatal(err)
	}

	// Publish each product to RabbitMQ
	for _, product := range products {
		err := publishProductToQueue(ch, queueName, product)
		if err != nil {
			log.Fatal(err)
		}
	}
}

// getProductsFromDB retrieves products from the database
func getProductsFromDB(db *sql.DB) ([]Product, error) {
	rows, err := db.Query("SELECT id, name, price FROM products")
	if err != nil {
		return nil, err
	}
	defer func(rows *sql.Rows) {
		err := rows.Close()
		if err != nil {
			log.Println(err)
		}
	}(rows)

	var products []Product
	for rows.Next() {
		var product Product
		err := rows.Scan(&product.Sku, &product.Name, &product.Price)
		if err != nil {
			return nil, err
		}
		products = append(products, product)
	}

	return products, nil
}

// publishProductToQueue publishes a product to the RabbitMQ queue
func publishProductToQueue(ch *amqp.Channel, queueName string, product Product) error {
	body, err := json.Marshal(product)
	if err != nil {
		return err
	}

	err = ch.Publish(
		"",        // exchange
		queueName, // routing key
		false,     // mandatory
		true,      // immediate
		amqp.Publishing{
			DeliveryMode: amqp.Persistent,
			ContentType:  "application/json",
			Body:         body,
			Timestamp:    time.Now(),
		})
	if err != nil {
		return err
	}

	fmt.Printf("Product %s sent to RabbitMQ\n", product.Name)
	return nil
}
