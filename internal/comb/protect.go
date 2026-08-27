package comb

import (
	"strconv"
)

const tempLimit = 600

func (c *Controller) TempProtect(unit string, temp int) error {
	demand := c.protectionDemand(temp)
	if err := c.fuels.ApplySetpoint(unit, "protection", demand); err != nil {
		return err
	}
	return c.st.Put("comb:"+unit+":temp", strconv.Itoa(temp))
}

func (c *Controller) protectionDemand(temp int) int {
	if temp <= tempLimit {
		return 100
	}
	excess := temp - tempLimit
	demand := 100 - excess*2
	if demand < 30 {
		return 30
	}
	return demand
}
