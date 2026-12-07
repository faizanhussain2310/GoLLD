package main

import (
	"math"
	"sort"
)

func distKm(a, b Location) float64 {
	const R = 6371
	toRad := math.Pi / 180
	h := math.Sin((a.Lat-b.Lat)*toRad/2)*math.Sin((a.Lat-b.Lat)*toRad/2) +
		math.Cos(a.Lat*toRad)*math.Cos(b.Lat*toRad)*math.Sin((a.Lng-b.Lng)*toRad/2)*math.Sin((a.Lng-b.Lng)*toRad/2)
	return 2 * R * math.Asin(math.Sqrt(h))
}

// MatchRule: eligibility predicate. Rules compose with AND —
// new constraint = new struct, service unchanged.
type MatchRule interface {
	Eligible(d *Driver, o *Order) bool
}

type AvailableRule struct{}

func (AvailableRule) Eligible(d *Driver, _ *Order) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.Status == DriverAvailable
}

// VIPRatingRule: VIP orders require driver rating >= 4.5.
type VIPRatingRule struct{ MinRating float64 }

func (r VIPRatingRule) Eligible(d *Driver, o *Order) bool {
	return !o.IsVIP || d.Rating >= r.MinRating
}

type DistanceRule struct{ MaxKm float64 }

func (r DistanceRule) Eligible(d *Driver, o *Order) bool {
	return distKm(d.Location, o.Pickup) <= r.MaxKm
}

type allRules []MatchRule

func (rs allRules) Eligible(d *Driver, o *Order) bool {
	for _, r := range rs {
		if !r.Eligible(d, o) {
			return false
		}
	}
	return true
}

// MatchStrategy: ranking among eligible drivers.
type MatchStrategy interface {
	Rank(cands []*Driver, o *Order) []*Driver // sorted best-first
}

// NearestFirst: distance, tiebreak rating (higher wins).
type NearestFirst struct{}

func (NearestFirst) Rank(cands []*Driver, o *Order) []*Driver {
	out := append([]*Driver(nil), cands...)
	sort.Slice(out, func(i, j int) bool {
		di, dj := distKm(out[i].Location, o.Pickup), distKm(out[j].Location, o.Pickup)
		if math.Abs(di-dj) < 1e-9 {
			return out[i].Rating > out[j].Rating
		}
		return di < dj
	})
	return out
}
