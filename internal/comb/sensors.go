package comb

import "strconv"

func (c *Controller) AvgExhaust(unit string) int {
	value, ok := c.st.Get("comb:" + unit + ":avg")
	if !ok {
		return c.ExhaustTemp(unit)
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0
	}
	return parsed
}

func (c *Controller) SetAvgExhaust(unit string, temp int) error {
	return c.st.Put("comb:"+unit+":avg", strconv.Itoa(temp))
}

func (c *Controller) SensorCount(unit string) int {
	value, ok := c.st.Get("comb:" + unit + ":sensors")
	if !ok {
		return 1
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 1
	}
	return parsed
}

func (c *Controller) SetSensorCount(unit string, count int) error {
	return c.st.Put("comb:"+unit+":sensors", strconv.Itoa(count))
}

func (c *Controller) TripRelay(unit string) bool {
	return c.Alarm(unit) || c.fuels.Latched(unit)
}
