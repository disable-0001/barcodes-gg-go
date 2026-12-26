package barcodesgg

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"
	"time"
)

func TestGTIN(t *testing.T) {
	for code, want := range map[string]bool{"194182854817": true, "4006381333931": true, "194182854818": false, "12345": false, "19418285481x": false, "": false} {
		if ValidGTIN(code) != want {
			t.Errorf("ValidGTIN(%q) is not %v", code, want)
		}
	}
	if GTIN14("194182854817") != GTIN14("0194182854817") || GTIN14("1") != "" {
		t.Error("GTIN14")
	}
}

func TestAnswers(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer T" {
			t.Error("no token")
		}
		switch r.URL.Path {
		case "/v2/barcode/lookup/1":
			w.Write([]byte(`{"error":true,"message":"Barcode could not be found."}`))
		case "/v2/prices/X":
			w.Write([]byte(`{"error":false,"results":{"style_code":"X","sites":[{"site":"Alias","sizes":[{"us":"7","ask":98,"bid":null}]}]}}`))
		default:
			w.Header().Set("Retry-After", "30")
			w.WriteHeader(429)
			w.Write([]byte(`{"message":"Too many requests"}`))
		}
	}))
	defer srv.Close()
	c, ctx := New("T"), context.Background()
	c.BaseURL = srv.URL
	if _, err := c.Barcode(ctx, "1"); !errors.Is(err, ErrNotFound) {
		t.Error(err)
	}
	p, err := c.Prices(ctx, "X", nil)
	if err != nil {
		t.Fatal(err)
	}
	if ask, ok := p.Sites[0].Sizes[0].LowestAsk(); !ok || ask != 98 || p.Sites[0].Sizes[0].US != "7" {
		t.Error(p)
	}
	var e *APIError
	if _, err = c.Sold(ctx, url.Values{"q": {"x"}}); !errors.As(err, &e) || e.Status != 429 || e.RetryAfter != 30*time.Second {
		t.Error(err)
	}
}

// Run it with BARCODES_TOKEN set. It costs 4 calls.
func TestLive(t *testing.T) {
	token := os.Getenv("BARCODES_TOKEN")
	if token == "" {
		t.Skip("BARCODES_TOKEN is not set")
	}
	c, ctx := New(token), context.Background()
	item, err := c.Barcode(ctx, "030888324103")
	if err != nil || item.Product.StyleCode != "DD1391-100" || item.Barcode.Size.US != "7" {
		t.Error(item, err)
	}
	products, err := c.StyleCode(ctx, "DD1391-100")
	if err != nil || len(products) == 0 {
		t.Error(products, err)
	}
	prices, err := c.PricesByBarcode(ctx, "030888324103", url.Values{"fresh": {"cache"}})
	if err != nil || len(prices.Sites) == 0 {
		t.Error(prices, err)
	}
	sold, err := c.Sold(ctx, url.Values{"q": {"lego 75192"}, "condition": {"new"}, "count": {"10"}})
	if err != nil || sold.Summary.Median == nil || len(sold.Sales) == 0 {
		t.Error(sold, err)
	}
}
