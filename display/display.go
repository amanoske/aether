package display

import (
	"fmt"
	"strings"

	"github.com/amanoske/aether/models"
)

const (
	colCard    = 32
	colPartner = 28
	colMiles   = 16
	colCPM     = 14
)

func header() string {
	return fmt.Sprintf("%-*s %-*s %*s %*s",
		colCard, "CARD",
		colPartner, "TRANSFER PARTNER",
		colMiles, "MILES REQ",
		colCPM, "CPM",
	)
}

func separator() string {
	return strings.Repeat("-", colCard+1+colPartner+1+colMiles+1+colCPM)
}

// PrintResults prints a formatted table of redemption options to stdout.
func PrintResults(itinDesc string, options []models.RedemptionOption) {
	fmt.Printf("\nRedemption options for: %s\n", itinDesc)
	fmt.Println(separator())
	fmt.Println(header())
	fmt.Println(separator())

	if len(options) == 0 {
		fmt.Println("No matching award rates found.")
		fmt.Println(separator())
		return
	}

	for _, opt := range options {
		fmt.Printf("%-*s %-*s %*s %*.2fc\n",
			colCard, truncate(opt.CardName, colCard),
			colPartner, truncate(opt.TransferPartner, colPartner),
			colMiles, formatMiles(opt.MilesRequired),
			colCPM-1, opt.CentsPerMile,
		)
		if opt.Notes != "" {
			fmt.Printf("  %s\n", opt.Notes)
		}
	}

	fmt.Println(separator())
}

func formatMiles(m int) string {
	// Insert comma separator for readability.
	s := fmt.Sprintf("%d", m)
	if len(s) <= 3 {
		return s
	}
	var result []byte
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			result = append(result, ',')
		}
		result = append(result, byte(c))
	}
	return string(result)
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-1] + "…"
}
