package gen

import "strconv"

func (c *Controller) Speed(unit string) int {
	value, ok := c.st.Get("gen:" + unit + ":rpm")
	if !ok {
		return 0
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0
	}
	return parsed
}

func (c *Controller) SetSpeed(unit string, rpm int) error {
	return c.st.Put("gen:"+unit+":rpm", strconv.Itoa(rpm))
}
