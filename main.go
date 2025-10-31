package main

import (
    "encoding/json"
    "log"
    "net/http"
    "os"
    "strconv"
    "sync"
    "time"
)

const (
    defaultDBPath      = "pokedex.db"
    defaultCacheTTL    = 5 * time.Minute
    defaultServerAddr  = ":8080"
)

func main() {
    if err := initDB(defaultDBPath); err != nil {
        log.Fatalf("failed to init db: %v", err)
    }

    mux := http.NewServeMux()
    mux.HandleFunc("/api/v1/price", handlePriceLookup)
    mux.HandleFunc("/api/v1/history", handleHistory)

    addr := getenv("SERVER_ADDR", defaultServerAddr)
    srv := &http.Server{Addr: addr, Handler: withCORS(mux)}
    log.Printf("server listening on %s", addr)
    if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
        log.Fatalf("server error: %v", err)
    }
}

func withCORS(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Access-Control-Allow-Origin", "*")
        w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
        w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
        if r.Method == http.MethodOptions {
            w.WriteHeader(http.StatusNoContent)
            return
        }
        next.ServeHTTP(w, r)
    })
}

func getenv(key string, def string) string {
    if v := os.Getenv(key); v != "" {
        return v
    }
    return def
}

func cacheTTL() time.Duration {
    if s := os.Getenv("CACHE_TTL_SECONDS"); s != "" {
        if n, err := strconv.Atoi(s); err == nil && n > 0 {
            return time.Duration(n) * time.Second
        }
    }
    return defaultCacheTTL
}

func handlePriceLookup(w http.ResponseWriter, r *http.Request) {
    q := r.URL.Query()
    card := q.Get("card")
    if card == "" {
        http.Error(w, "missing card query param", http.StatusBadRequest)
        return
    }
    grade := q.Get("grade")
    language := q.Get("language")
    setCode := q.Get("set")

    key := buildCacheKey(card, grade, language, setCode)
    if cached, ok, err := getCache(key, cacheTTL()); err == nil && ok {
        cached.IsFromCache = true
        writeJSON(w, cached)
        return
    }

    var (
        wg       sync.WaitGroup
        mu       sync.Mutex
        warnings []string
        sales    []CardPriceData
        listings []CardPriceData
    )

    wg.Add(2)
    go func() {
        defer wg.Done()
        s, wns := scrapeEbaySold(card, grade, language, 5)
        mu.Lock()
        sales = s
        warnings = append(warnings, wns...)
        mu.Unlock()
    }()
    go func() {
        defer wg.Done()
        l, wns := scrapeTCGPlayerListings(card, language, 5)
        mu.Lock()
        listings = l
        warnings = append(warnings, wns...)
        mu.Unlock()
    }()
    wg.Wait()

    // Build stats
    var saleVals []float64
    for _, s := range sales {
        saleVals = append(saleVals, s.Price)
    }
    var listVals []float64
    for _, l := range listings {
        listVals = append(listVals, l.Price)
    }
    stats := &ResultStats{MedianLast5: median(saleVals), LowestListing: lowest(listVals)}

    res := CardResult{
        CardName:        card,
        Grade:           grade,
        Language:        language,
        Set:             setCode,
        QueryTime:       time.Now().UTC(),
        Last5Sales:      sales,
        CurrentListings: listings,
        IsFromCache:     false,
        Warnings:        warnings,
        Stats:           stats,
    }

    // Ensure empty arrays instead of null in JSON
    if res.Last5Sales == nil {
        res.Last5Sales = make([]CardPriceData, 0)
    }
    if res.CurrentListings == nil {
        res.CurrentListings = make([]CardPriceData, 0)
    }

    // store cache (best-effort)
    _ = storeCache(key, res)
    // append historical sales (best-effort)
    insertHistoricalSales(key, sales)

    // basic debug log of counts
    log.Printf("scrape completed: sales=%d listings=%d warnings=%d", len(sales), len(listings), len(warnings))

    writeJSON(w, res)
}

func handleHistory(w http.ResponseWriter, r *http.Request) {
    q := r.URL.Query()
    card := q.Get("card")
    if card == "" {
        http.Error(w, "missing card query param", http.StatusBadRequest)
        return
    }
    grade := q.Get("grade")
    language := q.Get("language")
    setCode := q.Get("set")
    key := buildCacheKey(card, grade, language, setCode)

    var since *time.Time
    if tf := q.Get("timeframe"); tf != "" {
        // e.g., 90d, 30d, 1y
        d, err := parseTimeframe(tf)
        if err == nil {
            t := time.Now().Add(-d)
            since = &t
        }
    }
    items, err := queryHistoricalSales(key, since, 500)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    writeJSON(w, items)
}

func writeJSON(w http.ResponseWriter, v any) {
    w.Header().Set("Content-Type", "application/json")
    enc := json.NewEncoder(w)
    enc.SetEscapeHTML(false)
    _ = enc.Encode(v)
}

func parseTimeframe(s string) (time.Duration, error) {
    if len(s) < 2 {
        return 0, http.ErrNotSupported
    }
    unit := s[len(s)-1]
    numStr := s[:len(s)-1]
    n, err := strconv.Atoi(numStr)
    if err != nil || n <= 0 {
        return 0, err
    }
    switch unit {
    case 'd':
        return time.Duration(n) * 24 * time.Hour, nil
    case 'w':
        return time.Duration(n) * 7 * 24 * time.Hour, nil
    case 'm':
        return time.Duration(n) * 30 * 24 * time.Hour, nil
    case 'y':
        return time.Duration(n) * 365 * 24 * time.Hour, nil
    default:
        return 0, http.ErrNotSupported
    }
}


