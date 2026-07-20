package main

import (
	"html/template"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/handlers"
	"github.com/gorilla/mux"
)

func main() {
	StartServer()
}

func StartServer() {
	router := buildRouter()
	port := getenv("PORT", "9999")
	server := &http.Server{
		Addr:         ":" + port,
		Handler:      router,
		ReadTimeout:  40 * time.Second,
		WriteTimeout: 300 * time.Second,
	}
	log.Printf("counter mini web server listening at port %v", server.Addr)
	err := server.ListenAndServe()
	if err != nil {
		log.Println("Unexpected error initializing counter mini web server: ", err)
	}

	// TODO (for greater good) : Perhaps we are now in condition to add https://github.com/gorilla/mux#graceful-shutdown
}

func getenv(key, fallback string) string {
	value := os.Getenv(key)
	if len(value) == 0 {
		return fallback
	}
	return value
}

func buildRouter() *mux.Router {
	router := mux.NewRouter()
	router.NotFoundHandler = http.HandlerFunc(NoMatchingHandler)

	assetsFileServer := http.FileServer(http.Dir("./"))
	assetsRouter := router.PathPrefix("/assets").Subrouter()
	assetsRouter.PathPrefix("/").Handler(assetsFileServer)

	rootRouter := router.PathPrefix("/").Subrouter()
	rootRouter.Use(AccessLogMiddleware)

	rootGet := BuildSetHandleFunc(rootRouter, "GET")
	rootGet("/", serveRoot)
	rootGet("/sw.js", serveServiceWorker)
	rootGet("/healthcheck", Healthcheck)
	rootGet("/version", Version)
	return router
}

func serveServiceWorker(response http.ResponseWriter, request *http.Request) {
	response.Header().Set("Content-Type", "application/javascript")
	response.Header().Set("Cache-Control", "no-cache")
	http.ServeFile(response, request, "./assets/sw.js")
}

type setHandlerFunc func(path string, f http.HandlerFunc)

// Creates a function for register a handler for a path for the given router and http methods
func BuildSetHandleFunc(router *mux.Router, methods ...string) setHandlerFunc {
	return func(path string, f http.HandlerFunc) {
		router.HandleFunc(path, f).Methods(methods...)
	}
}

func NoMatchingHandler(response http.ResponseWriter, request *http.Request) {
	if request.URL.Path != "/favicon.ico" { // don't log this
		log.Println("No maching route for " + request.URL.Path)
	}
	response.WriteHeader(http.StatusNotFound)
}

// Adds a logging handler for logging each request's in Apache Common Log Format (CLF).
// With this middleware we ensure that each requests will be, at least, logged once.
func AccessLogMiddleware(h http.Handler) http.Handler {
	loggingHandler := handlers.LoggingHandler(os.Stdout, h)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		loggingHandler.ServeHTTP(w, r)
	})
}

func serveRoot(response http.ResponseWriter, request *http.Request) {
	t, err := template.ParseFiles("./assets/index.html")
	if err != nil {
		log.Printf("Error while parsing template : %v", err)
		response.WriteHeader(http.StatusInternalServerError)
		return
	}
	t.Execute(response, nil)
}

func Healthcheck(response http.ResponseWriter, request *http.Request) {
	response.WriteHeader(http.StatusOK)
}

const ServerVersion = "1.0.0"

func Version(response http.ResponseWriter, request *http.Request) {
	/*response.Header().Set("Access-Control-Allow-Origin", "*")
	response.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")*/
	response.Write([]byte(ServerVersion))
	response.WriteHeader(http.StatusOK)
}
