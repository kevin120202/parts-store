package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
)

type ShippingCharge struct {
	ID        string    `json:"id"`
	MinWeight float64   `json:"min_weight"`
	MaxWeight float64   `json:"max_weight"`
	Charge    float64   `json:"charge"`
	CreatedAt time.Time `json:"created_at"`
}

type AdminOrder struct {
	ID                  string    `json:"id"`
	CreatedAt           time.Time `json:"created_at"`
	Status              string    `json:"status"`
	TotalPrice          float64   `json:"total_price"`
	ShippingHandling    float64   `json:"shipping_handling"`
	CustomerName        string    `json:"customer_name"`
	CustomerEmail       string    `json:"customer_email"`
	MailingAddress      string    `json:"mailing_address"`
	AuthorizationNumber string    `json:"authorization_number"`
}

type OrderDetail struct {
	Order AdminOrder        `json:"order"`
	Items []OrderItemDetail `json:"items"`
}

// @desc    Get all shipping charges (weight brackets)
// @route   GET /api/admin/shipping-charges
func (cfg *apiConfig) handlerAdminShippingChargesGet(w http.ResponseWriter, r *http.Request) {
	rows, err := cfg.dbConn.Query(
		"SELECT id, min_weight, max_weight, charge, created_at FROM shipping_charges ORDER BY min_weight ASC",
	)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't fetch shipping charges", err)
		return
	}
	defer rows.Close()

	var charges []ShippingCharge
	for rows.Next() {
		var charge ShippingCharge
		var id uuid.UUID
		err := rows.Scan(&id, &charge.MinWeight, &charge.MaxWeight, &charge.Charge, &charge.CreatedAt)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Couldn't scan shipping charge", err)
			return
		}
		charge.ID = id.String()
		charges = append(charges, charge)
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{"shipping_charges": charges})
}

// @desc    Create a new shipping charge (weight bracket)
// @route   POST /api/admin/shipping-charges
func (cfg *apiConfig) handlerAdminShippingChargesCreate(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		MinWeight float64 `json:"min_weight"`
		MaxWeight float64 `json:"max_weight"`
		Charge    float64 `json:"charge"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Couldn't decode parameters", err)
		return
	}

	if params.MinWeight < 0 || params.MaxWeight <= params.MinWeight {
		respondWithError(w, http.StatusBadRequest, "Invalid weight range", nil)
		return
	}

	if params.Charge < 0 {
		respondWithError(w, http.StatusBadRequest, "Charge must be non-negative", nil)
		return
	}

	var id uuid.UUID
	var createdAt time.Time
	err = cfg.dbConn.QueryRow(
		`INSERT INTO shipping_charges (id, min_weight, max_weight, charge, created_at)
		VALUES (gen_random_uuid(), $1, $2, $3, NOW())
		RETURNING id, created_at`,
		params.MinWeight, params.MaxWeight, params.Charge,
	).Scan(&id, &createdAt)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't create shipping charge", err)
		return
	}

	respondWithJSON(w, http.StatusCreated, ShippingCharge{
		ID:        id.String(),
		MinWeight: params.MinWeight,
		MaxWeight: params.MaxWeight,
		Charge:    params.Charge,
		CreatedAt: createdAt,
	})
}

// @desc    Delete a shipping charge (weight bracket)
// @route   DELETE /api/admin/shipping-charges
func (cfg *apiConfig) handlerAdminShippingChargesDelete(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		ID string `json:"id"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Couldn't decode parameters", err)
		return
	}

	chargeID, err := uuid.Parse(params.ID)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid ID", err)
		return
	}

	_, err = cfg.dbConn.Exec("DELETE FROM shipping_charges WHERE id = $1", chargeID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't delete shipping charge", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"message": "Shipping charge deleted",
		"id":      params.ID,
	})
}

