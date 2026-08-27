package ign

import "strconv"

func (c *Controller) SetLightOffWindow(unit string, seconds int) error {
	return c.st.Put("ign:"+unit+":window", strconv.Itoa(seconds))
}

func (c *Controller) LightOffWindow(unit string) int {
	value, ok := c.st.Get("ign:" + unit + ":window")
	if !ok {
		return 60
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 60
	}
	return parsed
}
