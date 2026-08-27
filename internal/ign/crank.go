package ign

import "fmt"

// Crank 接合盘车。油压未建立前禁止盘车，否则轴承会在无润滑油状态下干磨，
// 启动瞬间瓦温冲高。盘车必须以润滑油压已建立为前提。
func (c *Controller) Crank(unit string) error {
	if !c.lubes.Established(unit) {
		return fmt.Errorf("crank refused: lube pressure not established for unit %s", unit)
	}
	if err := c.st.Put("ign:"+unit+":crank", "active"); err != nil {
		return err
	}
	return nil
}

func (c *Controller) Cranking(unit string) bool {
	value, ok := c.st.Get("ign:" + unit + ":crank")
	return ok && value == "active"
}
