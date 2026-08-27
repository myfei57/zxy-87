package comp

import (
	"fmt"
	"strconv"
)

const (
	StageIdle  = "idle"
	StageStart = "start"
	StageRamp  = "ramp"
	StageFull  = "full"
	StageCoast = "coast"
)

var stageOrder = []string{StageIdle, StageStart, StageRamp, StageFull, StageCoast}

func (c *Controller) StageOf(unit string) string {
	value, _ := c.st.Get("comp:" + unit + ":stage")
	if value == "" {
		return StageIdle
	}
	return value
}

func (c *Controller) Advance(unit string, next string) error {
	current := c.StageOf(unit)
	from := stageIndex(current)
	to := stageIndex(next)
	if from < 0 || to < 0 {
		return fmt.Errorf("unknown compressor stage %q for unit %s", next, unit)
	}
	if next != StageCoast && to > from+1 {
		return fmt.Errorf("compressor stage jump %s -> %s rejected for unit %s", current, next, unit)
	}
	if err := c.st.Put("comp:"+unit+":stage", next); err != nil {
		return err
	}
	return nil
}

func (c *Controller) RampTarget(unit string) int {
	switch c.StageOf(unit) {
	case StageRamp:
		return 80
	case StageFull:
		return 100
	default:
		return 0
	}
}

func (c *Controller) MaxLoad(unit string) int {
	value, ok := c.st.Get("comp:" + unit + ":maxload")
	if !ok {
		return 100
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 100
	}
	return parsed
}

func (c *Controller) SetMaxLoad(unit string, load int) error {
	return c.st.Put("comp:"+unit+":maxload", strconv.Itoa(load))
}

func stageIndex(stage string) int {
	for i, value := range stageOrder {
		if value == stage {
			return i
		}
	}
	return -1
}
