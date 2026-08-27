package bleed

import "fmt"

func (c *Controller) Close(unit string) error {
	if !c.comp.Durable(unit) {
		return fmt.Errorf("bleed close refused: compressor state not durable for unit %s", unit)
	}
	pairs := map[string]string{
		"bleed:" + unit + ":valve":    "closed",
		"bleed:" + unit + ":position": "0",
	}
	if err := c.st.PutMany(pairs); err != nil {
		return err
	}
	return nil
}
