package main

import (
	"encoding/json"
	"log"
	"time"

	"github.com/nats-io/stan.go"
)

var testOrders = []Order{
	// 1-ый заказ
	{
		OrderUID:    "b563feb7b2b84b6test",
		TrackNumber: "WBILMTESTTRACK",
		Entry:       "WBIL",
		Delivery: Delivery{
			Name:    "Test Testov",
			Phone:   "+9720000000",
			Zip:     "2639809",
			City:    "Kiryat Mozkin",
			Address: "Ploshad Mira 15",
			Region:  "Kraiot",
			Email:   "test@gmail.com",
		},
		Payment: Payment{
			Transaction:  "b563feb7b2b84b6test",
			RequestID:    "",
			Currency:     "USD",
			Provider:     "wbpay",
			Amount:       1817,
			PaymentDt:    1637907727,
			Bank:         "alpha",
			DeliveryCost: 1500,
			GoodsTotal:   317,
			CustomFee:    0,
		},
		Items: []Item{
			{
				ChrtID:      9934930,
				TrackNumber: "WBILMTESTTRACK",
				Price:       453,
				Rid:         "ab4219087a764ae0btest",
				Name:        "Mascaras",
				Sale:        30,
				Size:        "0",
				TotalPrice:  317,
				NmID:        2389212,
				Brand:       "Vivienne Sabo",
				Status:      202,
			},
		},
		Locale:            "en",
		InternalSignature: "",
		CustomerID:        "test",
		DeliveryService:   "meest",
		Shardkey:          "9",
		SmID:              99,
		DateCreated:       time.Now(),
		OofShard:          "1",
	},
	// 2-ой заказ
	{
		OrderUID:    "test_222",
		TrackNumber: "TRACK222",
		Entry:       "WBIL",
		Delivery: Delivery{
			Name:    "Иван Иванов",
			Phone:   "+79123456789",
			Zip:     "123456",
			City:    "Москва",
			Address: "ул. Примерная, д. 10",
			Region:  "Московская область",
			Email:   "ivan@example.com",
		},
		Payment: Payment{
			Transaction:  "test_transaction_222",
			RequestID:    "",
			Currency:     "RUB",
			Provider:     "wbpay",
			Amount:       3655000,
			PaymentDt:    time.Now().Unix(),
			Bank:         "sberbank",
			DeliveryCost: 50000,
			GoodsTotal:   3605000,
			CustomFee:    0,
		},
		Items: []Item{
			{
				ChrtID:      1234567,
				TrackNumber: "TRACK222",
				Price:       4000000,
				Rid:         "cg5219087a146ai2vtest",
				Name:        "Смартфон",
				Sale:        10,
				Size:        "Mi 11",
				TotalPrice:  3600000,
				NmID:        12345,
				Brand:       "Xiaomi",
				Status:      202,
			},
			{
				ChrtID:      1234568,
				TrackNumber: "TRACK222",
				Price:       5000,
				Rid:         "cg5219087a146ai1vtest",
				Name:        "Чехол для смартфона",
				Sale:        0,
				Size:        "Mi 11",
				TotalPrice:  5000,
				NmID:        12346,
				Brand:       "Xiaomi",
				Status:      202,
			},
		},
		Locale:            "ru",
		InternalSignature: "",
		CustomerID:        "test_2",
		DeliveryService:   "meest",
		Shardkey:          "9",
		SmID:              99,
		DateCreated:       time.Now(),
		OofShard:          "1",
	},
	// 3-ий заказ
	{
		OrderUID:    "test_order_333",
		TrackNumber: "TRACK333",
		Entry:       "WBIL",
		Delivery: Delivery{
			Name:    "Петр Петров",
			Phone:   "+79234791490",
			Zip:     "654321",
			City:    "Санкт-Петербург",
			Address: "Невский проспект, д. 25",
			Region:  "Ленинградская область",
			Email:   "petr@example.com",
		},
		Payment: Payment{
			Transaction:  "test_transaction_333",
			RequestID:    "",
			Currency:     "RUB",
			Provider:     "wbpay",
			Amount:       3500000,
			PaymentDt:    time.Now().Unix(),
			Bank:         "tinkoff",
			DeliveryCost: 300000,
			GoodsTotal:   3200000,
			CustomFee:    0,
		},
		Items: []Item{
			{
				ChrtID:      1234569,
				TrackNumber: "TRACK333",
				Price:       3200000,
				Rid:         "ad6249920g223au1vtest",
				Name:        "Ноутбук",
				Sale:        15,
				Size:        "15.6 IdeaPad Slim 3",
				TotalPrice:  2720000,
				NmID:        12347,
				Brand:       "Lenovo",
				Status:      202,
			},
		},
		Locale:            "ru",
		InternalSignature: "",
		CustomerID:        "test_3",
		DeliveryService:   "meest",
		Shardkey:          "9",
		SmID:              99,
		DateCreated:       time.Now(),
		OofShard:          "1",
	},
}

func publishTest() {
	sc, err := stan.Connect("test-cluster", "test-publisher-all", stan.NatsURL("nats://localhost:4222"))
	if err != nil {
		log.Fatal(err)
	}
	defer sc.Close()

	for _, order := range testOrders {
		data, err := json.Marshal(order)
		if err != nil {
			log.Printf("Error marshaling order %s: %v", order.OrderUID, err)
			continue
		}

		err = sc.Publish("orders", data)
		if err != nil {
			log.Printf("Error publishing order %s: %v", order.OrderUID, err)
			continue
		}

		log.Printf("Published test order: %s", order.OrderUID)
		time.Sleep(1 * time.Second)
	}

	log.Println("All test orders published")
}