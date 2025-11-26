package main

import (
	"fmt"

	colly "github.com/gocolly/colly"
)

type Product struct {
    Name  string
    Price string
    URL  string
}
func main(){
    c := colly.NewCollector(
        colly.AllowedDomains("www.scrapingcourse.com"),
    )

    c.OnRequest(func(r *colly.Request) {
        fmt.Println("Visiting: ", r.URL)
    })

    // triggered when the scraper encounters an error
    c.OnError(func(_ *colly.Response, err error) {
        fmt.Println("Something went wrong: ", err)
    })

    // fired when the server responds
    c.OnResponse(func(r *colly.Response) {
        fmt.Println("Page visited: ", r.Request.URL)
    })

    // triggered when a CSS selector matches an element
    c.OnHTML("a", func(e *colly.HTMLElement) {
        // printing all URLs associated with the <a> tag on the page
        fmt.Printf("%v\n", e.Attr("href"))
    })

    // triggered once scraping is done (e.g., write the data to a CSV file)
    c.OnScraped(func(r *colly.Response) {
        fmt.Println(r.Request.URL, " scraped!")
    })

    c.Visit("https://www.scrapingcourse.com/ecommerce")
    fmt.Println("Hello World")
}
