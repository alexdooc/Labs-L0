package main

import (
	"log"
	"github.com/nats-io/stan.go"
)

type NATSSubscriber struct {
	clusterID string
	clientID  string
	URL       string
	subject   string
	cache     *Cache
	db        *DB
}

func NewNATSSubscriber(clusterID, clientID, URL, subject string, cache *Cache, db *DB) *NATSSubscriber {
	return &NATSSubscriber{
		clusterID: clusterID,
		clientID:  clientID,
		URL:       URL,
		subject:   subject,
		cache:     cache,
		db:        db,
	}
}

func (ns *NATSSubscriber) Subscribe() error {
	sc, err := stan.Connect(ns.clusterID, ns.clientID, stan.NatsURL(ns.URL))
	if err != nil {
		return err
	}

	_, err = sc.Subscribe(ns.subject, func(msg *stan.Msg) {
		log.Printf("Received message: %s", string(msg.Data))

		order, err := OrderFromJSON(msg.Data)
		if err != nil {
			log.Printf("Error parsing order: %v", err)
			return
		}

		if !order.Validate() {
			log.Printf("Invalid order data")
			return
		}

		// Сохраняем в базу данных
		if err := ns.db.SaveOrder(order); err != nil {
			log.Printf("Error saving order to DB: %v", err)
			return
		}

		// Сохраняем в кэш
		ns.cache.Set(order)
		log.Printf("Order %s processed successfully", order.OrderUID)

	}, stan.DurableName("orders-durable"))

	if err != nil {
		return err
	}

	log.Printf("Subscribed to NATS subject: %s", ns.subject)
	return nil
}