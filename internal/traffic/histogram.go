package traffic

import "math"

const (
	histogramBuckets = 56
	smallestBucketMS = 0.25
	bucketGrowth     = 1.25
)

type histogram struct {
	counts [histogramBuckets]uint32
	total  uint32
}

func (h *histogram) observe(ms float64) {
	h.counts[bucketOf(ms)]++
	h.total++
}

func (h *histogram) merge(o *histogram) {
	for i, n := range o.counts {
		h.counts[i] += n
	}
	h.total += o.total
}

func (h *histogram) quantile(q float64) float64 {
	if h.total == 0 {
		return 0
	}
	rank := q * float64(h.total)
	seen := 0.0
	for i, n := range h.counts {
		if n == 0 {
			continue
		}
		if seen+float64(n) >= rank {
			low, high := bucketBounds(i)
			return low + (high-low)*(rank-seen)/float64(n)
		}
		seen += float64(n)
	}
	_, high := bucketBounds(histogramBuckets - 1)
	return high
}

func bucketOf(ms float64) int {
	if ms <= smallestBucketMS {
		return 0
	}
	i := int(math.Ceil(math.Log(ms/smallestBucketMS) / math.Log(bucketGrowth)))
	return min(i, histogramBuckets-1)
}

func bucketBounds(i int) (float64, float64) {
	if i == 0 {
		return 0, smallestBucketMS
	}
	return smallestBucketMS * math.Pow(bucketGrowth, float64(i-1)), smallestBucketMS * math.Pow(bucketGrowth, float64(i))
}
