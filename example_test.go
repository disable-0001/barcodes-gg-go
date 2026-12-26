package barcodesgg_test

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/url"
	"os"

	barcodesgg "github.com/disable-0001/barcodes-gg-go"
)

func ExampleValidGTIN() {
	fmt.Println(barcodesgg.ValidGTIN("194182854817"), barcodesgg.ValidGTIN("194182854818"))
	// Output: true false
}

func ExampleGTIN14() {
	fmt.Println(barcodesgg.GTIN14("194182854817"))
	// Output: 00194182854817
}

func ExampleCheckDigit() {
	fmt.Println(barcodesgg.CheckDigit("400638133393"))
	// Output: 1
}

// Find the shoe and the size of a barcode.
func ExampleClient_Barcode() {
	client := barcodesgg.New(os.Getenv("BARCODES_TOKEN"))
	item, err := client.Barcode(context.Background(), "030888324103")
	if errors.Is(err, barcodesgg.ErrNotFound) {
		fmt.Println("no product for this barcode")
		return
	} else if err != nil {
		log.Fatal(err)
	}
	fmt.Println(item.Product.Name, item.Product.StyleCode, "US", item.Barcode.Size.US)
}

// Read the lowest ask of each size on StockX and Alias (GOAT).
func ExampleClient_Prices() {
	client := barcodesgg.New(os.Getenv("BARCODES_TOKEN"))
	prices, err := client.Prices(context.Background(), "DD1391-100", url.Values{"sites": {"stockx,alias"}})
	if err != nil {
		log.Fatal(err)
	}
	for _, site := range prices.Sites {
		for _, size := range site.Sizes {
			if ask, ok := size.LowestAsk(); ok {
				fmt.Println(site.Site, "US", size.US, ask, site.Currency)
			}
		}
	}
}

// Read what an item sold for on eBay in the last 30 days.
func ExampleClient_Sold() {
	client := barcodesgg.New(os.Getenv("BARCODES_TOKEN"))
	sold, err := client.Sold(context.Background(), url.Values{
		"q": {"lego 75192"}, "site": {"de"}, "condition": {"new"}, "min_price": {"400"}, "days": {"30"},
	})
	if err != nil {
		log.Fatal(err)
	}
	if sold.Summary.Median != nil {
		fmt.Println(*sold.Summary.Median, sold.Summary.Currency, sold.Summary.UnitsSold, "units sold")
	}
	for _, sale := range sold.Sales {
		fmt.Println(sale.SoldAt, sale.Price, sale.Title)
	}
}
