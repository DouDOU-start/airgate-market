package coreclient

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

func TestAuthorizeURLUsesBrowserBaseURL(t *testing.T) {
	client := New("https://api.example.com", "https://core.example.com", "ac_test", "secret", "https://market.example/callback")
	raw := client.AuthorizeURL("state", "challenge")
	parsed, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Scheme+"://"+parsed.Host != "https://core.example.com" || parsed.Path != "/oauth/authorize" {
		t.Fatalf("AuthorizeURL = %q", raw)
	}
	if parsed.Query().Get("client_id") != "ac_test" || parsed.Query().Get("redirect_uri") != "https://market.example/callback" {
		t.Fatalf("AuthorizeURL query = %v", parsed.Query())
	}
	if scope := parsed.Query().Get("scope"); scope != "profile wallet.read wallet.debit wallet.refund payment.read payment.create" {
		t.Fatalf("scope = %q", scope)
	}
}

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

	client := New(server.URL, "https://core.example.com", "ac_test", "secret", "https://market.example/callback")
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
	client := New(server.URL, "https://core.example.com", "ac", "secret", "https://market.example/callback")
	_, err := client.Debit(context.Background(), "token", "MK002", "10", "商品")
	protocolErr, ok := err.(*Error)
	if !ok || protocolErr.Status != http.StatusPaymentRequired || protocolErr.Code != "insufficient_balance" {
		t.Fatalf("error = %#v", err)
	}
}

func TestPaymentProtocol(t *testing.T) {
	expiresAt := time.Now().Add(30 * time.Minute).UTC().Truncate(time.Second)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer oat_test" {
			t.Fatalf("Authorization = %q", r.Header.Get("Authorization"))
		}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/oauth/payment/methods":
			_ = json.NewEncoder(w).Encode(PaymentMethods{Configured: true, Methods: []PaymentMethod{{Key: "alipay", Label: "支付宝"}}})
		case r.Method == http.MethodPost && r.URL.Path == "/oauth/payment/orders":
			var body createPaymentOrderRequest
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			if body.Amount != 20 || body.Method != "alipay" || body.ClientIP != "203.0.113.8" {
				t.Fatalf("body = %+v", body)
			}
			_ = json.NewEncoder(w).Encode(PaymentOrder{OutTradeNo: "R20260731001", Status: "pending", ExpiresAt: expiresAt})
		case r.Method == http.MethodGet && r.URL.Path == "/oauth/payment/orders/R20260731001":
			_ = json.NewEncoder(w).Encode(PaymentOrder{OutTradeNo: "R20260731001", Status: "paid", ExpiresAt: expiresAt})
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.String())
		}
	}))
	defer server.Close()

	client := New(server.URL, "", "ac", "secret", "https://market.example/callback")
	methods, err := client.PaymentMethods(context.Background(), "oat_test")
	if err != nil || !methods.Configured || len(methods.Methods) != 1 {
		t.Fatalf("PaymentMethods = %+v, %v", methods, err)
	}
	created, err := client.CreatePaymentOrder(context.Background(), "oat_test", 20, "alipay", "账户充值", "203.0.113.8")
	if err != nil || created.OutTradeNo != "R20260731001" {
		t.Fatalf("CreatePaymentOrder = %+v, %v", created, err)
	}
	paid, err := client.PaymentOrder(context.Background(), "oat_test", created.OutTradeNo)
	if err != nil || paid.Status != "paid" {
		t.Fatalf("PaymentOrder = %+v, %v", paid, err)
	}
}

func TestWalletHistoryProtocol(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/oauth/wallet/history" {
			t.Fatalf("request = %s %s", r.Method, r.URL.String())
		}
		if r.Header.Get("Authorization") != "Bearer oat_test" || r.URL.Query().Get("page") != "2" || r.URL.Query().Get("page_size") != "10" {
			t.Fatalf("headers/query = %q %v", r.Header.Get("Authorization"), r.URL.Query())
		}
		_ = json.NewEncoder(w).Encode(BalanceLogPage{
			List:  []BalanceLog{{ID: 1, Action: "add", Amount: "20", BeforeBalance: "10", AfterBalance: "30", Remark: "在线充值"}},
			Total: 1, Page: 2, PageSize: 10,
		})
	}))
	defer server.Close()

	client := New(server.URL, "", "ac", "secret", "https://market.example/callback")
	result, err := client.WalletHistory(context.Background(), "oat_test", 2, 10)
	if err != nil || result.Total != 1 || result.List[0].AfterBalance != "30" {
		t.Fatalf("WalletHistory = %+v, %v", result, err)
	}
}
