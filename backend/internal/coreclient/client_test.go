package coreclient

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDebitProtocol(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/oauth/wallet/debits" || r.Header.Get("Authorization") != "Bearer oat_test" {
			t.Fatalf("request = %s %s auth=%q", r.Method, r.URL.Path, r.Header.Get("Authorization"))
		}
		var body debitRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if body.ExternalOrderNo != "MK001" || body.Amount != "1.25" {
			t.Fatalf("body = %+v", body)
		}
		_ = json.NewEncoder(w).Encode(Transaction{TransactionID: "wtx_1", Balance: "8.75"})
	}))
	defer server.Close()

	client := New(server.URL, "ac_test", "secret", "https://market.example/callback")
	result, err := client.Debit(context.Background(), "oat_test", "MK001", "1.25", "商品")
	if err != nil || result.TransactionID != "wtx_1" || result.Balance != "8.75" {
		t.Fatalf("Debit = %+v, %v", result, err)
	}
}

func TestProtocolError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusPaymentRequired)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"error": "insufficient_balance", "error_description": "余额不足",
		})
	}))
	defer server.Close()
	client := New(server.URL, "ac", "secret", "https://market.example/callback")
	_, err := client.Debit(context.Background(), "token", "MK002", "10", "商品")
	protocolErr, ok := err.(*Error)
	if !ok || protocolErr.Status != http.StatusPaymentRequired || protocolErr.Code != "insufficient_balance" {
		t.Fatalf("error = %#v", err)
	}
}
