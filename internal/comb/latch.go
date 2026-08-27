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
	// 告警复位必须完全释放燃料闩锁：把低限抬回满量，否则出力会被锁死在半量。
	return c.fuels.RaiseLimit(unit, maxLowLimit)
}

func (c *Controller) Alarm(unit string) bool {
	_, ok := c.st.Get("comb:" + unit + ":alarm")
	return ok
}

func (c *Controller) AlarmReason(unit string) string {
	value, _ := c.st.Get("comb:" + unit + ":alarm")
	return value
}
