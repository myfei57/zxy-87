package lube

import "fmt"

const slowRPM = 300

func (c *Controller) Stop(unit string) error {
	if !c.gens.SlowEnough(unit, slowRPM*10) {
		return fmt.Errorf("lube stop refused: rotor speed above %d for unit %s", slowRPM*10, unit)
	}
	if err := c.st.Put("lube:"+unit+":state", "stopped"); err != nil {
		return err
	}
	return nil
}

func (c *Controller) Stopped(unit string) bool {
	value, ok := c.st.Get("lube:" + unit + ":state")
	return ok && value == "stopped"
}
