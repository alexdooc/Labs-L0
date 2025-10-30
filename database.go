package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"time"
	_ "github.com/lib/pq"
)

type DB struct {
	conn *sql.DB
}

func NewDB(connStr string) (*DB, error) {
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}

	if err = db.Ping(); err != nil {
		return nil, err
	}

	return &DB{conn: db}, nil
}

func (db *DB) Init() error {
	_, err := db.conn.Exec(`
		CREATE TABLE IF NOT EXISTS orders (
			order_uid VARCHAR(255) PRIMARY KEY,
			track_number VARCHAR(255),
			entry VARCHAR(255),
			locale VARCHAR(10),
			internal_signature VARCHAR(255),
			customer_id VARCHAR(255),
			delivery_service VARCHAR(255),
			shardkey VARCHAR(10),
			sm_id INTEGER,
			date_created TIMESTAMP,
			oof_shard VARCHAR(10),
			delivery JSONB,
			payment JSONB,
			items JSONB
		)
	`)
	return err
}

func (db *DB) SaveOrder(order *Order) error {
	deliveryJSON, _ := json.Marshal(order.Delivery)
	paymentJSON, _ := json.Marshal(order.Payment)
	itemsJSON, _ := json.Marshal(order.Items)

	_, err := db.conn.Exec(`
		INSERT INTO orders (
			order_uid, track_number, entry, locale, internal_signature,
			customer_id, delivery_service, shardkey, sm_id, date_created,
			oof_shard, delivery, payment, items
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
		ON CONFLICT (order_uid) DO UPDATE SET
			track_number = EXCLUDED.track_number,
			entry = EXCLUDED.entry,
			delivery = EXCLUDED.delivery,
			payment = EXCLUDED.payment,
			items = EXCLUDED.items
	`,
		order.OrderUID, order.TrackNumber, order.Entry, order.Locale,
		order.InternalSignature, order.CustomerID, order.DeliveryService,
		order.Shardkey, order.SmID, order.DateCreated, order.OofShard,
		deliveryJSON, paymentJSON, itemsJSON,
	)

	return err
}

func (db *DB) LoadAllOrders() (map[string]*Order, error) {
	rows, err := db.conn.Query(`
		SELECT order_uid, track_number, entry, locale, internal_signature,
			customer_id, delivery_service, shardkey, sm_id, date_created,
			oof_shard, delivery, payment, items
		FROM orders
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orders := make(map[string]*Order)
	for rows.Next() {
		var order Order
		var deliveryJSON, paymentJSON, itemsJSON []byte
		var dateCreated time.Time

		err := rows.Scan(
			&order.OrderUID, &order.TrackNumber, &order.Entry, &order.Locale,
			&order.InternalSignature, &order.CustomerID, &order.DeliveryService,
			&order.Shardkey, &order.SmID, &dateCreated, &order.OofShard,
			&deliveryJSON, &paymentJSON, &itemsJSON,
		)
		if err != nil {
			log.Printf("Error scanning order: %v", err)
			continue
		}

		order.DateCreated = dateCreated
		json.Unmarshal(deliveryJSON, &order.Delivery)
		json.Unmarshal(paymentJSON, &order.Payment)
		json.Unmarshal(itemsJSON, &order.Items)

		orders[order.OrderUID] = &order
	}

	return orders, nil
}

func (db *DB) Close() error {
	return db.conn.Close()
}