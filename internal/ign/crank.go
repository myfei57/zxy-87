package ign

import "fmt"

func (c *Controller) Crank(unit string) error {
	if !c.lubes.Established(unit) {
		return fmt.Errorf("crank refused: lube pressure not established for unit %s", unit)
	}
	if err := c.st.Put("ign:"+unit+":crank", "active"); err != nil {
		return err
	}
	return nil
}

func (c *Controller) Cranking(unit string) bool {
	value, ok := c.st.Get("ign:" + unit + ":crank")
	return ok && value == "active"
}
