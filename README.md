# Go client for barcode lookup, sneaker prices and eBay sold prices

`barcodesgg` is a Go package for the [Barcodes.gg](https://barcodes.gg) API. It uses only the standard library.

- **Barcode lookup:** from a UPC, EAN or GTIN to the sneaker or streetwear item, its style code and its size.
- **Resale prices per size:** StockX, Alias (GOAT), eBay and ten other marketplaces.
- **eBay sold prices:** what any product sold for on 16 eBay sites, with the median, the units sold and the sell-through.
- **Offline functions:** check digit, GTIN validation and GTIN-14 as a database key. They need no account and send no request.

We run the API, and this repository is ours.

```sh
go get github.com/disable-0001/barcodes-gg-go
```

## Validate a UPC, EAN or GTIN (offline)

```go
import barcodesgg "github.com/disable-0001/barcodes-gg-go"

barcodesgg.ValidGTIN("194182854817")   // true
barcodesgg.CheckDigit("400638133393")  // 1
barcodesgg.GTIN14("194182854817")      // "00194182854817"
```

## Look up a barcode

Make an account on [barcodes.gg](https://barcodes.gg/pricing) and create an API token. A new account has 250 test calls for 7 days, without a payment method.

```go
client := barcodesgg.New(os.Getenv("BARCODES_TOKEN"))

item, err := client.Barcode(ctx, "030888324103")
if errors.Is(err, barcodesgg.ErrNotFound) {
	// The API has no product for this barcode. Such an answer costs no call.
}
fmt.Println(item.Product.Name, item.Product.StyleCode, "US", item.Barcode.Size.US)
// Nike Dunk Low Retro White Black Panda DD1391-100 US 7
```

## Prices per size

```go
prices, err := client.Prices(ctx, "DD1391-100", url.Values{"sites": {"stockx,alias"}, "currency": {"EUR"}})
for _, site := range prices.Sites {
	for _, size := range site.Sizes {
		if ask, ok := size.LowestAsk(); ok {
			fmt.Println(site.Site, "US", size.US, ask, site.Currency)
		}
	}
}
```

`client.PricesByBarcode` returns only the size that the barcode names. This is useful after a scan of a shoe box.

## eBay sold prices

The search works for every product on eBay, not only for sneakers. You need no eBay developer account.

```go
sold, err := client.Sold(ctx, url.Values{
	"q": {"lego 75192"}, "site": {"de"}, "condition": {"new"}, "min_price": {"400"}, "days": {"30"},
})
fmt.Println(*sold.Summary.Median, sold.Summary.Currency, sold.Summary.UnitsSold)
```

The parameters are in the [documentation of the sold search](https://barcodes.gg/guide/docs/api-instructions/sold-search/).

## Other endpoints

`client.Get` calls each GET endpoint of the [OpenAPI file](https://barcodes.gg/openapi.json) and decodes the answer into your own type:

```go
var history struct{ Results json.RawMessage }
err := client.Get(ctx, "/v2/prices/history/DD1391-100", url.Values{"days": {"90"}}, &history)
```

## Errors

| Error | Meaning |
|---|---|
| `ErrNotFound` | The API has no product, price or sale for the request |
| `*APIError` with status 401 or 403 | The token is wrong, or it does not have the ability for this endpoint |
| `*APIError` with status 422 | A parameter is not valid |
| `*APIError` with status 429 | Too many requests. Wait for `RetryAfter` |
| `*APIError` with status 503 | The source did not answer. Try again later |

## Test

```sh
go test ./...                          # offline
BARCODES_TOKEN=... go test ./...       # with 4 calls to the API
```

## Other languages

[Python](https://github.com/disable-0001/barcodes-gg-python), [Ruby](https://github.com/disable-0001/barcodes-gg-ruby), [Rust](https://github.com/disable-0001/barcodes-gg-rust), [PHP](https://github.com/disable-0001/barcodes-gg-php), [Dart and Flutter](https://github.com/disable-0001/barcodes-gg-dart), [TypeScript](https://github.com/Murked/barcodes-js-sdk), [Python and Node.js scripts for eBay sold prices](https://github.com/disable-0001/ebay-sold-prices-api), [MCP server for Claude, ChatGPT and Cursor](https://github.com/disable-0001/barcodes-gg-mcp).

MIT license. The marketplace names belong to their owners. Barcodes.gg is not connected to them.
