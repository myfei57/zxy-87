package ns

func (s *Supervisor) Diagnostics(unit string) map[string]any {
	state := s.UnitState(unit)
	keys := []string{
		"seal:" + unit + ":pressure",
		"lube:" + unit + ":pressure",
		"lube:" + unit + ":tank",
		"comb:" + unit + ":temp",
		"gen:" + unit + ":rpm",
		"gen:" + unit + ":load",
		"bleed:" + unit + ":position",
	}
	values := s.st.MultiGet(keys)
	latest, hasLatest := s.recorder.Latest("start")
	latestKind := ""
	if hasLatest {
		latestKind = latest.Kind
	}
	return map[string]any{
		"unit":          unit,
		"phase":         state.Phase,
		"stage":         state.Stage,
		"seal":          state.Seal,
		"sealReady":     s.seals.Ready(unit),
		"fuelValve":     state.FuelValve,
		"fuelPos":       state.FuelPos,
		"flow":          state.Flow,
		"setpoint":      state.Setpoint,
		"lowLimit":      state.LowLimit,
		"margin":        state.Margin,
		"grid":          state.Grid,
		"frequency":     state.Frequency,
		"oiltemp":       state.OilTemp,
		"avgExhaust":    state.AvgExhaust,
		"sensors":       state.Sensors,
		"spark":         state.Spark,
		"flame":         state.Flame,
		"ignLatch":      s.igns.LatchReason(unit),
		"tripRelay":     state.TripRelay,
		"rampTarget":    state.RampTarget,
		"maxLoad":       state.MaxLoad,
		"retryCount":    state.RetryCount,
		"surgeCount":    state.SurgeCount,
		"lightOffWin":   state.LightOffWin,
		"gridVoltage":   state.GridVoltage,
		"gridConnected": s.gens.GridConnected(unit),
		"openPosition":  s.bleeds.OpenPosition(unit),
		"compState":     s.comps.State(unit),
		"auditCount":    s.recorder.CountByUnit(unit),
		"latestStart":   latestKind,
		"storedValues":  values,
	}
}
