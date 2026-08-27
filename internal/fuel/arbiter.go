package fuel

type Demand struct {
	Unit   string
	Value  int
	Source string
}

func (c *Controller) Arbitrate(unit string, governor, protection int) Demand {
	value := governor
	source := "governor"
	if protection != 0 && protection < value {
		value = protection
		source = "protection"
	}
	return Demand{Unit: unit, Value: value, Source: source}
}
