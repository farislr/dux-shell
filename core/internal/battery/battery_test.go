package battery

import (
	"fmt"
	"testing"
)

func TestPowerSupply_List(t *testing.T) {
	p := NewPowerSupply()

	ps, err := p.BatteryList()
	if err != nil {
		t.Errorf("GetBatteryInfo() error = %v", err)
	}

	fmt.Printf("ps: %v\n", ps)
}
