package lube

import "strconv"

func (c *Controller) TankLevel(unit string) int {
	value, ok := c.st.Get("lube:" + unit + ":tank")
	if !ok {
		return 0
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0
	}
	return parsed
}

func (c *Controller) SetTankLevel(unit string, level int) error {
	return c.st.Put("lube:"+unit+":tank", strconv.Itoa(level))
}

func (c *Controller) OilTemp(unit string) int {
	value, ok := c.st.Get("lube:" + unit + ":oiltemp")
	if !ok {
		return 0
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0
	}
	return parsed
}

func (c *Controller) SetOilTemp(unit string, temp int) error {
	return c.st.Put("lube:"+unit+":oiltemp", strconv.Itoa(temp))
}
