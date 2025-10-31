package main

import "time"

// CardPriceData represents a single sale or listing found.
// All prices are normalized to USD and include shipping when available.
type CardPriceData struct {
    Source       string  `json:"source"`                 // e.g., "eBay", "TCGPlayer"
    Condition    string  `json:"condition"`              // Normalized: M, NM, LP, MP, HP, D
    Price        float64 `json:"price"`                 // USD, includes shipping
    URL          string  `json:"url"`
    SaleDate     string  `json:"sale_date"`             // RFC3339 timestamp (UTC)
    Type         string  `json:"type"`                  // "Sale" or "Listing"
    GradeCompany string  `json:"grade_company,omitempty"` // e.g., PSA, BGS, CGC, SGC, ACE
    Grade        string  `json:"grade,omitempty"`        // e.g., "10", "9.5", "Authentic"
    Language     string  `json:"language,omitempty"`     // e.g., EN, JP
}

// CardResult represents the aggregate data for a single card query.
type CardResult struct {
    CardName        string          `json:"card_name"`
    Grade           string          `json:"grade,omitempty"`    // Optional grade filter from query (user intent)
    Language        string          `json:"language,omitempty"` // Optional language filter from query
    Set             string          `json:"set,omitempty"`      // Optional set filter from query
    QueryTime       time.Time       `json:"query_time"`         // RFC3339 timestamp (UTC)
    Last5Sales      []CardPriceData `json:"last_5_sales"`
    CurrentListings []CardPriceData `json:"current_listings"`
    IsFromCache     bool            `json:"is_from_cache"`
    Warnings        []string        `json:"warnings,omitempty"`
    Stats           *ResultStats    `json:"stats,omitempty"`
}

// ResultStats provides simple summary statistics for quick decision-making.
type ResultStats struct {
    MedianLast5   float64 `json:"median_last_5,omitempty"`
    LowestListing float64 `json:"lowest_listing,omitempty"`
}


