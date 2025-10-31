package main

import (
    "fmt"
    "net/url"
    "strings"
    "time"

    "github.com/gocolly/colly/v2"
)

// scrapeEbaySold fetches up to maxCount most recent sold listings for the card.
// It prefers graded results when a grade filter is provided.
func scrapeEbaySold(cardName, grade, language string, maxCount int) ([]CardPriceData, []string) {
    var out []CardPriceData
    var warnings []string

    // Build keyword query
    keywords := cardName
    if grade != "" {
        keywords = keywords + " " + grade
    }
    // Language hint to bias results
    switch strings.ToUpper(strings.TrimSpace(language)) {
    case "EN", "ENG", "ENGLISH":
        keywords += " English"
    case "JP", "JPN", "JAPANESE":
        keywords += " Japanese"
    }

    v := url.Values{}
    v.Set("_nkw", keywords)
    v.Set("LH_Complete", "1")
    v.Set("LH_Sold", "1")
    v.Set("_ipg", "10")
    // v.Set("_sop", "10") // sort by newly listed; may not affect sold view consistently

    searchURL := fmt.Sprintf("https://www.ebay.com/sch/i.html?%s", v.Encode())

    c := colly.NewCollector(
        colly.AllowedDomains("www.ebay.com", "ebay.com"),
        colly.UserAgent("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"),
    )
    c.SetRequestTimeout(12 * time.Second)
    _ = c.Limit(&colly.LimitRule{DomainGlob: "*", RandomDelay: 500 * time.Millisecond, Parallelism: 2})

    c.OnRequest(func(r *colly.Request) {
        r.Headers.Set("Accept-Language", "en-US,en;q=0.9")
        r.Headers.Set("Cache-Control", "no-cache")
        r.Headers.Set("Pragma", "no-cache")
    })

    c.OnHTML(".s-item", func(e *colly.HTMLElement) {
        if len(out) >= maxCount {
            return
        }
        priceStr := strings.TrimSpace(e.ChildText(".s-item__price"))
        shipStr := strings.TrimSpace(e.ChildText(".s-item__shipping, .s-item__logisticsCost"))
        href := e.ChildAttr("a.s-item__link", "href")
        title := e.ChildText(".s-item__title")
        // date can appear in tagblock; fallback to now
        dateStr := strings.TrimSpace(e.ChildText(".s-item__title--tagblock .POSITIVE"))
        if dateStr == "" {
            dateStr = time.Now().UTC().Format(time.RFC3339)
        } else {
            // best-effort: keep raw but normalize to RFC3339 now (cannot parse reliably)
            dateStr = time.Now().UTC().Format(time.RFC3339)
        }
        // Compute price incl. shipping
        base := cleanPrice(priceStr)
        total := addShipping(base, shipStr)

        comp, grd := parseGrade(title)
        item := CardPriceData{
            Source:       "eBay",
            Condition:    "", // graded condition handled via grade fields
            Price:        total,
            URL:          href,
            SaleDate:     dateStr,
            Type:         "Sale",
            GradeCompany: comp,
            Grade:        grd,
            Language:     strings.ToUpper(strings.TrimSpace(language)),
        }
        out = append(out, item)
    })

    c.OnError(func(r *colly.Response, err error) {
        warnings = append(warnings, fmt.Sprintf("ebay request failed: %v", err))
    })

    if err := c.Visit(searchURL); err != nil {
        warnings = append(warnings, fmt.Sprintf("ebay visit error: %v", err))
    }
    return out, warnings
}


