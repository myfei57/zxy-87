package comp

import "strconv"

func (c *Controller) Persist(unit string, state State) error {
	pairs := map[string]string{
		"comp:" + unit + ":stage":   state.Stage,
		"comp:" + unit + ":load":    strconv.Itoa(state.Load),
		"comp:" + unit + ":rpm":     strconv.Itoa(state.RotorRPM),
		"comp:" + unit + ":durable": "1",
	}
	if err := c.st.PutMany(pairs); err != nil {
		return err
	}
	return nil
}

func (c *Controller) Durable(unit string) bool {
	value, ok := c.st.Get("comp:" + unit + ":durable")
	return ok && value == "1"
}
