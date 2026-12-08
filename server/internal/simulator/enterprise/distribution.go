// Package enterprise is CAO's synthetic enterprise fleet simulator. It is the
// only generator of the Pages demo's raw GitHub evidence: the browser runs it
// as WebAssembly and passes its records through production normalization.
package enterprise

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"math"
	"strconv"
	"strings"
	"time"
)

const dayMs = 86_400_000.0

func digest(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

// distribution is a keyed mulberry32 stream so repository traits and run
// samples stay reproducible across rebuilds and platforms.
type distribution struct{ state uint32 }

func distributionFor(key string) *distribution {
	// Keep the established workload distributions independent of the display rename.
	seed := strings.ReplaceAll(key, owner+"/", "sample-enterprise/")
	sum := sha256.Sum256([]byte("enterprise-distributions-v1:" + seed))
	return &distribution{state: binary.LittleEndian.Uint32(sum[:4])}
}

func (d *distribution) random() float64 {
	d.state += 0x6d2b79f5
	state := d.state
	value := (state ^ state>>15) * (state | 1)
	value ^= value + (value^value>>7)*(value|61)
	return float64(value^value>>14) / 4294967296
}

func (d *distribution) lognormal(median, spread float64) float64 {
	radius := math.Sqrt(-2 * math.Log(1-d.random()))
	return median * math.Exp(spread*radius*math.Cos(2*math.Pi*d.random()))
}

func (d *distribution) poisson(mean float64) int {
	limit := math.Exp(-mean)
	product := 1.0
	count := 0
	for {
		product *= 1 - d.random()
		count++
		if product <= limit {
			return count - 1
		}
	}
}

type choice[T any] struct {
	value  T
	weight float64
}

func weighted[T any](d *distribution, choices []choice[T]) T {
	total := 0.0
	for _, option := range choices {
		total += option.weight
	}
	remainder := d.random() * total
	for _, option := range choices {
		remainder -= option.weight
		if remainder < 0 {
			return option.value
		}
	}
	return choices[len(choices)-1].value
}

func (d *distribution) shuffle(length int, swap func(i, j int)) {
	for index := length - 1; index > 0; index-- {
		swap(index, int(math.Floor(d.random()*float64(index+1))))
	}
}

// round matches JavaScript Math.round for the non-negative magnitudes used here.
func round(value float64) float64 { return math.Floor(value + 0.5) }

func fixed(value float64, digits int) float64 {
	parsed, _ := strconv.ParseFloat(strconv.FormatFloat(value, 'f', digits, 64), 64)
	return parsed
}

func isoTime(milliseconds float64) string {
	return time.UnixMilli(int64(math.Floor(milliseconds))).UTC().Format("2006-01-02T15:04:05.000Z")
}

func formatNumber(value float64) string { return strconv.FormatFloat(value, 'f', -1, 64) }
