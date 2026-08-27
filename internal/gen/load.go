package gen

import "strconv"

func (c *Controller) Load(unit string) int {
	value, ok := c.st.Get("gen:" + unit + ":load")
	if !ok {
		return 0
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0
	}
	return parsed
}

func (c *Controller) SetLoad(unit string, load int) error {
	return c.st.Put("gen:"+unit+":load", strconv.Itoa(load))
}
