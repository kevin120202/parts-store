package main

import (
	"database/sql"
	"net/http"
)

type Part struct {
	Number      int     `json:"part_number"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Weight      float64 `json:"weight"`
	PictureURL  string  `json:"picture_url"`
	Quantity    int     `json:"quantity"`
}

// @desc    Get all products with available quantities
// @route   GET /api/products
func (cfg *apiConfig) handlerProductsGet(w http.ResponseWriter, r *http.Request) {
	rows, err := cfg.legacyDB.Query("SELECT number, description, price, weight, pictureURL FROM parts")
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't fetch parts", err)
		return
	}
	defer rows.Close()

	const defaultQuantity = 10 // Default starting quantity

	var parts []Part
	for rows.Next() {
		var part Part
		err := rows.Scan(&part.Number, &part.Description, &part.Price, &part.Weight, &part.PictureURL)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Couldn't scan part", err)
			return
		}

		var quantity int
		err = cfg.dbConn.QueryRow(
			"SELECT quantity_on_hand FROM inventory WHERE part_number = $1",
			part.Number,
		).Scan(&quantity)

		if err == sql.ErrNoRows {
			_, err = cfg.dbConn.Exec(
				"INSERT INTO inventory (part_number, quantity_on_hand) VALUES ($1, $2)",
				part.Number, defaultQuantity,
			)
			if err != nil {
				quantity = 0
			} else {
				quantity = defaultQuantity
			}
		} else if err != nil {
			quantity = 0
		}

		part.Quantity = quantity
		parts = append(parts, part)
	}

	if err = rows.Err(); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error iterating parts", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{"parts": parts})
}
