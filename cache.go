package main

import (
	"sync"
)

type Cache struct {
	mu     sync.RWMutex
	orders map[string]*Order
}

func NewCache() *Cache {
	return &Cache{
		orders: make(map[string]*Order),
	}
}

func (c *Cache) Set(order *Order) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.orders[order.OrderUID] = order
}

func (c *Cache) Get(uid string) (*Order, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	order, exists := c.orders[uid]
	return order, exists
}

func (c *Cache) GetAll() map[string]*Order {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	result := make(map[string]*Order)
	for k, v := range c.orders {
		result[k] = v
	}
	return result
}

func (c *Cache) Restore(orders map[string]*Order) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.orders = orders
}