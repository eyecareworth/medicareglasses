// Command medicareglasses prints what Medicare Part B approves for the pair of glasses covered after a cataract surgery, and
// what the patient pays, in one state.
//
//	medicareglasses -state CA                          single vision pair, 2027, deductible met
//	medicareglasses -state HI -lens bifocal -owed 292  bifocal pair, whole deductible still owed
//	medicareglasses -state TX -code V2531              one HCPCS code
//
// Background and sources: https://eyecareworth.com/does-medicare-cover-glasses-after-cataract-surgery/
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"strings"

	mg "github.com/eyecareworth/medicareglasses"
)

func usd(c int64) string { return fmt.Sprintf("$%d.%02d", c/100, c%100) }

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

func main() {
	state := flag.String("state", "", "area: a state, DC, PR or VI (required)")
	year := flag.Int("year", 2027, "2026 or 2027")
	lens := flag.String("lens", "single", "single, bifocal, trifocal, or a HCPCS lens code")
	owed := flag.Float64("owed", 0, "part of the Part B deductible still owed this year, in dollars")
	code := flag.String("code", "", "print the amount of one HCPCS code instead of the pair")
	asJSON := flag.Bool("json", false, "JSON output, amounts in cents")
	flag.Parse()
	if *state == "" || flag.NArg() > 0 {
		flag.Usage()
		os.Exit(2)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if *code != "" {
		a, err := mg.Amount(*year, *code, *state)
		if err != nil {
			fail(err)
		}
		if *asJSON {
			_ = enc.Encode(map[string]any{"year": *year, "state": strings.ToUpper(*state), "code": strings.ToUpper(*code), "description": mg.Describe(*code), "amount_cents": a, "source": mg.Sources[*year]})
			return
		}
		fmt.Printf("%s %s, %d: %s\n%s\n", strings.ToUpper(*code), strings.ToUpper(*state), *year, usd(a), mg.Describe(*code))
		fmt.Println("Source:", mg.Sources[*year].Title, mg.Sources[*year].URL)
		return
	}
	l := mg.Lens(strings.ToUpper(*lens))
	switch strings.ToLower(*lens) {
	case "single":
		l = mg.SingleVision
	case "bifocal":
		l = mg.Bifocal
	case "trifocal":
		l = mg.Trifocal
	}
	q, err := mg.Pair(*year, *state, l)
	if err != nil {
		fail(err)
	}
	pay, err := q.Pay(int64(math.Round(*owed * 100)))
	if err != nil {
		fail(err)
	}
	if *asJSON {
		_ = enc.Encode(map[string]any{"quote": q, "deductible_owed_cents": int64(math.Round(*owed * 100)), "you_pay_cents": pay})
		return
	}
	fmt.Printf("%s, %d, lens %s\n", q.State, q.Year, q.Lens)
	fmt.Printf("  standard frames        %s\n  two lenses             %s\n  Medicare-approved pair %s\n", usd(q.FramesCents), usd(2*q.LensCents), usd(q.TotalCents))
	fmt.Printf("  you pay                %s (deductible still owed: %s of %s)\n", usd(pay), usd(int64(math.Round(*owed*100))), usd(mg.Deductible[q.Year]))
	fmt.Println("Fee schedule amounts, not store prices. Source:", q.Source.Title, q.Source.URL)
}
