package lube

import "fmt"

// stoppedRPM: the rotor must coast to rest before lube stops, otherwise the
// bearing runs dry at low speed and overheats.
const stoppedRPM = 0

func (c *Controller) Stop(unit string) error {
	if !c.gens.SlowEnough(unit, stoppedRPM) {
		return fmt.Errorf("lube stop refused: rotor still turning at %d rpm for unit %s", c.gens.Speed(unit), unit)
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
