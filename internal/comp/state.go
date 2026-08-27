package comp

type State struct {
	Unit     string
	Stage    string
	Load     int
	RotorRPM int
}

func (c *Controller) State(unit string) State {
	stage, _ := c.st.Get("comp:" + unit + ":stage")
	load, _ := c.st.Get("comp:" + unit + ":load")
	rpm, _ := c.st.Get("comp:" + unit + ":rpm")
	return State{Unit: unit, Stage: stage, Load: atoi(load), RotorRPM: atoi(rpm)}
}
