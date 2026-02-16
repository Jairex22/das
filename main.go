package main

import (
    "encoding/json"
    "html/template"
    "log"
    "net/http"
    "os"
    "strconv"
)

type Product struct {
    ID    int     `json:"id"`
    Name  string  `json:"name"`
    Price float64 `json:"price"`
    Image string  `json:"image"`
}

var products []Product
var cart []Product

func loadProducts() {
    file, err := os.ReadFile("data/products.json")
    if err != nil {
        log.Fatal("Error leyendo products.json: ", err)
    }
    err = json.Unmarshal(file, &products)
    if err != nil {
        log.Fatal("Error parseando JSON: ", err)
    }
}

func renderTemplate(w http.ResponseWriter, tmpl string, data interface{}) {
    t, err := template.ParseFiles("templates/layout.html", "templates/"+tmpl+".html")
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    t.ExecuteTemplate(w, "layout", data)
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
    renderTemplate(w, "index", products)
}

func productHandler(w http.ResponseWriter, r *http.Request) {
    idStr := r.URL.Query().Get("id")
    id, _ := strconv.Atoi(idStr)
    var prod Product
    for _, p := range products {
        if p.ID == id {
            prod = p
            break
        }
    }
    renderTemplate(w, "product", prod)
}

func cartHandler(w http.ResponseWriter, r *http.Request) {
    renderTemplate(w, "cart", cart)
}

func addToCartHandler(w http.ResponseWriter, r *http.Request) {
    idStr := r.URL.Query().Get("id")
    id, _ := strconv.Atoi(idStr)
    for _, p := range products {
        if p.ID == id {
            cart = append(cart, p)
            break
        }
    }
    http.Redirect(w, r, "/cart", http.StatusSeeOther)
}

func main() {
    loadProducts()

    fs := http.FileServer(http.Dir("static"))
    http.Handle("/static/", http.StripPrefix("/static/", fs))

    http.HandleFunc("/", indexHandler)
    http.HandleFunc("/product", productHandler)
    http.HandleFunc("/cart", cartHandler)
    http.HandleFunc("/cart/add", addToCartHandler)

    log.Println("Servidor escuchando en http://localhost:8080")
    log.Fatal(http.ListenAndServe(":8080", nil))
}
