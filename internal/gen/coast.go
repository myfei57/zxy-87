package gen

func (c *Controller) CoastDown(unit string) error {
	return c.st.Put("gen:"+unit+":coasting", "1")
}

func (c *Controller) Coasting(unit string) bool {
	value, ok := c.st.Get("gen:" + unit + ":coasting")
	return ok && value == "1"
}

func (c *Controller) SlowEnough(unit string, threshold int) bool {
	return c.Speed(unit) <= threshold
}
