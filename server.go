package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"time"
)

type Server struct {
	cache     *Cache
	templates *template.Template
}

func NewServer(cache *Cache) *Server {
	// Карта функций для шаблонов
	funcMap := template.FuncMap{
		"formatMoney": func(amount int, currency string) string {
			value := float64(amount) / 100.0
			
			switch currency {
			case "RUB", "rub":
				return fmt.Sprintf("%.2f ₽", value)
			case "USD", "usd":
				return fmt.Sprintf("$%.2f", value)
			default:
				return fmt.Sprintf("%.2f %s", value, currency)
			}
		},
		"formatTime": func(t time.Time) string {
			return t.Format("2006-01-02 15:04:05")
		},
		"now": time.Now,
	}

	// HTML шаблоны с функциями
	templates := template.Must(template.New("").Funcs(funcMap).ParseFiles(
		"static/templates/index.html",
		"static/templates/cache.html",
		"static/templates/orders.html",
	))

	return &Server{
		cache:     cache,
		templates: templates,
	}
}

func (s *Server) Start(addr string) error {
	// Статические файлы
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))
	
	// API маршруты
	http.HandleFunc("/", s.handleIndex)
	http.HandleFunc("/order", s.handleGetOrder)
	http.HandleFunc("/api/order", s.handleGetOrderJSON)
	http.HandleFunc("/cache", s.handleCacheInfo)
	http.HandleFunc("/api/cache", s.handleCacheInfoJSON)
	http.HandleFunc("/orders", s.handleAllOrders)
	
	log.Printf("Starting HTTP server on %s", addr)
	return http.ListenAndServe(addr, nil)
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	data := map[string]interface{}{
		"Title": "Система управления заказами",
	}
	s.renderTemplate(w, "index.html", data)
}

func (s *Server) handleCacheInfo(w http.ResponseWriter, r *http.Request) {
	orders := s.cache.GetAll()
	data := map[string]interface{}{
		"Title":       "Статистика кэша",
		"TotalOrders": len(orders),
		"Orders":      orders,
		"Timestamp":   time.Now().Format("15:04:05"),
	}
	s.renderTemplate(w, "cache.html", data)
}

func (s *Server) handleAllOrders(w http.ResponseWriter, r *http.Request) {
	orders := s.cache.GetAll()
	data := map[string]interface{}{
		"Title":  "Все заказы",
		"Orders": orders,
	}
	s.renderTemplate(w, "orders.html", data)
}

func (s *Server) handleGetOrder(w http.ResponseWriter, r *http.Request) {
	orderID := r.URL.Query().Get("uid")
	if orderID == "" {
		http.Error(w, "Требуется ID заказа", http.StatusBadRequest)
		return
	}

	order, exists := s.cache.Get(orderID)
	if !exists {
		w.WriteHeader(http.StatusNotFound)
		data := map[string]interface{}{
			"Title":   "Заказ не найден",
			"OrderID": orderID,
		}
		
		// Временный шаблон для ошибки
		errorHTML := `
		<!DOCTYPE html>
		<html>
		<head>
			<title>Заказ не найден</title>
			<link rel="stylesheet" href="/static/css/style.css">
		</head>
		<body>
			<div class="container">
				<div class="header">
					<h1>Заказ не найден</h1>
				</div>
				<div class="search-section">
					<div style="text-align: center; padding: 40px;">
						<h2>Заказ "{{.OrderID}}" не найден</h2>
						<p>Заказ который вы ищете не существует в кэше.</p>
						<a href="/" class="search-btn" style="display: inline-block; margin-top: 20px;">
							Поиск другого заказа
						</a>
					</div>
				</div>
			</div>
		</body>
		</html>`
		
		tmpl := template.Must(template.New("error").Parse(errorHTML))
		tmpl.Execute(w, data)
		return
	}

	// Показать страницу заказа
	data := map[string]interface{}{
		"Title": "Заказ " + orderID,
		"Order": order,
	}
	
	// Временный шаблон для заказа
	orderHTML := `
	<!DOCTYPE html>
	<html>
	<head>
		<title>Заказ {{.Order.OrderUID}}</title>
		<link rel="stylesheet" href="/static/css/style.css">
	</head>
	<body>
		<div class="container">
			<div class="header">
				<h1>Детали заказа</h1>
			</div>
			<a href="/" class="back-btn">← Назад к поиску</a>
			<div id="orderResult">
				<!-- JS -->
			</div>
		</div>
		<script src="/static/js/app.js"></script>
		<script>
			document.addEventListener('DOMContentLoaded', function() {
				const order = {{.OrderJSON}};
				document.getElementById('orderResult').innerHTML = renderOrder(order);
			});
		</script>
	</body>
	</html>`
	
	orderJSON, _ := json.Marshal(order)
	data["OrderJSON"] = template.JS(string(orderJSON))
	
	tmpl := template.Must(template.New("order").Parse(orderHTML))
	tmpl.Execute(w, data)
}

func (s *Server) handleGetOrderJSON(w http.ResponseWriter, r *http.Request) {
	orderID := r.URL.Query().Get("uid")
	if orderID == "" {
		http.Error(w, `{"error": "Требуется ID заказа"}`, http.StatusBadRequest)
		return
	}

	order, exists := s.cache.Get(orderID)
	if !exists {
		http.Error(w, `{"error": "Заказ не найден"}`, http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(order)
}

func (s *Server) handleCacheInfoJSON(w http.ResponseWriter, r *http.Request) {
	orders := s.cache.GetAll()
	info := map[string]interface{}{
		"total_orders": len(orders),
		"order_ids":    getOrderIDs(orders),
		"timestamp":    time.Now().Format(time.RFC3339),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(info)
}

func (s *Server) renderTemplate(w http.ResponseWriter, tmpl string, data interface{}) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	err := s.templates.ExecuteTemplate(w, tmpl, data)
	if err != nil {
		log.Printf("Template error: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

// Вспомогательная функция для получения списка идентификаторов заказов
func getOrderIDs(orders map[string]*Order) []string {
	ids := make([]string, 0, len(orders))
	for id := range orders {
		ids = append(ids, id)
	}
	return ids
}