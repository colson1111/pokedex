package main

import (
    "math"
    "net/http"
    "regexp"
    "sort"
    "strconv"
    "strings"
    "time"
)

var (
    currencyRe   = regexp.MustCompile(`[A-Z]{0,3}\s*\$?\s*([0-9]{1,3}(?:,[0-9]{3})*(?:\.[0-9]{1,2})?|[0-9]+(?:\.[0-9]{1,2})?)`)
    rangeSepRe   = regexp.MustCompile(`\s*(?:to|-)\s*`)
    whitespaceRe = regexp.MustCompile(`\s+`)
)

// cleanPrice parses a price string (possibly a range) into a float64 USD value.
// If a range is present, it returns the lower bound. It ignores currency code
// and assumes USD normalization upstream.
func cleanPrice(priceStr string) float64 {
    s := strings.TrimSpace(priceStr)
    if s == "" {
        return 0
    }
    parts := rangeSepRe.Split(s, -1)
    if len(parts) > 0 {
        s = parts[0]
    }
    match := currencyRe.FindStringSubmatch(s)
    if len(match) < 2 {
        return 0
    }
    numeric := strings.ReplaceAll(match[1], ",", "")
    v, err := strconv.ParseFloat(numeric, 64)
    if err != nil {
        return 0
    }
    return v
}

// addShipping adds parsed shipping to the base price.
func addShipping(base float64, shippingStr string) float64 {
    s := strings.ToLower(strings.TrimSpace(shippingStr))
    if s == "" || strings.Contains(s, "free") {
        return base
    }
    ship := cleanPrice(s)
    if ship <= 0 {
        return base
    }
    return base + ship
}

// normalizeCondition maps various condition strings into the canonical set.
// Canonical: M, NM, LP, MP, HP, D
func normalizeCondition(cond string) string {
    c := strings.ToLower(whitespaceRe.ReplaceAllString(strings.TrimSpace(cond), " "))
    switch {
    case c == "m" || strings.Contains(c, "mint") && !strings.Contains(c, "near"):
        return "M"
    case strings.HasPrefix(c, "nm") || strings.Contains(c, "near mint"):
        return "NM"
    case strings.HasPrefix(c, "lp") || strings.Contains(c, "lightly played"):
        return "LP"
    case strings.HasPrefix(c, "mp") || strings.Contains(c, "moderately played"):
        return "MP"
    case strings.HasPrefix(c, "hp") || strings.Contains(c, "heavily played"):
        return "HP"
    case strings.HasPrefix(c, "d") || strings.Contains(c, "damaged"):
        return "D"
    default:
        return strings.ToUpper(c)
    }
}

// parseGrade tries to extract the grading company and grade value from text.
// Returns company and grade; if not found, both are empty.
func parseGrade(text string) (string, string) {
    t := strings.ToUpper(text)
    companies := []string{"PSA", "BGS", "CGC", "SGC", "ACE"}
    var company string
    for _, c := range companies {
        if strings.Contains(t, c) {
            company = c
            break
        }
    }
    // Find grade like 10, 9.5, 9, AUTHENTIC
    grade := ""
    if strings.Contains(t, "AUTHENTIC") {
        grade = "AUTHENTIC"
    } else {
        // Look for number 1-10 with optional .5
        re := regexp.MustCompile(`\b(10|[1-9](?:\.[05])?)\b`)
        if m := re.FindStringSubmatch(t); len(m) > 1 {
            grade = m[1]
        }
    }
    return company, grade
}

// buildCacheKey constructs a stable key incorporating disambiguators.
func buildCacheKey(card, grade, language, set string) string {
    parts := []string{
        strings.ToLower(strings.TrimSpace(card)),
        strings.ToUpper(strings.TrimSpace(grade)),
        strings.ToUpper(strings.TrimSpace(language)),
        strings.ToUpper(strings.TrimSpace(set)),
    }
    return strings.Join(parts, "|")
}

// median computes the median of a slice; returns 0 for empty.
func median(values []float64) float64 {
    if len(values) == 0 {
        return 0
    }
    vv := append([]float64(nil), values...)
    sort.Float64s(vv)
    n := len(vv)
    mid := n / 2
    if n%2 == 1 {
        return vv[mid]
    }
    return (vv[mid-1] + vv[mid]) / 2
}

// lowest returns the lowest positive value or 0 if none.
func lowest(values []float64) float64 {
    min := math.MaxFloat64
    found := false
    for _, v := range values {
        if v > 0 && v < min {
            min = v
            found = true
        }
    }
    if !found {
        return 0
    }
    return min
}

// newHTTPClient returns an http.Client with sane timeouts.
func newHTTPClient() *http.Client {
    return &http.Client{Timeout: 10 * time.Second}
}


