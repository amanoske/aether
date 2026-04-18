package calculator

import (
	"sort"
	"strings"

	"github.com/amanoske/aether/data"
	"github.com/amanoske/aether/models"
)

// routeType infers the RouteType from origin/destination airport codes.
// This is a simplified heuristic based on common hub airports.
func routeType(origin, destination string) models.RouteType {
	transatlantic := map[string]bool{
		"LHR": true, "CDG": true, "FRA": true, "AMS": true, "MAD": true,
		"FCO": true, "ZRH": true, "MUC": true, "BCN": true, "DUB": true,
		"CPH": true, "ARN": true, "OSL": true, "HEL": true, "VIE": true,
		"LIS": true, "ATH": true, "IST": true, "TLV": true,
	}
	transpacific := map[string]bool{
		"NRT": true, "HND": true, "ICN": true, "PEK": true, "PVG": true,
		"HKG": true, "SIN": true, "BKK": true, "SYD": true, "MEL": true,
		"AKL": true, "MNL": true, "KUL": true, "CGK": true,
	}
	latin := map[string]bool{
		"GRU": true, "BOG": true, "LIM": true, "SCL": true, "EZE": true,
		"MEX": true, "PTY": true, "MDE": true, "UIO": true, "CUN": true,
	}

	for _, iata := range []string{strings.ToUpper(origin), strings.ToUpper(destination)} {
		if transatlantic[iata] {
			return models.Transatlantic
		}
		if transpacific[iata] {
			return models.Transpacific
		}
		if latin[iata] {
			return models.LatinAmerica
		}
	}
	return models.Domestic
}

// containsString checks whether a slice contains the given string (case-insensitive).
func containsString(slice []string, target string) bool {
	target = strings.ToLower(target)
	for _, s := range slice {
		if strings.ToLower(s) == target {
			return true
		}
	}
	return false
}

// containsRouteType checks whether a RouteType slice contains the given type.
func containsRouteType(slice []models.RouteType, target models.RouteType) bool {
	for _, r := range slice {
		if r == target {
			return true
		}
	}
	return false
}

// milesForCabin returns the award miles for a given cabin class from an AwardRate.
func milesForCabin(rate data.AwardRate, cabin models.CabinClass) int {
	switch cabin {
	case models.Business:
		return rate.BusinessMiles
	case models.First:
		return rate.FirstMiles
	default:
		return rate.EconomyMiles
	}
}

// FindRedemptions matches award rates against the itinerary and returns
// RedemptionOptions sorted by cents-per-mile descending (best value first).
func FindRedemptions(itin models.Itinerary) []models.RedemptionOption {
	route := routeType(itin.Origin, itin.Destination)

	var results []models.RedemptionOption

	for _, rate := range data.SampleAwardRates {
		if !containsString(rate.Airlines, itin.Airline) {
			continue
		}
		if !containsRouteType(rate.RouteTypes, route) {
			continue
		}

		miles := milesForCabin(rate, itin.Cabin)
		if itin.RoundTrip {
			miles *= 2
		}

		cashCents := itin.CashPriceCents
		if itin.RoundTrip {
			cashCents *= 2
		}

		cpm := float64(cashCents) / float64(miles) / 100.0

		results = append(results, models.RedemptionOption{
			CardName:        rate.Cards[0], // show the primary / most popular card
			ProgramName:     rate.ProgramName,
			MilesRequired:   miles,
			TransferPartner: rate.TransferPartner,
			CentsPerMile:    cpm,
			Notes:           rate.Notes,
		})
	}

	// Sort by CPM descending — highest value redemption first.
	sort.Slice(results, func(i, j int) bool {
		return results[i].CentsPerMile > results[j].CentsPerMile
	})

	return results
}
