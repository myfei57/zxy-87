package comb

type AlarmState struct {
	Unit   string
	Active bool
	Reason string
	Temp   int
}

func (c *Controller) Eval(unit string, temp int) AlarmState {
	state := AlarmState{Unit: unit, Temp: temp}
	if temp > tempLimit {
		state.Active = true
		state.Reason = "exhaust overtemp"
	}
	return state
}
