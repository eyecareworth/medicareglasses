// Package medicareglasses computes what Medicare Part B approves, and what a patient pays, for the pair of eyeglasses
// covered after a cataract surgery that implants an intraocular lens, by state, for 2026 and 2027.
//
// Part B covers one pair of glasses with standard frames, or one set of contact lenses, after each such surgery. The approved
// amount of the pair is one frame (HCPCS code V2020) plus two lenses, at the amounts CMS sets state by state in its DMEPOS fee schedule. Once the
// yearly deductible is met, the patient pays 20 percent.
//
// The amounts are embedded: 101 HCPCS Level II vision codes (V2020 to V2784) in 53 areas, read from the CMS files of
// October 2026 and January 2027. No network call. [Pair] adds the covered pair, [Amount] reads one code, and [Quote.Pay]
// applies the deductible still owed and the 20 percent share.
//
// The rules, the state table and their official sources are explained on
// https://eyecareworth.com/does-medicare-cover-glasses-after-cataract-surgery/ and the method on
// https://eyecareworth.com/methodology/
//
// These are fee schedule amounts, not store prices, and not a statement that Medicare covers an item for a given person.
// Upgraded frames cost more, and Medicare leaves that extra to the patient. Cost and coverage research, not medical advice.
package medicareglasses

import (
	_ "embed"
	"encoding/csv"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
)

//go:embed data/dmepos_v2.csv
var feesCSV string

//go:embed data/codes.csv
var codesCSV string

// Lens is the HCPCS code of a lens; any lens code of the fee schedule can be used.
type Lens string

// Common lens codes for plano to plus or minus 4.00 diopters.
const (
	SingleVision Lens = "V2100"
	Bifocal      Lens = "V2200"
	Trifocal     Lens = "V2300"
)

// Frames is the HCPCS code of standard frames.
const Frames = "V2020"

// CoinsurancePercent is the share of the approved amount left to the patient once the Part B deductible is met.
const CoinsurancePercent = 20

// Deductible is the yearly Medicare Part B deductible, in cents, by calendar year.
var Deductible = map[int]int64{2026: 28300, 2027: 29200}

// Source describes a CMS file.
type Source struct{ Title, URL, Effective string }

// Sources gives the CMS fee schedule file behind each year.
var Sources = map[int]Source{
	2026: {"CMS DMEPOS fee schedule, October 2026 (DME26-D)", "https://www.cms.gov/files/zip/dme26-d.zip", "2026-10-01"},
	2027: {"CMS DMEPOS fee schedule, January 2027 (DME27-A)", "https://www.cms.gov/files/zip/dme27.zip", "2027-01-01"},
}

// ErrNotFound is returned when the CMS file has no amount for the year, code or area asked.
var ErrNotFound = errors.New("medicareglasses: no amount in the CMS file for this year, code and area")

// ErrInput is returned for a negative deductible.
var ErrInput = errors.New("medicareglasses: the deductible still owed cannot be negative")

type key struct {
	year        int
	code, state string
}

var (
	once  sync.Once
	fees  map[key]int64
	descs map[string]string
)

func load() {
	once.Do(func() {
		fees, descs = map[key]int64{}, map[string]string{}
		for _, r := range rows(feesCSV) {
			y, err := strconv.Atoi(r[0])
			if err != nil {
				panic(err)
			}
			fees[key{y, r[1], r[2]}] = cents(r[3])
		}
		for _, r := range rows(codesCSV) {
			descs[r[0]] = r[1]
		}
	})
}

func rows(s string) [][]string {
	r, err := csv.NewReader(strings.NewReader(s)).ReadAll()
	if err != nil {
		panic(err)
	}
	return r[1:]
}

// cents reads a CMS amount such as "76.76" or "113.5" without floating point.
func cents(s string) int64 {
	whole, frac, _ := strings.Cut(s, ".")
	frac = (frac + "00")[:2]
	n, err := strconv.ParseInt(whole+frac, 10, 64)
	if err != nil {
		panic(err)
	}
	return n
}

// Amount returns the approved amount, in cents, of one HCPCS code in one area ("CA", "DC", "PR"...).
func Amount(year int, code, state string) (int64, error) {
	load()
	a, ok := fees[key{year, strings.ToUpper(code), strings.ToUpper(state)}]
	if !ok {
		return 0, fmt.Errorf("%w: %d %s %s", ErrNotFound, year, code, state)
	}
	return a, nil
}

// Describe returns the CMS description of a HCPCS Level II code.
func Describe(code string) string { load(); return descs[strings.ToUpper(code)] }

// Codes lists the HCPCS codes that carry an amount.
func Codes() []string {
	load()
	out := make([]string, 0, len(descs))
	for c := range descs {
		out = append(out, c)
	}
	sort.Strings(out)
	return out
}

// States lists the 53 areas of the fee schedule: 50 states, DC, Puerto Rico and the U.S. Virgin Islands.
func States() []string {
	load()
	var out []string
	for k := range fees {
		if k.year == 2027 && k.code == Frames {
			out = append(out, k.state)
		}
	}
	sort.Strings(out)
	return out
}

// Quote is the approved amount of a covered pair, in cents.
type Quote struct {
	Year        int
	State       string
	Lens        Lens
	FramesCents int64 // one standard frame
	LensCents   int64 // one lens
	TotalCents  int64 // frame plus two lenses
	Source      Source
}

// Pair returns the approved amount of standard frames plus two lenses of the same code.
func Pair(year int, state string, lens Lens) (Quote, error) {
	f, err := Amount(year, Frames, state)
	if err != nil {
		return Quote{}, err
	}
	l, err := Amount(year, string(lens), state)
	if err != nil {
		return Quote{}, err
	}
	return Quote{Year: year, State: strings.ToUpper(state), Lens: lens, FramesCents: f, LensCents: l, TotalCents: f + 2*l, Source: Sources[year]}, nil
}

// Pay returns what the patient pays, in cents, given the part of the Part B deductible still owed this year (0 when it is
// already met). The deductible applies first, to the frames and then to the lenses; the 20 percent share is rounded to the
// cent on each of the two lines.
func (q Quote) Pay(deductibleOwedCents int64) (int64, error) {
	if deductibleOwedCents < 0 {
		return 0, ErrInput
	}
	var pay int64
	left := deductibleOwedCents
	for _, line := range []int64{q.FramesCents, 2 * q.LensCents} {
		d := left
		if d > line {
			d = line
		}
		left -= d
		pay += d + ((line-d)*CoinsurancePercent+50)/100
	}
	return pay, nil
}
