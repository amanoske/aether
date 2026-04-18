package models

// CabinClass represents the class of service for a flight.
type CabinClass string

const (
	Economy  CabinClass = "economy"
	Business CabinClass = "business"
	First    CabinClass = "first"
)

// RouteType classifies a flight route for award chart matching.
type RouteType string

const (
	Domestic      RouteType = "domestic"
	Transatlantic RouteType = "transatlantic"
	Transpacific  RouteType = "transpacific"
	LatinAmerica  RouteType = "latin"
)

// Itinerary holds the details of a flight the user wants to price in miles.
type Itinerary struct {
	Origin         string
	Destination    string
	Airline        string
	Cabin          CabinClass
	CashPriceCents int // one-way cash price in cents
	RoundTrip      bool
}

// RedemptionOption is a single award redemption possibility for an itinerary.
type RedemptionOption struct {
	CardName        string
	ProgramName     string
	MilesRequired   int
	TransferPartner string
	CentsPerMile    float64
	Notes           string
}
