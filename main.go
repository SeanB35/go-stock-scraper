package main

import (
	"encoding/csv"
	"fmt"
	"log"
	"os"

	"github.com/gocolly/colly"
)

type Stock struct {
	company string
	price   string
	change  string
}

func main() {
	ticker := []string{
		"MSFT",
		"IBM",
		"GE",
		"UNP",
		"COST",
		"MCD",
		"V",
		"WMT",
		"DIS",
		"MMM",
		"INTC",
		"AXP",
		"AAPL",
		"BA",
		"CSCO",
		"GS",
		"JPM",
		"CRM",
		"VZ",
	}

	stocks := []Stock{}

	c := colly.NewCollector()

	c.OnRequest(func(r *colly.Request) {
		fmt.Println("Visiting:", r.URL)
	})
	c.OnError(func(_ *colly.Response, err error) {
		log.Println("Something went wrong: ", err)
	})

	// Updated Selector: The main container is now identified by ID 'nimbus-app'
	c.OnHTML("#nimbus-app", func(e *colly.HTMLElement) {
		stock := Stock{}

		// Company Name: Found in the h1 tag within the quote header
		stock.company = e.ChildText("[data-testid='quote-hdr'] h1")
		fmt.Println("Company:", stock.company)

		// Price: Found in a span with data-testid='qsp-price'
		stock.price = e.ChildText("[data-testid='qsp-price']")
		fmt.Println("Price:", stock.price)

		// Change: Found in a span with data-testid='qsp-price-change-percent'
		stock.change = e.ChildText("[data-testid='qsp-price-change-percent']")
		fmt.Println("Change:", stock.change)

		stocks = append(stocks, stock)
	})

	for _, t := range ticker {
		c.Visit("https://finance.yahoo.com/quote/" + t + "/")
	}
	c.Wait()

	file, err := os.Create("stocks.csv")
	if err != nil {
		log.Fatalln("Failed to create output CSV file", err)
	}
	defer file.Close()
	writer := csv.NewWriter(file)
	defer writer.Flush()

	headers := []string{
		"company",
		"price",
		"change",
	}
	if err := writer.Write(headers); err != nil {
		log.Fatalln("Failed to write headers to CSV file", err)
	}

	for _, stock := range stocks {
		record := []string{
			stock.company,
			stock.price,
			stock.change,
		}
		if err := writer.Write(record); err != nil {
			log.Fatalln("Failed to write record to CSV file", err)
		}
	}

	if err := writer.Error(); err != nil {
		log.Fatalln("Failed to flush CSV writer", err)
	}
}
