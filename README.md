# medicareglasses

What Medicare Part B approves, and what the patient pays, for the pair of eyeglasses covered after a cataract surgery with an
intraocular lens. By state, for 2026 and 2027. Go library and command, no network call.

```
go install github.com/eyecareworth/medicareglasses/cmd/medicareglasses@latest

$ medicareglasses -state CA -year 2027
CA, 2027, lens V2100
  standard frames        $104.91
  two lenses             $98.32
  Medicare-approved pair $203.23
  you pay                $40.64 (deductible still owed: $0.00 of $292.00)
```

```go
q, err := medicareglasses.Pair(2027, "HI", medicareglasses.Bifocal)
pay, err := q.Pay(medicareglasses.Deductible[2027]) // whole deductible still owed, in cents
```

## What it knows

- 101 HCPCS Level II vision codes (frames, lenses, contact lenses, prosthetic eyes) in 53 areas: 50 states, DC, Puerto Rico and
  the U.S. Virgin Islands, for October 2026 and January 2027.
- The covered pair: one standard frame (V2020) plus two lenses of the same code.
- The Part B deductible ($283 in 2026, $292 in 2027) and the 20 percent share, rounded to the cent on the frames and on the lenses.

Page with the rules, the full state table and the official sources:
<https://eyecareworth.com/does-medicare-cover-glasses-after-cataract-surgery/>. Method: <https://eyecareworth.com/methodology/>.

## Limits

- Fee schedule amounts, not store prices. Upgraded frames cost more, and Medicare leaves the extra to the patient.
- An amount in the file does not mean Medicare covers the item for a given person.
- The share assumes a supplier that participates in Medicare: Medicare.gov says it only pays for glasses from such a supplier.
- Non-rural column of the CMS file. Medicare Advantage plans and supplements change the share.
- CMS can replace its file during the year: check `Sources` for the version embedded here.
- For a lookup of every medical equipment code, or for doctor fees, other tools go further, for example the CMS fee schedule files
  themselves or the pricing servers published on npm.

## Tests

`go test ./...` compares every 2026 area and both common lens types with amounts computed by a separate cost-sharing engine.

Code: MIT licence. Data: see [DATA_NOTICE.md](DATA_NOTICE.md).
