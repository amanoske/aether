# Aether

Aether is a Go CLI tool that finds the best credit card miles redemption options for a given flight itinerary. You provide a route, airline, cabin class, and cash price — Aether matches the itinerary against real award charts from major transferable points programs and ranks the results by cents-per-mile so you can see which redemption stretches your points the furthest.

## Supported programs

| Program | Example cards |
|---|---|
| Chase Ultimate Rewards | Sapphire Reserve, Sapphire Preferred, Ink Business Preferred |
| Amex Membership Rewards | Platinum, Gold, Green, Business Platinum |
| Capital One Miles | Venture X, Venture, Spark Miles |
| Citi ThankYou | Strata Premier, Prestige |
| Bilt Rewards | Bilt Mastercard |

Award rates cover United MileagePlus, Air Canada Aeroplan, Delta SkyMiles, ANA Mileage Club, British Airways Avios, Turkish Miles&Smiles, Virgin Atlantic Flying Club, and Singapore KrisFlyer.

## Installation

```bash
git clone https://github.com/amanoske/aether.git
cd aether
go build -o aether .
```

## Usage

```
aether -from <IATA> -to <IATA> -airline <name> -cabin <class> -price <dollars> [-rt]
```

| Flag | Description | Default |
|---|---|---|
| `-from` | Origin airport code (e.g. `JFK`) | required |
| `-to` | Destination airport code (e.g. `LHR`) | required |
| `-airline` | Operating airline (e.g. `United`) | required |
| `-cabin` | Cabin class: `economy`, `business`, or `first` | `economy` |
| `-price` | One-way cash price in dollars | `0` |
| `-rt` | Round trip (doubles miles and cash price) | `false` |

### Examples

**One-way JFK → LHR on United in business class at $4,500:**
```bash
aether -from JFK -to LHR -airline United -cabin business -price 4500
```

**Round-trip LAX → NRT on United in economy at $1,200:**
```bash
aether -from LAX -to NRT -airline United -cabin economy -price 1200 -rt
```

### Sample output

```
Redemption options for: JFK → LHR on United (business one-way, $4500 cash)
---------------------------------------------------------------------------------------------
CARD                             TRANSFER PARTNER                    MILES REQ            CPM
---------------------------------------------------------------------------------------------
Chase Sapphire Reserve           United MileagePlus                     35,000          0.13c
  1:1 transfer to United; saver awards at these rates
Amex Platinum                    Air Canada Aeroplan                    35,000          0.13c
  1:1 transfer; Aeroplan distance-based chart; no fuel surcharges on partner awards
...
```

Results are sorted by cents-per-mile (CPM) descending — the highest CPM options appear first because they represent the greatest value extracted per mile redeemed.

## Project structure

```
aether/
├── main.go              # CLI entry point and flag parsing
├── models/              # Itinerary and RedemptionOption types
├── data/                # Award rate data for each program and partner
├── calculator/          # Matching and CPM calculation logic
└── display/             # Formatted table output
```

## How CPM is calculated

```
CPM = (cash price in cents) / (miles required) / 100
```

For round trips, both the cash price and miles required are doubled before the calculation. A higher CPM means you're getting more value from each mile — a CPM above 1.5¢ is generally considered a good redemption for transferable points.
