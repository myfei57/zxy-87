package comb

import "strconv"

func (c *Controller) ExhaustTemp(unit string) int {
	value, ok := c.st.Get("comb:" + unit + ":temp")
	if !ok {
		return 0
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0
	}
	return parsed
}

func (c *Controller) Sample(unit string, temp int) error {
	if err := c.st.Put("comb:"+unit+":temp", strconv.Itoa(temp)); err != nil {
		return err
	}
	if temp > tempLimit {
		return c.AlarmLatch(unit, "exhaust overtemp")
	}
	return c.ClearAlarm(unit)
}
