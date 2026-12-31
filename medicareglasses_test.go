package medicareglasses

import (
	"encoding/json"
	"errors"
	"math"
	"os"
	"regexp"
	"testing"
)

type oracle struct {
	Y2026 map[string]map[string][3]float64 `json:"2026"`
	Cont  map[string]map[string]float64    `json:"2027_continental"`
}

func read(t *testing.T) (o oracle) {
	b, err := os.ReadFile("testdata/oracle.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &o); err != nil {
		t.Fatal(err)
	}
	return o
}

func c(f float64) int64 { return int64(math.Round(f * 100)) }

var lenses = map[string]Lens{"single": SingleVision, "bifocal": Bifocal, "single_vision": SingleVision}

// The expected 2026 values come from a separate cost-sharing engine, for every area.
func TestEveryArea2026(t *testing.T) {
	o := read(t)
	if len(o.Y2026) != 53 || len(States()) != 53 {
		t.Fatalf("areas: oracle %d, module %d", len(o.Y2026), len(States()))
	}
	for st, m := range o.Y2026 {
		for name, want := range m {
			q, err := Pair(2026, st, lenses[name])
			if err != nil {
				t.Fatal(err)
			}
			met, _ := q.Pay(0)
			full, _ := q.Pay(Deductible[2026])
			if q.TotalCents != c(want[0]) || met != c(want[1]) || full != c(want[2]) {
				t.Errorf("%s %s: got %d %d %d, want %v", st, name, q.TotalCents, met, full, want)
			}
		}
	}
}

func TestRange2027(t *testing.T) {
	out := map[string]bool{"AK": true, "HI": true, "PR": true, "VI": true}
	for name, w := range read(t).Cont {
		lo, hi, plo, phi, all := int64(1<<60), int64(0), int64(1<<60), int64(0), int64(0)
		for _, st := range States() {
			q, err := Pair(2027, st, lenses[name])
			if err != nil {
				t.Fatal(err)
			}
			if q.TotalCents > all {
				all = q.TotalCents
			}
			if out[st] {
				continue
			}
			p, _ := q.Pay(0)
			lo, hi, plo, phi = min64(lo, q.TotalCents), max64(hi, q.TotalCents), min64(plo, p), max64(phi, p)
		}
		if lo != c(w["pair_min_usd"]) || hi != c(w["pair_max_usd"]) || plo != c(w["you_pay_min_usd"]) || phi != c(w["you_pay_max_usd"]) || all != c(w["all_areas_max_usd"]) {
			t.Errorf("%s: got %d %d %d %d %d, want %v", name, lo, hi, plo, phi, all, w)
		}
	}
}

func min64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}
func max64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

func TestPartDeductible(t *testing.T) {
	q := Quote{FramesCents: 10000, LensCents: 5000, TotalCents: 20000}
	for _, x := range [][2]int64{{0, 4000}, {5000, 8000}, {10000, 12000}, {15000, 16000}, {20000, 20000}, {90000, 20000}} {
		if got, _ := q.Pay(x[0]); got != x[1] {
			t.Errorf("deductible %d: got %d, want %d", x[0], got, x[1])
		}
	}
	if _, err := q.Pay(-1); !errors.Is(err, ErrInput) {
		t.Error("negative deductible accepted")
	}
}

func TestCodes(t *testing.T) {
	cs := Codes()
	if len(cs) != 101 {
		t.Errorf("codes: got %d, want 101", len(cs))
	}
	for _, code := range cs {
		if len(code) != 5 || code[0] != 'V' {
			t.Errorf("%s is not a HCPCS Level II V code", code)
		}
		if regexp.MustCompile(`\d{5}`).MatchString(Describe(code)) {
			t.Errorf("%s: CPT number in the description", code)
		}
		if Describe(code) == "" {
			t.Errorf("%s has no CMS description", code)
		}
	}
	if _, err := Amount(2027, "V2020", "ZZ"); !errors.Is(err, ErrNotFound) {
		t.Error("unknown area accepted")
	}
	if a, _ := Amount(2027, "v2020", "ca"); a != 10491 {
		t.Errorf("V2020 CA 2027: got %d", a)
	}
}
