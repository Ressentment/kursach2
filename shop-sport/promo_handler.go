package main

import (
	"encoding/json"
	"net/http"
	"strings"
)

type PromoCode struct {
	Code     string  `json:"code"`
	Discount float64 `json:"discount"`
	Active   bool    `json:"active"`
}

var promoCodes = map[string]PromoCode{
	"SPORT10": {Code: "SPORT10", Discount: 10, Active: true},
	"SALE20":  {Code: "SALE20", Discount: 20, Active: true},
	"VIP30":   {Code: "VIP30", Discount: 30, Active: true},
}

func (s *Server) checkPromoCode(w http.ResponseWriter, r *http.Request) {
	code := strings.ToUpper(r.FormValue("code"))
	
	promo, exists := promoCodes[code]
	if !exists || !promo.Active {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Промокод не найден"})
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(promo)
}
