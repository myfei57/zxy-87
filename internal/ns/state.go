package ns

type UnitState struct {
	Unit        string
	Phase       string
	Seal        bool
	FuelValve   bool
	BleedPos    int
	Lube        string
	Ignited     bool
	Coasting    bool
	Speed       int
	Load        int
	ExhaustTemp int
	Alarm       string
	FuelLatch   string
	Setpoint    int
	LowLimit    int
	Stage       string
	Grid        string
	Frequency   float64
	SealDiff    int
	FuelPos     int
	Flow        int
	Margin      float64
	OilTemp     int
	AvgExhaust  int
	Sensors     int
	Spark       string
	Flame       bool
	TripRelay   bool
	RampTarget  int
	MaxLoad     int
	RetryCount  int
	SurgeCount  int
	LightOffWin int
	GridVoltage int
}

func (s *Supervisor) UnitState(unit string) UnitState {
	state := UnitState{
		Unit:        unit,
		Seal:        s.seals.Established(unit),
		FuelValve:   s.fuels.ValveOpen(unit),
		BleedPos:    s.bleeds.Position(unit),
		ExhaustTemp: s.combs.ExhaustTemp(unit),
		Speed:       s.gens.Speed(unit),
		Load:        s.gens.Load(unit),
		Setpoint:    s.fuels.CurrentSetpoint(unit),
		LowLimit:    s.fuels.LowLimit(unit),
		Stage:       s.comps.StageOf(unit),
		Grid:        s.gens.GridLabel(unit),
		Frequency:   s.gens.Frequency(unit),
		SealDiff:    s.seals.SealDiff(unit),
		FuelPos:     s.fuels.ValvePosition(unit),
		Flow:        s.fuels.FlowAt(unit),
		Margin:      s.bleeds.GuardMargin(unit, s.gens.Load(unit)),
		OilTemp:     s.lubes.OilTemp(unit),
		AvgExhaust:  s.combs.AvgExhaust(unit),
		Sensors:     s.combs.SensorCount(unit),
		Flame:       s.igns.Flame(unit),
		TripRelay:   s.combs.TripRelay(unit),
		RampTarget:  s.comps.RampTarget(unit),
		MaxLoad:     s.comps.MaxLoad(unit),
		RetryCount:  s.fuels.RetryCount(unit),
		SurgeCount:  s.comps.SurgeCount(unit),
		LightOffWin: s.igns.LightOffWindow(unit),
		GridVoltage: s.gens.GridVoltage(unit),
	}
	if value, ok := s.st.Get("ign:" + unit + ":spark"); ok {
		state.Spark = value
	}
	if s.lubes.Established(unit) {
		state.Lube = "established"
	} else if s.lubes.Stopped(unit) {
		state.Lube = "stopped"
	} else {
		state.Lube = "idle"
	}
	state.Ignited = s.igns.Cranking(unit)
	state.Coasting = s.gens.Coasting(unit)
	if reason := s.combs.AlarmReason(unit); reason != "" {
		state.Alarm = reason
	}
	state.FuelLatch = s.fuels.LatchReason(unit)
	state.Phase = s.phase(unit)
	return state
}

func (s *Supervisor) phase(unit string) string {
	if s.gens.Coasting(unit) {
		return "coasting"
	}
	if s.fuels.ValveOpen(unit) && s.igns.Cranking(unit) {
		return "starting"
	}
	if s.fuels.ValveOpen(unit) {
		return "running"
	}
	return "idle"
}

func (s *Supervisor) Units() []string {
	units := make([]string, 0)
	seen := map[string]bool{}
	for _, key := range s.st.Keys() {
		parts := splitKey(key)
		if len(parts) >= 3 && parts[0] == "unit" && parts[2] == "registered" && !seen[parts[1]] {
			seen[parts[1]] = true
			units = append(units, parts[1])
		}
	}
	return units
}

func (s *Supervisor) Overview() []UnitState {
	units := s.Units()
	out := make([]UnitState, 0, len(units))
	for _, unit := range units {
		out = append(out, s.UnitState(unit))
	}
	return out
}
