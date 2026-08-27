package ign

func (c *Controller) FailLatch(unit, reason string) error {
	return c.st.Put("ign:"+unit+":latch", reason)
}

func (c *Controller) ResetLatch(unit string) error {
	return c.st.Delete("ign:" + unit + ":latch")
}

func (c *Controller) Latched(unit string) bool {
	_, ok := c.st.Get("ign:" + unit + ":latch")
	return ok
}

func (c *Controller) LatchReason(unit string) string {
	value, _ := c.st.Get("ign:" + unit + ":latch")
	return value
}
