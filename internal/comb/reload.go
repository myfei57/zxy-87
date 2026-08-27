package comb

import "fmt"

func (c *Controller) Reload(unit string) error {
	if c.Alarm(unit) {
		return fmt.Errorf("reload refused: exhaust alarm active for unit %s", unit)
	}
	return c.fuels.Unlatch(unit)
}

func (c *Controller) Reloadable(unit string) bool {
	return !c.Alarm(unit) && !c.fuels.Latched(unit)
}
