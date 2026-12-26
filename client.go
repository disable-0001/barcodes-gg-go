// Package barcodesgg looks up sneakers and streetwear by barcode (UPC, EAN, GTIN) or style code,
// and reads resale prices per size and eBay sold prices, through the Barcodes.gg API.
//
// The functions [CheckDigit], [ValidGTIN] and [GTIN14] work without an account and without a request.
// The methods of [Client] need an API token from https://barcodes.gg/pricing.
package barcodesgg

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// ErrNotFound means that the API answered and has no product, price or sale for the request.
// Test for it with errors.Is. Such an answer costs no call.
var ErrNotFound = errors.New("barcodesgg: not found")

// APIError is an answer of the API with an HTTP status that is not 200.
type APIError struct {
	Status     int           // HTTP status, for example 401, 403, 422, 429 or 503
	Message    string        // the text of the API
	RetryAfter time.Duration // the time to wait after a 429, or 0
}

func (e *APIError) Error() string {
	return fmt.Sprintf("barcodesgg: HTTP %d: %s", e.Status, e.Message)
}

// Client calls the Barcodes.gg API. A Client is safe for use by many goroutines.
type Client struct {
	Token   string
	BaseURL string       // default https://barcodes.gg/api
	HTTP    *http.Client // default: a client with a timeout of 60 seconds
}

// New returns a client that sends the API token with each request.
func New(token string) *Client {
	return &Client{Token: token, BaseURL: "https://barcodes.gg/api", HTTP: &http.Client{Timeout: 60 * time.Second}}
}

// Size is one size in the US, UK and EU system.
type Size struct {
	US string `json:"us"`
	UK string `json:"uk"`
	EU string `json:"eu"`
}

// Product is one colorway of a model.
type Product struct {
	Name        string `json:"product_name"`
	Brand       string `json:"product_brand"`
	StyleCode   string `json:"product_style_code"`
	Colorway    string `json:"product_colorway"`
	ReleaseDate string `json:"product_release_date"`
	Description string `json:"product_description"`
	Image       string `json:"product_image"`
	UniqueID    string `json:"product_unique_id"`
}

// Barcode is one barcode with its size.
type Barcode struct {
	Type  string `json:"barcode_type"`
	Value string `json:"barcode_value"`
	Size  Size   `json:"product_size"`
}

// Item is the answer of [Client.Barcode]: the product and the size of one barcode.
type Item struct {
	Product Product `json:"product"`
	Barcode Barcode `json:"barcode"`
}

// SizePrice is the price of one size on one marketplace.
type SizePrice struct {
	Size
	Price  *float64 `json:"price"` // lowest ask
	Ask    *float64 `json:"ask"`   // lowest ask on Alias (GOAT)
	Bid    *float64 `json:"bid"`   // highest bid
	Sales  *float64 `json:"sales"`
	Payout *float64 `json:"payout_estimate"` // estimate after the seller fees
	AsOf   string   `json:"as_of"`
}

// LowestAsk returns the ask of any marketplace, and false when there is none.
func (s SizePrice) LowestAsk() (float64, bool) {
	for _, p := range []*float64{s.Price, s.Ask} {
		if p != nil {
			return *p, true
		}
	}
	return 0, false
}

// SitePrices holds the sizes of one marketplace.
type SitePrices struct {
	Site     string      `json:"site"`
	Currency string      `json:"currency"`
	Consign  bool        `json:"is_consign"`
	Sizes    []SizePrice `json:"sizes"`
}

// Prices is the answer of [Client.Prices] and [Client.PricesByBarcode].
type Prices struct {
	StyleCode string       `json:"style_code"`
	AsOf      string       `json:"as_of"`
	Sites     []SitePrices `json:"sites"`
}

