package fuel

func (c *Controller) Latch(unit, reason string) error {
	return c.st.Put("fuel:"+unit+":latch", reason)
}

func (c *Controller) Unlatch(unit string) error {
	return c.st.Put("fuel:"+unit+":latch", "clear")
}

func (c *Controller) Latched(unit string) bool {
	_, ok := c.st.Get("fuel:" + unit + ":latch")
	return ok
}

func (c *Controller) LatchReason(unit string) string {
	value, _ := c.st.Get("fuel:" + unit + ":latch")
	return value
}
