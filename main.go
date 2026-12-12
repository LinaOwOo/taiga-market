package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

type Product struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Region      string `json:"region"`
	Price       int    `json:"price"`
	Image       string `json:"image"`
	Unit        string `json:"unit"`
}

var products = []Product{
	{1, "Кедровые орехи", "Собраны вручную в предгорьях Алтая. Чистый вкус тайги — в каждой горсти.", "Орехи", "Алтай", 890, "https://images.unsplash.com/photo-1515543904379-3d757ffee810?auto=format&fit=crop&w=900&q=85", "250 г"},
	{2, "Мёд с таёжного разнотравья", "Ароматный мёд с пасеки у кедрового леса. Небольшой урожай этого лета.", "Мёд", "Томская область", 740, "https://images.unsplash.com/photo-1587049352851-8d4e89133924?auto=format&fit=crop&w=900&q=85", "400 г"},
	{3, "Брусника дикорастущая", "Ягода с северного склона. Заморожена сразу после сбора.", "Ягоды", "Байкал", 520, "https://images.unsplash.com/photo-1596591606975-97ee5cef3a1e?auto=format&fit=crop&w=900&q=85", "500 г"},
	{4, "Чай из иван-чая", "Ферментированный лист, собранный на рассвете. Мягкий травяной аромат.", "Чай", "Алтай", 460, "https://images.unsplash.com/photo-1544787219-7f47ccb76574?auto=format&fit=crop&w=900&q=85", "80 г"},
	{5, "Варенье из кедровой шишки", "Томлёные молодые шишки и немного сахара. Редкий сибирский десерт.", "Заготовки", "Красноярский край", 680, "https://images.unsplash.com/photo-1563805042-7684c019e1cb?auto=format&fit=crop&w=900&q=85", "250 мл"},
	{6, "Грибы белые сушёные", "Боровики из чистого леса, высушенные бережно — без потери аромата.", "Грибы", "Иркутская область", 990, "https://images.unsplash.com/photo-1504545102780-26774c1bb073?auto=format&fit=crop&w=900&q=85", "50 г"},
}
var mu sync.Mutex
var cart = map[int]int{}
var orders []map[string]any

func jsonOut(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}
func main() {
	http.HandleFunc("/api/products", func(w http.ResponseWriter, r *http.Request) {
		q := strings.ToLower(r.URL.Query().Get("q"))
		cat := r.URL.Query().Get("category")
		out := []Product{}
		for _, p := range products {
			if (q == "" || strings.Contains(strings.ToLower(p.Name+p.Description+p.Region), q)) && (cat == "" || cat == "Все" || p.Category == cat) {
				out = append(out, p)
			}
		}
		jsonOut(w, out)
	})
	http.HandleFunc("/api/cart", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		out := []map[string]any{}
		sum := 0
		for id, n := range cart {
			for _, p := range products {
				if id == p.ID {
					out = append(out, map[string]any{"product": p, "quantity": n})
					sum += p.Price * n
				}
			}
		}
		jsonOut(w, map[string]any{"items": out, "total": sum})
	})
	http.HandleFunc("/api/cart/add", func(w http.ResponseWriter, r *http.Request) {
		var x struct {
			ID       int `json:"id"`
			Quantity int `json:"quantity"`
		}
		_ = json.NewDecoder(r.Body).Decode(&x)
		if x.Quantity < 1 {
			x.Quantity = 1
		}
		mu.Lock()
		cart[x.ID] += x.Quantity
		mu.Unlock()
		jsonOut(w, map[string]bool{"ok": true})
	})
	http.HandleFunc("/api/cart/update", func(w http.ResponseWriter, r *http.Request) {
		var x struct {
			ID       int `json:"id"`
			Quantity int `json:"quantity"`
		}
		_ = json.NewDecoder(r.Body).Decode(&x)
		mu.Lock()
		if x.Quantity <= 0 {
			delete(cart, x.ID)
		} else {
			cart[x.ID] = x.Quantity
		}
		mu.Unlock()
		jsonOut(w, map[string]bool{"ok": true})
	})
	http.HandleFunc("/api/orders/checkout", func(w http.ResponseWriter, r *http.Request) {
		var x struct {
			Name    string `json:"name"`
			Email   string `json:"email"`
			Address string `json:"address"`
		}
		_ = json.NewDecoder(r.Body).Decode(&x)
		mu.Lock()
		defer mu.Unlock()
		if len(cart) == 0 {
			http.Error(w, "Корзина пуста", 400)
			return
		}
		sum := 0
		for id, n := range cart {
			for _, p := range products {
				if p.ID == id {
					sum += p.Price * n
				}
			}
		}
		id := len(orders) + 1001
		orders = append(orders, map[string]any{"id": id, "name": x.Name, "email": x.Email, "address": x.Address, "total": sum})
		cart = map[int]int{}
		jsonOut(w, map[string]any{"ok": true, "order_id": id, "total": sum})
	})
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, "static/index.html") })
	port := strings.TrimSpace(strings.TrimPrefix(strconv.Itoa(8080), "0"))
	if port == "" {
		port = "8080"
	}
	log.Printf("TaigaMarket на http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