// Sale is one eBay listing with at least one sale.
type Sale struct {
	Title     string   `json:"title"`
	Price     float64  `json:"price"`
	Currency  string   `json:"currency"`
	Shipping  *float64 `json:"shipping"`
	UnitsSold int      `json:"units_sold"`
	SoldAt    string   `json:"sold_at"`
	Format    string   `json:"format"` // auction or fixed_price
	URL       string   `json:"url"`
}

// Sold is the answer of [Client.Sold]. A price in the summary is nil when no sale fits the search.
type Sold struct {
	Summary struct {
		Currency       string   `json:"currency"`
		Median         *float64 `json:"median"`
		Average        *float64 `json:"average"`
		Min            *float64 `json:"min"`
		Max            *float64 `json:"max"`
		UnitsSold      int      `json:"units_sold"`
		ListingsSold   int      `json:"listings_sold"`
		ListingsUnsold int      `json:"listings_unsold"`
		SellThrough    *float64 `json:"sell_through"` // sold listings / (sold + unsold listings)
	} `json:"summary"`
	Sales   []Sale `json:"results"`
	HasMore bool   `json:"has_more"`
}

// Barcode finds the product and the size of a UPC, EAN or GTIN.
func (c *Client) Barcode(ctx context.Context, code string) (*Item, error) {
	out := new(Item)
	return out, c.Get(ctx, "/v2/barcode/lookup/"+url.PathEscape(code), url.Values{"fields": {"*"}}, out)
}

// StyleCode finds the products of a style code (SKU) such as DD1391-100.
func (c *Client) StyleCode(ctx context.Context, code string) ([]Product, error) {
	var out struct{ Results []Product }
	err := c.Get(ctx, "/v2/product/lookup/sku/"+url.PathEscape(code), nil, &out)
	return out.Results, err
}

// Prices reads the resale prices of all sizes of a style code. The query can be nil.
// It takes the parameters of the API, for example sites=stockx,alias, currency=EUR or fresh=cache.
func (c *Client) Prices(ctx context.Context, styleCode string, query url.Values) (*Prices, error) {
	var out struct{ Results Prices }
	return &out.Results, c.Get(ctx, "/v2/prices/"+url.PathEscape(styleCode), query, &out)
}

// PricesByBarcode reads the resale prices of the one size that a barcode names. The query can be nil.
func (c *Client) PricesByBarcode(ctx context.Context, code string, query url.Values) (*Prices, error) {
	var out struct{ Results Prices }
	return &out.Results, c.Get(ctx, "/v2/prices/barcode/"+url.PathEscape(code), query, &out)
}

// Sold searches the sold listings of eBay. The query needs q, barcode or style_code.
// Other parameters are site, condition, min_price, max_price, days, sort, page and count.
func (c *Client) Sold(ctx context.Context, query url.Values) (*Sold, error) {
	out := new(Sold)
	return out, c.Get(ctx, "/v2/prices/sold", query, out)
}

// Get calls any GET endpoint of https://barcodes.gg/openapi.json, for example
// "/v2/prices/history/DD1391-100", and decodes the JSON into out.
func (c *Client) Get(ctx context.Context, path string, query url.Values, out any) error {
	address := c.BaseURL + path
	if len(query) > 0 {
		address += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "barcodes-gg-go/0.1")
	res, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	var body json.RawMessage
	decodeErr := json.NewDecoder(res.Body).Decode(&body)
	var head struct {
		Error   bool
		Message string
	}
	json.Unmarshal(body, &head) // a body that is not JSON leaves head empty
	if res.StatusCode != http.StatusOK {
		wait, _ := strconv.Atoi(res.Header.Get("Retry-After"))
		return &APIError{Status: res.StatusCode, Message: head.Message, RetryAfter: time.Duration(wait) * time.Second}
	}
	if decodeErr != nil {
		return fmt.Errorf("barcodesgg: read the answer: %w", decodeErr)
	}
	if head.Error {
		return fmt.Errorf("%w: %s", ErrNotFound, head.Message)
	}
	return json.Unmarshal(body, out)
}
