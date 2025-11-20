package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
)

type CartItem struct {
	PartNumber  int     `json:"part_number"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Weight      float64 `json:"weight"`
	Quantity    int     `json:"quantity"`
}

type Cart struct {
	Items []CartItem `json:"items"`
	mu    sync.Mutex
}

var carts = make(map[string]*Cart)
var cartsMu sync.Mutex

func getCart(sessionID string) *Cart {
	cartsMu.Lock()
	defer cartsMu.Unlock()

	if cart, exists := carts[sessionID]; exists {
		return cart
	}
	cart := &Cart{Items: []CartItem{}}
	carts[sessionID] = cart
	return cart
}

// @desc    Add item to cart
// @route   POST /api/cart/add
func (cfg *apiConfig) handlerCartAdd(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		SessionID  string `json:"session_id"`
		PartNumber int    `json:"part_number"`
		Quantity   int    `json:"quantity"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Couldn't decode parameters", err)
		return
	}

	if params.SessionID == "" {
		respondWithError(w, http.StatusBadRequest, "session_id is required", nil)
		return
	}

	if params.Quantity <= 0 {
		respondWithError(w, http.StatusBadRequest, "Quantity must be greater than 0", nil)
		return
	}

	var part Part
	err = cfg.legacyDB.QueryRow(
		"SELECT number, description, price, weight, pictureURL FROM parts WHERE number = ?",
		params.PartNumber,
	).Scan(&part.Number, &part.Description, &part.Price, &part.Weight, &part.PictureURL)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Part not found", err)
		return
	}

	cart := getCart(params.SessionID)
	cart.mu.Lock()
	defer cart.mu.Unlock()

	currentCartQuantity := 0
	for _, item := range cart.Items {
		if item.PartNumber == params.PartNumber {
			currentCartQuantity = item.Quantity
			break
		}
	}

	var availableQuantity int
	err = cfg.dbConn.QueryRow(
		"SELECT quantity_on_hand FROM inventory WHERE part_number = $1",
		params.PartNumber,
	).Scan(&availableQuantity)
	if err == sql.ErrNoRows {
		availableQuantity = 0
	} else if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't check inventory", err)
		return
	}

	if currentCartQuantity+params.Quantity > availableQuantity {
		respondWithError(w, http.StatusBadRequest,
			fmt.Sprintf("Insufficient quantity. Available: %d, Requested: %d",
				availableQuantity, currentCartQuantity+params.Quantity), nil)
		return
	}

	found := false
	for i, item := range cart.Items {
		if item.PartNumber == params.PartNumber {
			cart.Items[i].Quantity += params.Quantity
			found = true
			break
		}
	}

	if !found {
		cart.Items = append(cart.Items, CartItem{
			PartNumber:  part.Number,
			Description: part.Description,
			Quantity:    params.Quantity,
			Price:       part.Price,
			Weight:      part.Weight,
		})
	}

	respondWithJSON(w, http.StatusOK, cart)
}

// @desc    Get cart contents
// @route   GET /api/cart
func (cfg *apiConfig) handlerCartGet(w http.ResponseWriter, r *http.Request) {
	sessionID := r.URL.Query().Get("session_id")
	if sessionID == "" {
		respondWithError(w, http.StatusBadRequest, "session_id parameter required", nil)
		return
	}

	cart := getCart(sessionID)
	cart.mu.Lock()
	defer cart.mu.Unlock()

	respondWithJSON(w, http.StatusOK, cart)
}

// @desc    Remove item from cart
// @route   DELETE /api/cart/remove
func (cfg *apiConfig) handlerCartRemove(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		SessionID  string `json:"session_id"`
		PartNumber int    `json:"part_number"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Couldn't decode parameters", err)
		return
	}

	if params.SessionID == "" {
		respondWithError(w, http.StatusBadRequest, "session_id is required", nil)
		return
	}

	cart := getCart(params.SessionID)
	cart.mu.Lock()
	defer cart.mu.Unlock()

	found := false
	for i, item := range cart.Items {
		if item.PartNumber == params.PartNumber {
			cart.Items = append(cart.Items[:i], cart.Items[i+1:]...)
			found = true
			break
		}
	}

	if !found {
		respondWithError(w, http.StatusNotFound, "Item not found in cart", nil)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{"cart": cart})
}
