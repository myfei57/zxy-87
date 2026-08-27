package comb

import (
	"testing"

	"gasturbine/internal/fuel"
	"gasturbine/internal/seal"
	"gasturbine/internal/store"
)

// 排气温度告警复位后，燃料闩锁必须释放到满量，否则机组出力被锁死在半量。
func TestClearAlarmReleasesFuelLowLimitToFull(t *testing.T) {
	st, err := store.New("")
	if err != nil {
		t.Fatalf("store.New: %v", err)
	}
	fuels := fuel.NewController(st, seal.NewController(st))
	c := NewController(st, fuels)

	// 触发超温告警：燃料低限压到 0。
	if err := c.AlarmLatch("U1", "exhaust overtemp"); err != nil {
		t.Fatalf("AlarmLatch: %v", err)
	}
	if got := fuels.LowLimit("U1"); got != 0 {
		t.Fatalf("after AlarmLatch, lowlimit = %d, want 0", got)
	}
	if !c.Alarm("U1") {
		t.Fatalf("alarm should be active after AlarmLatch")
	}

	// 告警复位：燃料低限必须释放到满量(maxLowLimit=100)，而非半量。
	if err := c.ClearAlarm("U1"); err != nil {
		t.Fatalf("ClearAlarm: %v", err)
	}
	if c.Alarm("U1") {
		t.Fatalf("alarm should be cleared after ClearAlarm")
	}
	if got, want := fuels.LowLimit("U1"), maxLowLimit; got != want {
		t.Fatalf("after ClearAlarm, lowlimit = %d, want %d (full release)", got, want)
	}
}
