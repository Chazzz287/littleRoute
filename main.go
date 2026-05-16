package main

import (
	"fmt"
	"net/http"
)

type Router struct {
	routes map[string]http.HandlerFunc
}

func NewRouter() *Router {
	return &Router{
		routes: make(map[string]http.HandlerFunc),
	}
}

func (r *Router) GET(path string, handler http.HandlerFunc) {
	key := "GET: " + path
	fmt.Println("REGISTER:" + key)
	r.routes[key] = handler
}

func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	key := req.Method + ":" + req.URL.Path
	fmt.Println("REQUEST:" + key)
	handler, exists := r.routes[key]
	fmt.Println("EXISTS:", exists)
	if !exists {
		fmt.Println("NOT FOUND")
		http.NotFound(w, req)
		return
	}

	handler(w, req)
}

func main() {
	r := NewRouter()

	r.GET("/hello", func(w http.ResponseWriter, req *http.Request) {
		fmt.Fprintln(w, "hello")
	})
	fmt.Println(r.routes)
	http.ListenAndServe(":8080", r)
}
