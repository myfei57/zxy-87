package lube

import (
	"fmt"
	"strconv"
)

const minPressure = 30

func (c *Controller) Establish(unit string, pressure int) error {
	if pressure < minPressure {
		return fmt.Errorf("lube pressure %d below minimum %d for unit %s", pressure, minPressure, unit)
	}
	// 油压建立后才允许盘车：这里把 state 推进到 established 并写入实测油压。
	// 但仅凭 state 标志不足以证明油压真实建立——标志可被快照恢复/事务绕过
	// Establish() 直接置位而实测油压仍为零。Established() 因此还会校验实测油压
	// 不低于 minPressure，盘车联锁才可靠，避免轴承在无油压下干磨、启动瞬间瓦温冲高。
	pairs := map[string]string{
		"lube:" + unit + ":state":    "established",
		"lube:" + unit + ":pressure": strconv.Itoa(pressure),
	}
	if err := c.st.PutMany(pairs); err != nil {
		return err
	}
	return nil
}

// Established 报告润滑油压是否真正建立——盘车联锁的唯一依据。
// 必须同时满足两个条件：state 标志为 established，且实测油压不低于 minPressure。
// 单凭 state 标志不够：restore/transact 可绕过 Establish() 直接置位 state，
// 若不同时校验实测油压，盘车会在油压为零时放行，轴承干磨、启动瞬间瓦温冲高。
func (c *Controller) Established(unit string) bool {
	value, ok := c.st.Get("lube:" + unit + ":state")
	return ok && value == "established" && c.Pressure(unit) >= minPressure
}

func (c *Controller) Pressure(unit string) int {
	value, ok := c.st.Get("lube:" + unit + ":pressure")
	if !ok {
		return 0
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0
	}
	return parsed
}

func (c *Controller) PreLube(unit string) error {
	if err := c.st.Put("lube:"+unit+":state", "prelube"); err != nil {
		return err
	}
	return nil
}
