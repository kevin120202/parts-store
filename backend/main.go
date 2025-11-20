package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
	"github.com/kevin120202/csci467-project/internal/database"
	_ "github.com/lib/pq"
)

type apiConfig struct {
	db       *database.Queries
	dbConn   *sql.DB
	legacyDB *sql.DB
}

func main() {
	const port = "5050"

	godotenv.Load()
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		log.Fatal("DB_URL must be set")
	}

	dbConn, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("Error opening database: %s", err)
	}
	dbQueries := database.New(dbConn)

	legacyDB, err := sql.Open("mysql", "student:student@tcp(blitz.cs.niu.edu:3306)/csci467?tls=skip-verify")
	if err != nil {
		log.Fatalf("Error opening legacy database: %s", err)
	}

	// Test the connection
	if err := legacyDB.Ping(); err != nil {
		log.Fatalf("Error pinging legacy database: %s", err)
	}

	apiCfg := apiConfig{
		db:       dbQueries,
		dbConn:   dbConn,
		legacyDB: legacyDB,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/healthz", handlerReadiness)
	mux.HandleFunc("GET /api/products", apiCfg.handlerProductsGet)
	mux.HandleFunc("POST /api/users", apiCfg.handlerUsersCreate)

	// Cart endpoints
	mux.HandleFunc("POST /api/cart/add", apiCfg.handlerCartAdd)
	mux.HandleFunc("GET /api/cart", apiCfg.handlerCartGet)
	mux.HandleFunc("DELETE /api/cart/remove", apiCfg.handlerCartRemove)

	// Orders endpoints
	mux.HandleFunc("POST /api/orders", apiCfg.handlerOrdersCreate)

	// Warehouse endpoints
	mux.HandleFunc("GET /api/warehouse/orders", apiCfg.handlerWarehouseOrdersGet)
	mux.HandleFunc("GET /api/warehouse/packing-list", apiCfg.handlerWarehousePackingListGet)
	mux.HandleFunc("POST /api/warehouse/fulfill", apiCfg.handlerWarehouseOrderFulfill)
	mux.HandleFunc("POST /api/warehouse/receive", apiCfg.handlerWarehouseInventoryReceive)

	// Admin endpoints
	mux.HandleFunc("GET /api/admin/shipping-charges", apiCfg.handlerAdminShippingChargesGet)
	mux.HandleFunc("POST /api/admin/shipping-charges", apiCfg.handlerAdminShippingChargesCreate)
	mux.HandleFunc("DELETE /api/admin/shipping-charges", apiCfg.handlerAdminShippingChargesDelete)
	mux.HandleFunc("GET /api/admin/orders", apiCfg.handlerAdminOrdersGet)
	mux.HandleFunc("GET /api/admin/orders/{id}", apiCfg.handlerAdminOrderDetailGet)

	handler := corsMiddleware(mux)

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: handler,
	}

	log.Printf("Serving on port: %s\n", port)
	log.Fatal(srv.ListenAndServe())
}

// @desc    Health check endpoint
// @route   GET /api/healthz
func handlerReadiness(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(http.StatusText(http.StatusOK)))
}