// @desc    Get orders with filters (date range, status, price range)
// @route   GET /api/admin/orders
func (cfg *apiConfig) handlerAdminOrdersGet(w http.ResponseWriter, r *http.Request) {
	// Get query parameters
	dateFrom := r.URL.Query().Get("date_from")
	dateTo := r.URL.Query().Get("date_to")
	status := r.URL.Query().Get("status")
	priceFrom := r.URL.Query().Get("price_from")
	priceTo := r.URL.Query().Get("price_to")

	query := `SELECT id, created_at, status, total_price, shipping_handling,
		customer_name, customer_email, mailing_address, authorization_number
		FROM orders WHERE 1=1`
	args := []interface{}{}
	argPos := 1

	if dateFrom != "" {
		query += fmt.Sprintf(" AND created_at >= $%d", argPos)
		args = append(args, dateFrom)
		argPos++
	}
	if dateTo != "" {
		query += fmt.Sprintf(" AND created_at <= $%d", argPos)
		args = append(args, dateTo)
		argPos++
	}
	if status != "" && status != "all" {
		query += fmt.Sprintf(" AND status = $%d", argPos)
		args = append(args, status)
		argPos++
	}
	if priceFrom != "" {
		priceFromFloat, err := strconv.ParseFloat(priceFrom, 64)
		if err == nil {
			query += fmt.Sprintf(" AND (CAST(total_price AS DECIMAL) + CAST(shipping_handling AS DECIMAL)) >= $%d", argPos)
			args = append(args, priceFromFloat)
			argPos++
		}
	}
	if priceTo != "" {
		priceToFloat, err := strconv.ParseFloat(priceTo, 64)
		if err == nil {
			query += fmt.Sprintf(" AND (CAST(total_price AS DECIMAL) + CAST(shipping_handling AS DECIMAL)) <= $%d", argPos)
			args = append(args, priceToFloat)
			argPos++
		}
	}

	query += " ORDER BY created_at DESC"

	rows, err := cfg.dbConn.Query(query, args...)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't fetch orders", err)
		return
	}
	defer rows.Close()

	var orders []AdminOrder
	for rows.Next() {
		var order AdminOrder
		var id uuid.UUID
		var authNum sql.NullString
		var totalPriceStr, shippingStr string
		err := rows.Scan(&id, &order.CreatedAt, &order.Status, &totalPriceStr, &shippingStr,
			&order.CustomerName, &order.CustomerEmail, &order.MailingAddress, &authNum)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Couldn't scan order", err)
			return
		}
		order.ID = id.String()
		if authNum.Valid {
			order.AuthorizationNumber = authNum.String
		}

		if totalPrice, err := strconv.ParseFloat(totalPriceStr, 64); err == nil {
			order.TotalPrice = totalPrice
		}
		if shipping, err := strconv.ParseFloat(shippingStr, 64); err == nil {
			order.ShippingHandling = shipping
		}

		orders = append(orders, order)
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"orders": orders,
		"count":  len(orders),
	})
}

// @desc    Get order details by ID
// @route   GET /api/admin/orders/:id
func (cfg *apiConfig) handlerAdminOrderDetailGet(w http.ResponseWriter, r *http.Request) {
	orderIDStr := r.PathValue("id")
	if orderIDStr == "" {
		respondWithError(w, http.StatusBadRequest, "order_id parameter required", nil)
		return
	}

	orderID, err := uuid.Parse(orderIDStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid order_id", err)
		return
	}

	var orderDetail OrderDetail
	var authNum sql.NullString
	var totalPriceStr, shippingStr string
	err = cfg.dbConn.QueryRow(
		`SELECT id, created_at, status, total_price, shipping_handling,
			customer_name, customer_email, mailing_address, authorization_number
		FROM orders WHERE id = $1`,
		orderID,
	).Scan(&orderDetail.Order.ID, &orderDetail.Order.CreatedAt, &orderDetail.Order.Status,
		&totalPriceStr, &shippingStr, &orderDetail.Order.CustomerName,
		&orderDetail.Order.CustomerEmail, &orderDetail.Order.MailingAddress, &authNum)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Order not found", err)
		return
	}
	if authNum.Valid {
		orderDetail.Order.AuthorizationNumber = authNum.String
	}

	if totalPrice, err := strconv.ParseFloat(totalPriceStr, 64); err == nil {
		orderDetail.Order.TotalPrice = totalPrice
	}
	if shipping, err := strconv.ParseFloat(shippingStr, 64); err == nil {
		orderDetail.Order.ShippingHandling = shipping
	}

	rows, err := cfg.dbConn.Query(
		`SELECT oi.part_number, oi.quantity, oi.price_per_unit
		FROM order_items oi
		WHERE oi.order_id = $1`,
		orderID,
	)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't fetch order items", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var item OrderItemDetail
		var pricePerUnit string
		err := rows.Scan(&item.PartNumber, &item.Quantity, &pricePerUnit)
		if err != nil {
			continue
		}
		item.PricePerUnit = pricePerUnit

		err = cfg.legacyDB.QueryRow(
			"SELECT description, weight, pictureURL FROM parts WHERE number = ?",
			item.PartNumber,
		).Scan(&item.Description, &item.Weight, &item.PictureURL)
		if err != nil {
		}

		orderDetail.Items = append(orderDetail.Items, item)
	}

	respondWithJSON(w, http.StatusOK, orderDetail)
}
