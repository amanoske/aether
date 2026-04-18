package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/amanoske/aether/calculator"
	"github.com/amanoske/aether/display"
	"github.com/amanoske/aether/models"
)

func main() {
	from   := flag.String("from", "", "Origin airport code (e.g. JFK)")
	to     := flag.String("to", "", "Destination airport code (e.g. LHR)")
	airline := flag.String("airline", "", "Operating airline (e.g. United)")
	cabin  := flag.String("cabin", "economy", "Cabin class: economy, business, or first")
	price  := flag.Int("price", 0, "One-way cash price in dollars (e.g. 4500)")
	rt     := flag.Bool("rt", false, "Round trip?")
	flag.Parse()

	if *from == "" || *to == "" || *airline == "" {
		fmt.Fprintln(os.Stderr, "error: -from, -to, and -airline are required")
		flag.Usage()
		os.Exit(1)
	}

	var cabinClass models.CabinClass
	switch strings.ToLower(*cabin) {
	case "business":
		cabinClass = models.Business
	case "first":
		cabinClass = models.First
	case "economy", "":
		cabinClass = models.Economy
	default:
		fmt.Fprintf(os.Stderr, "error: unknown cabin class %q (use economy, business, or first)\n", *cabin)
		os.Exit(1)
	}

	itin := models.Itinerary{
		Origin:         *from,
		Destination:    *to,
		Airline:        *airline,
		Cabin:          cabinClass,
		CashPriceCents: *price * 100,
		RoundTrip:      *rt,
	}

	options := calculator.FindRedemptions(itin)

	tripType := "one-way"
	if *rt {
		tripType = "round trip"
	}
	desc := fmt.Sprintf("%s → %s on %s (%s %s, $%d cash)",
		strings.ToUpper(*from), strings.ToUpper(*to), *airline, cabinClass, tripType, *price)

	display.PrintResults(desc, options)
}
