package spend

func (rate Rate) cost(turn Turn) float64 {
	const perMillion = 1_000_000
	hour := min(turn.CacheWrite1h, turn.Tokens.CacheWrite)
	five := turn.Tokens.CacheWrite - hour
	return (float64(turn.Tokens.Input)*rate.Input +
		float64(turn.Tokens.Output)*rate.Output +
		float64(turn.Tokens.CacheRead)*rate.Cache.Read +
		float64(five)*rate.Cache.Write5m +
		float64(hour)*rate.Cache.Write1h) / perMillion
}

func Price(turns []Turn, rates Rates) (priced []Turn, unpriced int) {
	priced = make([]Turn, len(turns))
	for idx, turn := range turns {
		rate, known := rates.lookup(turn.Model)
		switch {
		case known:
			turn.Cost = rate.cost(turn)
		case turn.Tokens.Total() > 0:
			unpriced++
		}
		priced[idx] = turn
	}
	return priced, unpriced
}
