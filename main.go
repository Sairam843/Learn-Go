package main

import (
	"learn_GO/internal"
	"learn_GO/logger"
	"learn_GO/repo"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/handlers"
	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	"go.uber.org/zap"
)

func main() {
	err := godotenv.Load()

	if err != nil {
		log.Fatal("Error loading .env file")
	}

	logger.InitLogger()
	defer logger.Log.Sync()

	logger.Log.Info("Running the app", zap.String("mode", os.Getenv("APP_ENV")))

	repo.InitDB()

	r := mux.NewRouter()

	r.HandleFunc("/register", internal.AddUser).Methods("POST")

	r.Handle("/get_products", internal.Protect(internal.GetProducts)).Methods("POST")

	r.Handle("/add_products", internal.Protect(internal.AddProducts)).Methods("POST")

	r.Handle("/add_order", internal.Protect(internal.Addorder)).Methods("POST")

	r.HandleFunc("/get_order", internal.GetOrder)

	r.HandleFunc("/ws", internal.Socket).Methods("GET")

	crosObj := handlers.CORS(
		handlers.AllowedHeaders([]string{"Content-Type", "Authorization"}),
		handlers.AllowedOrigins([]string{"*"}),
		handlers.AllowedMethods([]string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}),
	)

	finalHandler := crosObj(r)

	server := &http.Server{
		Addr:         ":8080",
		Handler:      finalHandler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	if err := server.ListenAndServe(); err != nil {
		log.Fatal("server", err)
	}

	// http.HandleFunc("/register", internal.AddUser)

	// http.HandleFunc("/login", internal.LoginHanddler)

	// http.Handle("/get_products", internal.Protect(internal.GetProducts))

	// http.Handle("/add_products", internal.Protect(internal.AddProducts))

	// http.Handle("/add_order", internal.Protect(internal.Addorder))
	// http.HandleFunc("/get_order", internal.GetOrder)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("🔥 Go API with PostgreSQL is running!"))
	})

	log.Fatal(http.ListenAndServe(":8080", nil))
}
