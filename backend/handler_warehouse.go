package main

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
)

type OrderSummary struct {
	ID                  string  `json:"id"`
	CreatedAt           string  `json:"created_at"`
	Status              string  `json:"status"`
	TotalPrice          string  `json:"total_price"`
	ShippingHandling    string  `json:"shipping_handling"`
	Weight              float64 `json:"weight"`
	CustomerName        string  `json:"customer_name"`
	CustomerEmail       string  `json:"customer_email"`
	MailingAddress      string  `json:"mailing_address"`
	AuthorizationNumber string  `json:"authorization_number"`
}

type OrderItemDetail struct {
	PartNumber   int     `json:"part_number"`
	Description  string  `json:"description"`
	Quantity     int     `json:"quantity"`
	PricePerUnit string  `json:"price_per_unit"`
	Weight       float64 `json:"weight"`
	PictureURL   string  `json:"picture_url"`
}

type PackingList struct {
	Order OrderSummary      `json:"order"`
	Items []OrderItemDetail `json:"items"`
}

// @desc    Get orders by status (for warehouse workers)
// @route   GET /api/warehouse/orders
func (cfg *apiConfig) handlerWarehouseOrdersGet(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	if status == "" {
		status = "authorized"
	}

	rows, err := cfg.dbConn.Query(
		`SELECT id, created_at, status, total_price, shipping_handling,
			customer_name, customer_email, mailing_address, authorization_number
		FROM orders
		WHERE status = $1
		ORDER BY created_at ASC`,
		status,
	)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't fetch orders", err)
		return
	}
	defer rows.Close()

	var orders []OrderSummary
	for rows.Next() {
		var order OrderSummary
		var id uuid.UUID
		var authNum sql.NullString
		err := rows.Scan(&id, &order.CreatedAt, &order.Status, &order.TotalPrice,
			&order.ShippingHandling, &order.CustomerName, &order.CustomerEmail,
			&order.MailingAddress, &authNum)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Couldn't scan order", err)
			return
		}
		order.ID = id.String()
		if authNum.Valid {
			order.AuthorizationNumber = authNum.String
		}

		var totalWeight float64
		itemRows, err := cfg.dbConn.Query(
			"SELECT part_number, quantity FROM order_items WHERE order_id = $1",
			id,
		)
		if err == nil {
			for itemRows.Next() {
				var partNumber, quantity int
				if err := itemRows.Scan(&partNumber, &quantity); err != nil {
					continue
				}
				var weight float64
				err := cfg.legacyDB.QueryRow(
					"SELECT weight FROM parts WHERE number = ?",
					partNumber,
				).Scan(&weight)
				if err == nil {
					totalWeight += weight * float64(quantity)
				}
			}
			itemRows.Close()
		}
		order.Weight = totalWeight
		orders = append(orders, order)
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"orders": orders,
		"count":  len(orders),
	})
}

// @desc    Get packing list for a specific order
// @route   GET /api/warehouse/packing-list
func (cfg *apiConfig) handlerWarehousePackingListGet(w http.ResponseWriter, r *http.Request) {
	orderIDStr := r.URL.Query().Get("order_id")
	if orderIDStr == "" {
		respondWithError(w, http.StatusBadRequest, "order_id parameter required", nil)
		return
	}

	orderID, err := uuid.Parse(orderIDStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid order_id", err)
		return
	}

	var packingList PackingList
	var authNum sql.NullString
	err = cfg.dbConn.QueryRow(
		`SELECT id, created_at, status, total_price, shipping_handling,
			customer_name, customer_email, mailing_address, authorization_number
		FROM orders
		WHERE id = $1`,
		orderID,
	).Scan(&packingList.Order.ID, &packingList.Order.CreatedAt, &packingList.Order.Status,
		&packingList.Order.TotalPrice, &packingList.Order.ShippingHandling,
		&packingList.Order.CustomerName, &packingList.Order.CustomerEmail,
		&packingList.Order.MailingAddress, &authNum)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Order not found", err)
		return
	}
	if authNum.Valid {
		packingList.Order.AuthorizationNumber = authNum.String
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

	var totalWeight float64
	for rows.Next() {
		var item OrderItemDetail
		var pricePerUnit string
		err := rows.Scan(&item.PartNumber, &item.Quantity, &pricePerUnit)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Couldn't scan order item", err)
			return
		}
		item.PricePerUnit = pricePerUnit

		err = cfg.legacyDB.QueryRow(
			"SELECT description, weight, pictureURL FROM parts WHERE number = ?",
			item.PartNumber,
		).Scan(&item.Description, &item.Weight, &item.PictureURL)
		if err != nil {
		} else {
			totalWeight += item.Weight * float64(item.Quantity)
		}

		packingList.Items = append(packingList.Items, item)
	}
	packingList.Order.Weight = totalWeight

	respondWithJSON(w, http.StatusOK, packingList)
}

// @desc    Mark order as fulfilled/shipped and decrease inventory
// @route   POST /api/warehouse/fulfill
func (cfg *apiConfig) handlerWarehouseOrderFulfill(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		OrderID string `json:"order_id"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Couldn't decode parameters", err)
		return
	}

	orderID, err := uuid.Parse(params.OrderID)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid order_id", err)
		return
	}

	var currentStatus string
	err = cfg.dbConn.QueryRow(
		"SELECT status FROM orders WHERE id = $1",
		orderID,
	).Scan(&currentStatus)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Order not found", err)
		return
	}

	if currentStatus != "authorized" {
		respondWithError(w, http.StatusBadRequest, "Order is not in authorized status", nil)
		return
	}

	rows, err := cfg.dbConn.Query(
		"SELECT part_number, quantity FROM order_items WHERE order_id = $1",
		orderID,
	)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't fetch order items", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var partNumber, quantity int
		err := rows.Scan(&partNumber, &quantity)
		if err != nil {
			continue
		}
		_, err = cfg.dbConn.Exec(
			"UPDATE inventory SET quantity_on_hand = quantity_on_hand - $1 WHERE part_number = $2",
			quantity, partNumber,
		)
		if err != nil {
		}
	}

	_, err = cfg.dbConn.Exec(
		"UPDATE orders SET status = $1, updated_at = NOW() WHERE id = $2",
		"shipped", orderID,
	)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't update order status", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"message":  "Order marked as fulfilled",
		"order_id": params.OrderID,
		"status":   "shipped",
	})
}

// @desc    Receive inventory and update quantity on hand
// @route   POST /api/warehouse/receive
func (cfg *apiConfig) handlerWarehouseInventoryReceive(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		PartNumber int `json:"part_number"`
		Quantity   int `json:"quantity"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Couldn't decode parameters", err)
		return
	}

	if params.Quantity <= 0 {
		respondWithError(w, http.StatusBadRequest, "Quantity must be greater than 0", nil)
		return
	}

	_, err = cfg.dbConn.Exec(
		`INSERT INTO inventory (part_number, quantity_on_hand) VALUES ($1, $2)
		ON CONFLICT (part_number) 
		DO UPDATE SET quantity_on_hand = inventory.quantity_on_hand + $2`,
		params.PartNumber, params.Quantity,
	)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't update inventory", err)
		return
	}

	var updatedQuantity int
	err = cfg.dbConn.QueryRow(
		"SELECT quantity_on_hand FROM inventory WHERE part_number = $1",
		params.PartNumber,
	).Scan(&updatedQuantity)
	if err != nil {
		updatedQuantity = params.Quantity
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"message":          "Inventory updated",
		"part_number":      params.PartNumber,
		"quantity_added":   params.Quantity,
		"quantity_on_hand": updatedQuantity,
	})
}
