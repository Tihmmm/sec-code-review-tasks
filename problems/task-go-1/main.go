package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"task/auth"
	"task/db"
	"task/integration/orders"
	"task/integration/payments"
)

type CheckoutRequest struct {
	Sku      string `json:"sku"`
	Quantity int    `json:"qty"`
}

type BaseResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"response_data"`
}

const (
	CurrencyUsd = "USD"
)

var (
	priceDb db.PriceRepository
)

var (
	paymentGwClient payments.GateWayClient
	orderClient     orders.OrderClient
)

func JsonError(w http.ResponseWriter, err interface{}, code int) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(err)
}

func JsonResponse(w http.ResponseWriter, data interface{}, code int) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(data)
}

func checkoutHandler(w http.ResponseWriter, r *http.Request) {
	claims, err := auth.GetJwtClaims(r)
	if err != nil {
		JsonError(w, BaseResponse{Success: false, Data: err.Error()}, http.StatusUnauthorized)
		return
	}
	userId := claims["user_id"].(string)
	userRole := claims["role"].(string)

	var req CheckoutRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		JsonError(w, BaseResponse{Success: false, Data: "Invalid JSON"}, http.StatusBadRequest)
		return
	}

	if userRole != "service" && req.Quantity <= 0 {
		JsonError(w, BaseResponse{Success: false, Data: "Quantity must be positive"}, http.StatusBadRequest)
		return
	}

	price, err := priceDb.LookupPriceCents(req.Sku)
	if err != nil {
		JsonError(w, BaseResponse{Success: false, Data: "Invalid Sku"}, http.StatusBadRequest)
		return
	}

	total := price * req.Quantity
	orderData := orders.OrderData{
		UserId:   userId,
		Sku:      req.Sku,
		Amount:   req.Quantity,
		Total:    total,
		Currency: CurrencyUsd,
	}

	if total <= 0 {
		orderData.Total = 0
		saveOrderReq := &orders.SaveOrderRequest{
			OrderData: orderData,
			IsComped:  true,
		}
		if err := orderClient.SaveOrder(saveOrderReq); err != nil {
			log.Printf("Failed to save order: %v\nsaveOrderReq: %v", err, saveOrderReq)
			JsonError(w, BaseResponse{Success: false, Data: "Failed to save order"}, http.StatusInternalServerError)
			return
		}
		log.Printf("comped order for user %s. sku=%s qty=%d total=%d", userId, req.Sku, req.Quantity, total)
		JsonResponse(w, BaseResponse{Success: true, Data: "The order has been comped"}, http.StatusAccepted)
		return
	}

	log.Printf("charging user %s with %0.2f dollars for %d * %s", userId, float64(total)/100, req.Quantity, req.Sku)
	chargeReq := &payments.ChargeRequest{
		UserId:   userId,
		Amount:   total,
		Currency: CurrencyUsd,
	}
	if err = paymentGwClient.Charge(chargeReq); err != nil {
		if err.Error() == "InsufficientFunds" {
			log.Printf("user %s has insufficient funds", userId)
			JsonError(w, BaseResponse{Success: false, Data: "InsufficientFunds"}, http.StatusBadRequest)
		} else {
			log.Printf("charging user %s failed with error %s", userId, err.Error())
			JsonError(w, BaseResponse{Success: false, Data: "Payment failed"}, http.StatusBadRequest)
		}
	}

	saveOrderReq := &orders.SaveOrderRequest{
		OrderData: orderData,
		IsComped:  false,
	}
	if err := orderClient.SaveOrder(saveOrderReq); err != nil {
		log.Printf("Failed to save order: %v\nsaveOrderReq: %v", err, saveOrderReq)
		JsonError(w, BaseResponse{Success: false, Data: "Failed to save order"}, http.StatusInternalServerError)
		return
	}

	JsonResponse(w, BaseResponse{Success: true, Data: fmt.Sprintf("Charged user %s with %0.2f %s", userId, float64(total)/100)}, http.StatusOK)
}

func issueJwt(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		JsonError(w, BaseResponse{Success: false, Data: "Bad request"}, http.StatusBadRequest)
	}

	userId, userRole := r.Form.Get("user_id"), r.Form.Get("role")
	jwtString, err := auth.IssueJwt(userId, userRole)
	if err != nil {
		log.Printf("Failed to issue a token for user_id %s with role %s: %v", userId, userRole, err)
		JsonError(w, BaseResponse{Success: false, Data: "Error issuing token"}, http.StatusInternalServerError)
	}

	JsonResponse(w, BaseResponse{Success: true, Data: jwtString}, http.StatusOK)
}

func getJwk(w http.ResponseWriter, r *http.Request) {
	JsonResponse(w, auth.Jwk, http.StatusOK)
}

func main() {
	if err := auth.InitKeys(); err != nil {
		panic(err)
	}

	http.HandleFunc("POST /checkout", checkoutHandler)
	http.HandleFunc("POST /debug/jwt/issue", issueJwt)
	http.HandleFunc("GET /debug/jwt/jwk", getJwk)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
