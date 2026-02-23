package hash

import (
	"hash/fnv"
)

type Hasher interface {
	// JumpHash implements Google's jump consistent hash algorithm.
	// It deterministically maps a key to one of numBuckets buckets.
	// Returns bucket index in range [0, numBuckets).
	JumpHash(key string, numBuckets int) int

	// Hash returns a deterministic hash value in range [0, 100).
	// Used for allocation percentage checks.
	Hash(key string) int

	// HashWithSeed returns a deterministic hash value with a seed in range [0, 100).
	// Used for variant selection with different seed per experiment.
	HashWithSeed(key, seed string) int

	// BuildVariantIntervals creates cumulative intervals from variant weights.
	// Example: weights [10, 30, 60] -> intervals [0,10), [10,40), [40,100)
	BuildVariantIntervals(variants []VariantWeight) []VariantInterval

	// SelectVariant selects a variant based on hash value and intervals.
	SelectVariant(hashValue int, intervals []VariantInterval) string
}

type VariantWeight struct {
	VariantId string
	Weight    int
}

type VariantInterval struct {
	VariantId string
	Start     int
	End       int
}

type hasher struct{}

func New() Hasher {
	return &hasher{}
}

func (h *hasher) JumpHash(key string, numBuckets int) int {
	if numBuckets <= 0 {
		return 0
	}

	hasher := fnv.New64a()
	hasher.Write([]byte(key)) //nolint:gosec
	keyHash := hasher.Sum64()

	var b int64 = -1
	var j int64 = 0

	for j < int64(numBuckets) {
		b = j
		keyHash = keyHash*2862933555777941757 + 1
		j = int64(float64(b+1) * (float64(int64(1)<<31) / float64((keyHash>>33)+1)))
	}

	return int(b)
}

func (h *hasher) Hash(key string) int {
	hasher := fnv.New64a()
	hasher.Write([]byte(key))        //nolint:gosec
	return int(hasher.Sum64() % 100) //nolint:gosec
}

func (h *hasher) HashWithSeed(key, seed string) int {
	hasher := fnv.New64a()
	hasher.Write([]byte(key + seed)) //nolint:gosec
	return int(hasher.Sum64() % 100) //nolint:gosec
}

func (h *hasher) BuildVariantIntervals(variants []VariantWeight) []VariantInterval {
	intervals := make([]VariantInterval, 0, len(variants))
	cumulative := 0

	for _, v := range variants {
		start := cumulative
		end := cumulative + v.Weight
		intervals = append(intervals, VariantInterval{
			VariantId: v.VariantId,
			Start:     start,
			End:       end,
		})
		cumulative = end
	}

	return intervals
}

func (h *hasher) SelectVariant(hashValue int, intervals []VariantInterval) string {
	for _, interval := range intervals {
		if hashValue >= interval.Start && hashValue < interval.End {
			return interval.VariantId
		}
	}

	if len(intervals) > 0 {
		return intervals[0].VariantId
	}

	return ""
}
