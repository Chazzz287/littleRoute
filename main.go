package main

import (
	"fmt"
	"net/http"
)

type Router struct {
	routes map[string]map[string]http.HandlerFunc
}

func NewRouter() *Router {
	return &Router{
		routes: make(map[string]map[string]http.HandlerFunc),
	}
}

func (r *Router) GET(path string, handler http.HandlerFunc) {
	fmt.Println("REGISTER: " + "GET:" + path)
	if r.routes["GET"] == nil {
		r.routes["GET"] = make(map[string]http.HandlerFunc)
	}
	r.routes["GET"][path] = handler
}

func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	key := req.Method + ":" + req.URL.Path
	fmt.Println("REQUEST:", key)
	methodRoutes := r.routes[req.Method]
	if methodRoutes == nil {
		fmt.Println("NOT FOUND")
		http.NotFound(w, req)
		return
	}

	handler, exists := methodRoutes[req.URL.Path]
	fmt.Println("EXISTS:", exists)
	if !exists {
		fmt.Println("NOT FOUND")
		http.NotFound(w, req)
		return
	}

	handler(w, req)
}

func (r *Router) Run(address string) {
	fmt.Println("ROUTE RUN")
	http.ListenAndServe(address, r)
}

func main() {
	r := NewRouter()

	r.GET("/hello", func(w http.ResponseWriter, req *http.Request) {
		fmt.Fprintln(w, "hello")
	})

	r.GET("/", func(w http.ResponseWriter, req *http.Request) {
		fmt.Fprintln(w, "main page")
	})

	fmt.Println(r.routes)
	r.Run(":8080")
}
