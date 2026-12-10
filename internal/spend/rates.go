package spend

import (
	"cmp"
	_ "embed"
	"fmt"
	"maps"
	"strconv"
	"strings"
)

//go:embed rates.txt
var builtinRates string

type CacheRate struct {
	Read    float64 `yaml:"read"`
	Write5m float64 `yaml:"write_5m"`
	Write1h float64 `yaml:"write_1h"`
}

type Rate struct {
	Input  float64   `yaml:"input"`
	Output float64   `yaml:"output"`
	Cache  CacheRate `yaml:"cache"`
}

type Rates map[string]Rate

const (
	write5mFactor = 1.25
	write1hFactor = 2
)

func Builtin() (Rates, error) {
	return parseRates(builtinRates)
}

func parseRates(text string) (Rates, error) {
	const prices = 3
	rates := Rates{}
	for line := range strings.Lines(text) {
		fields := strings.Fields(line)
		if len(fields) == 0 || strings.HasPrefix(fields[0], "#") {
			continue
		}
		if len(fields) != prices+1 {
			return nil, fmt.Errorf("rate line for %s: want model and %d prices", fields[0], prices)
		}
		var nums [prices]float64
		for idx := range nums {
			var err error
			if nums[idx], err = strconv.ParseFloat(fields[idx+1], 64); err != nil {
				return nil, fmt.Errorf("rate of %s: %w", fields[0], err)
			}
		}
		rates[fields[0]] = Rate{
			Input: nums[0], Output: nums[1],
			Cache: CacheRate{
				Read: nums[2], Write5m: nums[0] * write5mFactor, Write1h: nums[0] * write1hFactor,
			},
		}
	}
	return rates, nil
}

func (rate Rate) Over(base Rate) Rate {
	return Rate{
		Input:  cmp.Or(rate.Input, base.Input),
		Output: cmp.Or(rate.Output, base.Output),
		Cache: CacheRate{
			Read:    cmp.Or(rate.Cache.Read, base.Cache.Read),
			Write5m: cmp.Or(rate.Cache.Write5m, base.Cache.Write5m),
			Write1h: cmp.Or(rate.Cache.Write1h, base.Cache.Write1h),
		},
	}
}

func (rates Rates) Merge(override Rates) Rates {
	merged := maps.Clone(rates)
	if merged == nil {
		merged = Rates{}
	}
	for model, rate := range override {
		if rate.Input != 0 {
			rate.Cache.Write5m = cmp.Or(rate.Cache.Write5m, rate.Input*write5mFactor)
			rate.Cache.Write1h = cmp.Or(rate.Cache.Write1h, rate.Input*write1hFactor)
		}
		merged[model] = rate.Over(merged[model])
	}
	return merged
}

func (rates Rates) lookup(model string) (Rate, bool) {
	if rate, ok := rates[model]; ok {
		return rate, true
	}
	cut := len(model) - len("-20260101")
	if cut <= 0 || model[cut] != '-' {
		return Rate{}, false
	}
	for _, char := range model[cut+1:] {
		if char < '0' || char > '9' {
			return Rate{}, false
		}
	}
	rate, ok := rates[model[:cut]]
	return rate, ok
}
