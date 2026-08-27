package fuel

import "strconv"

const maxLimit = 100

func (c *Controller) LowerLimit(unit string, value int) error {
	if err := c.st.Put("fuel:"+unit+":lowlimit", strconv.Itoa(value)); err != nil {
		return err
	}
	return nil
}

func (c *Controller) RaiseLimit(unit string, value int) error {
	next := c.LowLimit(unit)
	if value > next {
		next = value
	}
	if next > maxLimit {
		next = maxLimit
	}
	if err := c.st.Put("fuel:"+unit+":lowlimit", strconv.Itoa(next)); err != nil {
		return err
	}
	return nil
}

func (c *Controller) LowLimit(unit string) int {
	value, ok := c.st.Get("fuel:" + unit + ":lowlimit")
	if !ok {
		return 0
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0
	}
	return parsed
}
