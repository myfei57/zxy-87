package gen

import "strconv"

func (c *Controller) SyncGrid(unit string) error {
	if c.Speed(unit) < 2950 {
		return &syncError{unit: unit}
	}
	return c.st.Put("gen:"+unit+":grid", "connected")
}

func (c *Controller) TripBreaker(unit string) error {
	return c.st.Put("gen:"+unit+":grid", "tripped")
}

func (c *Controller) GridConnected(unit string) bool {
	value, _ := c.st.Get("gen:" + unit + ":grid")
	return value == "connected"
}

func (c *Controller) Frequency(unit string) float64 {
	return float64(c.Speed(unit)) / 60.0
}

func (c *Controller) SetGridLabel(unit string, label string) error {
	return c.st.Put("gen:"+unit+":gridlabel", label)
}

func (c *Controller) GridLabel(unit string) string {
	value, _ := c.st.Get("gen:" + unit + ":gridlabel")
	return value
}

func (c *Controller) SetGridVoltage(unit string, volts int) error {
	return c.st.Put("gen:"+unit+":voltage", strconv.Itoa(volts))
}

func (c *Controller) GridVoltage(unit string) int {
	value, ok := c.st.Get("gen:" + unit + ":voltage")
	if !ok {
		return 0
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0
	}
	return parsed
}

type syncError struct {
	unit string
}

func (err *syncError) Error() string {
	return "generator speed below synchronizing window for unit " + err.unit
}
