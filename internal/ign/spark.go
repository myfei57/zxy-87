package ign

import "fmt"

func (c *Controller) SparkTest(unit string) error {
	if !c.Cranking(unit) {
		return fmt.Errorf("spark test refused: unit %s is not cranking", unit)
	}
	return c.st.Put("ign:"+unit+":spark", "ok")
}

func (c *Controller) ReportFlame(unit string, detected bool) error {
	value := "absent"
	if detected {
		value = "present"
	}
	return c.st.Put("ign:"+unit+":flame", value)
}

func (c *Controller) Flame(unit string) bool {
	value, _ := c.st.Get("ign:" + unit + ":flame")
	return value == "present"
}

func (c *Controller) VerifyFlame(unit string) error {
	if c.Flame(unit) {
		return nil
	}
	if err := c.FailLatch(unit, "light-off failed"); err != nil {
		return err
	}
	return fmt.Errorf("light-off failed: no flame detected for unit %s", unit)
}
