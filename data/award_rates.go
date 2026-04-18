package data

import "github.com/amanoske/aether/models"

// AwardRate describes a single credit card program's award chart entry for a
// specific airline, route type, and cabin class.
type AwardRate struct {
	ProgramName     string
	Cards           []string // cards that earn this currency
	TransferPartner string   // the airline partner miles are transferred to
	Airlines        []string // airline(s) this rate applies to (IATA name)
	RouteTypes      []models.RouteType
	EconomyMiles    int
	BusinessMiles   int
	FirstMiles      int
	Notes           string
}

// SampleAwardRates contains realistic award chart data for major transferable
// points programs across common airline partners and route types.
var SampleAwardRates = []AwardRate{
	{
		ProgramName:     "Chase Ultimate Rewards",
		Cards:           []string{"Chase Sapphire Reserve", "Chase Sapphire Preferred", "Chase Ink Business Preferred"},
		TransferPartner: "United MileagePlus",
		Airlines:        []string{"United"},
		RouteTypes:      []models.RouteType{models.Domestic, models.Transatlantic, models.Transpacific, models.LatinAmerica},
		EconomyMiles:    12500,
		BusinessMiles:   35000,
		FirstMiles:      60000,
		Notes:           "1:1 transfer to United; saver awards at these rates",
	},
	{
		ProgramName:     "Chase Ultimate Rewards",
		Cards:           []string{"Chase Sapphire Reserve", "Chase Sapphire Preferred", "Chase Ink Business Preferred"},
		TransferPartner: "British Airways Avios",
		Airlines:        []string{"American", "Alaska", "Iberia"},
		RouteTypes:      []models.RouteType{models.Domestic, models.Transatlantic},
		EconomyMiles:    9000,
		BusinessMiles:   50000,
		FirstMiles:      85000,
		Notes:           "Distance-based Avios; short-haul domestic can be as low as 7,500",
	},
	{
		ProgramName:     "Amex Membership Rewards",
		Cards:           []string{"Amex Platinum", "Amex Gold", "Amex Green", "Amex Business Platinum"},
		TransferPartner: "Delta SkyMiles",
		Airlines:        []string{"Delta"},
		RouteTypes:      []models.RouteType{models.Domestic, models.Transatlantic, models.Transpacific, models.LatinAmerica},
		EconomyMiles:    15000,
		BusinessMiles:   50000,
		FirstMiles:      70000,
		Notes:           "1:1 transfer; Delta has dynamic pricing — rates are representative",
	},
	{
		ProgramName:     "Amex Membership Rewards",
		Cards:           []string{"Amex Platinum", "Amex Gold", "Amex Green", "Amex Business Platinum"},
		TransferPartner: "Air Canada Aeroplan",
		Airlines:        []string{"United", "Lufthansa", "Air Canada"},
		RouteTypes:      []models.RouteType{models.Domestic, models.Transatlantic, models.Transpacific},
		EconomyMiles:    15000,
		BusinessMiles:   35000,
		FirstMiles:      55000,
		Notes:           "1:1 transfer; Aeroplan distance-based chart; no fuel surcharges on partner awards",
	},
	{
		ProgramName:     "Amex Membership Rewards",
		Cards:           []string{"Amex Platinum", "Amex Gold", "Amex Business Platinum"},
		TransferPartner: "ANA Mileage Club",
		Airlines:        []string{"United", "Lufthansa", "ANA"},
		RouteTypes:      []models.RouteType{models.Transpacific, models.Transatlantic},
		EconomyMiles:    22000,
		BusinessMiles:   43000,
		FirstMiles:      55000,
		Notes:           "1:1 transfer; ANA round-the-world awards available; very low first-class rates",
	},
	{
		ProgramName:     "Capital One Miles",
		Cards:           []string{"Capital One Venture X", "Capital One Venture", "Capital One Spark Miles"},
		TransferPartner: "Turkish Miles&Smiles",
		Airlines:        []string{"United", "Lufthansa", "Singapore Airlines"},
		RouteTypes:      []models.RouteType{models.Transatlantic, models.Transpacific},
		EconomyMiles:    12500,
		BusinessMiles:   45000,
		FirstMiles:      67500,
		Notes:           "2:1.5 transfer ratio to Turkish; great value on Star Alliance partners",
	},
	{
		ProgramName:     "Capital One Miles",
		Cards:           []string{"Capital One Venture X", "Capital One Venture"},
		TransferPartner: "Air Canada Aeroplan",
		Airlines:        []string{"United", "Air Canada", "Lufthansa"},
		RouteTypes:      []models.RouteType{models.Domestic, models.Transatlantic, models.Transpacific},
		EconomyMiles:    15000,
		BusinessMiles:   35000,
		FirstMiles:      55000,
		Notes:           "1:1 transfer; flexible Aeroplan routing rules",
	},
	{
		ProgramName:     "Citi ThankYou",
		Cards:           []string{"Citi Strata Premier", "Citi Prestige"},
		TransferPartner: "Turkish Miles&Smiles",
		Airlines:        []string{"United", "American", "Lufthansa"},
		RouteTypes:      []models.RouteType{models.Domestic, models.Transatlantic, models.Transpacific},
		EconomyMiles:    10000,
		BusinessMiles:   45000,
		FirstMiles:      67500,
		Notes:           "1:1 transfer to Turkish; Star Alliance economy sweet spot",
	},
	{
		ProgramName:     "Citi ThankYou",
		Cards:           []string{"Citi Strata Premier", "Citi Prestige"},
		TransferPartner: "Virgin Atlantic Flying Club",
		Airlines:        []string{"Delta", "United", "ANA"},
		RouteTypes:      []models.RouteType{models.Transatlantic, models.Transpacific},
		EconomyMiles:    20000,
		BusinessMiles:   50000,
		FirstMiles:      60000,
		Notes:           "1:1 transfer; Virgin Atlantic partners with Delta and ANA",
	},
	{
		ProgramName:     "Bilt Rewards",
		Cards:           []string{"Bilt Mastercard"},
		TransferPartner: "United MileagePlus",
		Airlines:        []string{"United"},
		RouteTypes:      []models.RouteType{models.Domestic, models.Transatlantic, models.Transpacific, models.LatinAmerica},
		EconomyMiles:    12500,
		BusinessMiles:   35000,
		FirstMiles:      60000,
		Notes:           "1:1 transfer; earn points on rent; same United saver rates",
	},
	{
		ProgramName:     "Bilt Rewards",
		Cards:           []string{"Bilt Mastercard"},
		TransferPartner: "World of Hyatt",
		Airlines:        []string{"American", "Alaska"},
		RouteTypes:      []models.RouteType{models.Domestic, models.Transatlantic},
		EconomyMiles:    9000,
		BusinessMiles:   40000,
		FirstMiles:      70000,
		Notes:           "1:1 transfer via Hyatt's airline partners; limited availability",
	},
	{
		ProgramName:     "Amex Membership Rewards",
		Cards:           []string{"Amex Platinum", "Amex Gold", "Amex Business Platinum"},
		TransferPartner: "Singapore KrisFlyer",
		Airlines:        []string{"Singapore Airlines", "United"},
		RouteTypes:      []models.RouteType{models.Transpacific, models.Transatlantic},
		EconomyMiles:    17500,
		BusinessMiles:   62500,
		FirstMiles:      86000,
		Notes:           "1:1 transfer; Singapore Suites first class among best in world",
	},
}
