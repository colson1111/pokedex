package main

import (
    "fmt"
    "net/url"
    "sort"
    "strings"
    "time"

    "github.com/gocolly/colly/v2"
)

// scrapeTCGPlayerListings fetches current listings (raw cards) and returns up to
// perCondition lowest listings across conditions, filtered by language when possible.
func scrapeTCGPlayerListings(cardName, language string, perCondition int) ([]CardPriceData, []string) {
    var items []CardPriceData
    var warnings []string

    v := url.Values{}
    v.Set("q", cardName)
    v.Set("productLineName", "pokemon")
    searchURL := fmt.Sprintf("https://www.tcgplayer.com/search/all/product?%s", v.Encode())

    c := colly.NewCollector(
        colly.AllowedDomains("www.tcgplayer.com", "tcgplayer.com"),
        colly.UserAgent("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"),
    )
    c.SetRequestTimeout(12 * time.Second)
    _ = c.Limit(&colly.LimitRule{DomainGlob: "*", RandomDelay: 500 * time.Millisecond, Parallelism: 2})
    c.OnRequest(func(r *colly.Request) {
        r.Headers.Set("Accept-Language", "en-US,en;q=0.9")
        r.Headers.Set("Cache-Control", "no-cache")
        r.Headers.Set("Pragma", "no-cache")
    })

    // On listing rows (best-effort; TCGPlayer DOM changes over time)
    c.OnHTML(".listing-item", func(e *colly.HTMLElement) {
        priceStr := strings.TrimSpace(e.ChildText(".listing-item__price"))
        condStr := strings.TrimSpace(e.ChildText(".listing-item__condition"))
        shipStr := strings.TrimSpace(e.ChildText(".listing-item__shipping"))
        href := e.ChildAttr("a", "href")
        if href != "" && !strings.HasPrefix(href, "http") {
            href = "https://www.tcgplayer.com" + href
        }

        cond := normalizeCondition(condStr)
        price := addShipping(cleanPrice(priceStr), shipStr)

        // Filter by language via text heuristics when provided
        langUp := strings.ToUpper(strings.TrimSpace(language))
        if langUp != "" {
            text := e.Text
            if langUp == "EN" || langUp == "ENGLISH" {
                if strings.Contains(strings.ToLower(text), "japanese") {
                    return
                }
            } else if langUp == "JP" || langUp == "JAPANESE" {
                if !strings.Contains(strings.ToLower(text), "japanese") {
                    return
                }
            }
        }

        items = append(items, CardPriceData{
            Source:    "TCGPlayer",
            Condition: cond,
            Price:     price,
            URL:       href,
            SaleDate:  time.Now().UTC().Format(time.RFC3339), // listing capture time
            Type:      "Listing",
            Language:  langUp,
        })
    })

    c.OnError(func(r *colly.Response, err error) {
        warnings = append(warnings, fmt.Sprintf("tcgplayer request failed: %v", err))
    })

    if err := c.Visit(searchURL); err != nil {
        warnings = append(warnings, fmt.Sprintf("tcgplayer visit error: %v", err))
    }

    // Keep up to perCondition lowest per condition category
    byCond := map[string][]CardPriceData{}
    for _, it := range items {
        byCond[it.Condition] = append(byCond[it.Condition], it)
    }
    var out []CardPriceData
    for cond, list := range byCond {
        _ = cond
        sort.Slice(list, func(i, j int) bool { return list[i].Price < list[j].Price })
        if perCondition > 0 && len(list) > perCondition {
            list = list[:perCondition]
        }
        out = append(out, list...)
    }
    // Also sort overall by price ascending for frontend convenience
    sort.Slice(out, func(i, j int) bool { return out[i].Price < out[j].Price })
    return out, warnings
}


