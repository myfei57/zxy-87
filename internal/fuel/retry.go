package fuel

import (
	"fmt"
	"strconv"
)

func (c *Controller) RetryOpen(unit string) error {
	if !c.seals.Established(unit) {
		return fmt.Errorf("fuel retry refused: seal gas not established for unit %s", unit)
	}
	if err := c.st.Delete("ign:" + unit + ":latch"); err != nil {
		return err
	}
	count, err := c.st.Incr("fuel:"+unit+":retry", 1)
	if err != nil {
		return err
	}
	if err := c.Open(unit); err != nil {
		return err
	}
	return c.st.Put("fuel:"+unit+":retrycount", strconv.Itoa(count))
}

func (c *Controller) RetryCount(unit string) int {
	value, ok := c.st.Get("fuel:" + unit + ":retry")
	if !ok {
		return 0
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0
	}
	return parsed
}
