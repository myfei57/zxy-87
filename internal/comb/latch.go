package comb

const maxLowLimit = 100

func (c *Controller) AlarmLatch(unit, reason string) error {
	if err := c.st.Put("comb:"+unit+":alarm", reason); err != nil {
		return err
	}
	return c.fuels.LowerLimit(unit, 0)
}

func (c *Controller) ClearAlarm(unit string) error {
	if err := c.st.Delete("comb:" + unit + ":alarm"); err != nil {
		return err
	}
	return c.fuels.RaiseLimit(unit, maxLowLimit/2)
}

func (c *Controller) Alarm(unit string) bool {
	_, ok := c.st.Get("comb:" + unit + ":alarm")
	return ok
}

func (c *Controller) AlarmReason(unit string) string {
	value, _ := c.st.Get("comb:" + unit + ":alarm")
	return value
}
