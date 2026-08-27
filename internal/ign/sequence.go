package ign

import "fmt"

func (c *Controller) Start(unit string) error {
	if c.Latched(unit) {
		if err := c.ResetLatch(unit); err != nil {
			return err
		}
	}
	if !c.lubes.Established(unit) {
		return fmt.Errorf("start refused: lube pressure not established for unit %s", unit)
	}
	if err := c.Crank(unit); err != nil {
		return err
	}
	if err := c.SparkTest(unit); err != nil {
		return err
	}
	if !c.seals.Established(unit) {
		return fmt.Errorf("start refused: seal gas not established for unit %s", unit)
	}
	if err := c.fuels.Open(unit); err != nil {
		return err
	}
	return c.Fire(unit)
}

func (c *Controller) Fire(unit string) error {
	if !c.fuels.ValveOpen(unit) {
		return fmt.Errorf("fire refused: fuel valve closed for unit %s", unit)
	}
	if err := c.st.Put("ign:"+unit+":fired", "1"); err != nil {
		return err
	}
	return nil
}
