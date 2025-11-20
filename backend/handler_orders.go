package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kevin120202/csci467-project/internal/database"
)

type CreditCardRequest struct {
	Vendor string `json:"vendor"`
	Trans  string `json:"trans"`
	CC     string `json:"cc"`
	Name   string `json:"name"`
	Exp    string `json:"exp"`
	Amount string `json:"amount"`
}

type CreditCardResponse struct {
	Vendor        string `json:"vendor"`
	Trans         string `json:"trans"`
	CC            string `json:"cc"`
	Name          string `json:"name"`
	Exp           string `json:"exp"`
	Amount        string `json:"amount"`
	Brand         string `json:"brand"`
	Authorization string `json:"authorization"`
	TimeStamp     int64  `json:"timeStamp"`
	ID            string `json:"_id"`
}

func authorizeCreditCard(cardNumber, expiry, cardHolderName string, amount float64) (string, error) {
	vendorID := "VE001-99"
	transactionID := fmt.Sprintf("%s-%d", uuid.New().String()[:8], time.Now().Unix())

	amountStr := fmt.Sprintf("%.2f", amount)

	reqData := CreditCardRequest{
		Vendor: vendorID,
		Trans:  transactionID,
		CC:     cardNumber,
		Name:   cardHolderName,
		Exp:    expiry,
		Amount: amountStr,
	}

	jsonData, err := json.Marshal(reqData)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequest("POST", "http://blitz.cs.niu.edu/CreditCard/", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	responseStr := strings.TrimSpace(string(body))

	if strings.HasPrefix(responseStr, "Error") {
		return "", fmt.Errorf("credit card authorization failed: %s", responseStr)
	}

	var creditCardResp CreditCardResponse
	err = json.Unmarshal(body, &creditCardResp)
	if err != nil {
		var respMap map[string]interface{}
		if json.Unmarshal(body, &respMap) == nil {
			if auth, ok := respMap["authorization"].(string); ok && auth != "" {
				return auth, nil
			}
			if auth, ok := respMap["Authorization"].(string); ok && auth != "" {
				return auth, nil
			}
		}
		return "", fmt.Errorf("failed to parse credit card response: %w. Response: %s", err, responseStr)
	}

	if creditCardResp.Authorization == "" {
		return "", fmt.Errorf("authorization number not found in response")
	}

	return creditCardResp.Authorization, nil
}

// Calculate shipping based on weight from database
func (cfg *apiConfig) calculateShipping(weight float64) (float64, error) {
	var charge float64
	err := cfg.dbConn.QueryRow(
		`SELECT charge FROM shipping_charges 
		WHERE $1 >= min_weight AND $1 < max_weight 
		ORDER BY min_weight ASC 
		LIMIT 1`,
		weight,
	).Scan(&charge)

	if err == sql.ErrNoRows {
		return 7.99, nil
	} else if err != nil {
		return 0, err
	}

	return charge, nil
}

type CheckoutRequest struct {
	SessionID        string `json:"session_id"`
	CustomerName     string `json:"customer_name"`
	CustomerEmail    string `json:"customer_email"`
	MailingAddress   string `json:"mailing_address"`
	CreditCardNumber string `json:"credit_card_number"`
	CreditCardExpiry string `json:"credit_card_expiry"`
}

// @desc    Create a new order and authorize credit card
// @route   POST /api/orders
func (cfg *apiConfig) handlerOrdersCreate(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	var checkoutReq CheckoutRequest
	err := decoder.Decode(&checkoutReq)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Couldn't decode parameters", err)
		return
	}

	if checkoutReq.SessionID == "" {
		respondWithError(w, http.StatusBadRequest, "session_id is required", nil)
		return
	}
	if checkoutReq.CustomerName == "" || checkoutReq.CustomerEmail == "" || checkoutReq.MailingAddress == "" {
		respondWithError(w, http.StatusBadRequest, "Customer information is required", nil)
		return
	}
	if checkoutReq.CreditCardNumber == "" || checkoutReq.CreditCardExpiry == "" {
		respondWithError(w, http.StatusBadRequest, "Credit card information is required", nil)
		return
	}

	checkoutReq.CreditCardNumber = strings.ReplaceAll(checkoutReq.CreditCardNumber, " ", "")
	checkoutReq.CreditCardNumber = strings.ReplaceAll(checkoutReq.CreditCardNumber, "-", "")

	cart := getCart(checkoutReq.SessionID)
	cart.mu.Lock()
	defer cart.mu.Unlock()

	if len(cart.Items) == 0 {
		respondWithError(w, http.StatusBadRequest, "Cart is empty", nil)
		return
	}

	var totalWeight float64
	var totalPrice float64
	for _, item := range cart.Items {
		totalWeight += item.Weight * float64(item.Quantity)
		totalPrice += item.Price * float64(item.Quantity)
	}

	shippingHandling, err := cfg.calculateShipping(totalWeight)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't calculate shipping", err)
		return
	}
	finalTotal := totalPrice + shippingHandling

	authNumber, err := authorizeCreditCard(
		checkoutReq.CreditCardNumber,
		checkoutReq.CreditCardExpiry,
		checkoutReq.CustomerName,
		finalTotal,
	)
	if err != nil {
		respondWithError(w, http.StatusPaymentRequired, err.Error(), err)
		return
	}

	orderResult, err := cfg.db.CreateOrder(r.Context(), database.CreateOrderParams{
		Status:              "authorized",
		TotalPrice:          fmt.Sprintf("%.2f", totalPrice),
		ShippingHandling:    fmt.Sprintf("%.2f", shippingHandling),
		CustomerName:        checkoutReq.CustomerName,
		CustomerEmail:       checkoutReq.CustomerEmail,
		MailingAddress:      checkoutReq.MailingAddress,
		CreditCardNumber:    checkoutReq.CreditCardNumber,
		CreditCardExpiry:    checkoutReq.CreditCardExpiry,
		AuthorizationNumber: sql.NullString{String: authNumber, Valid: true},
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't create order", err)
		return
	}

	for _, item := range cart.Items {
		err = cfg.db.CreateOrderItem(r.Context(), database.CreateOrderItemParams{
			OrderID:      orderResult.ID,
			PartNumber:   int32(item.PartNumber),
			Quantity:     int32(item.Quantity),
			PricePerUnit: fmt.Sprintf("%.2f", item.Price),
		})
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Couldn't create order item", err)
			return
		}
	}

	cart.Items = []CartItem{}

	type response struct {
		OrderID       string  `json:"order_id"`
		Amount        float64 `json:"amount"`
		Auth          string  `json:"auth"`
		CustomerName  string  `json:"customer_name"`
		CustomerEmail string  `json:"customer_email"`
	}

	respondWithJSON(w, http.StatusCreated, response{
		OrderID:       orderResult.ID.String(),
		Amount:        finalTotal,
		Auth:          authNumber,
		CustomerName:  checkoutReq.CustomerName,
		CustomerEmail: checkoutReq.CustomerEmail,
	})
}
