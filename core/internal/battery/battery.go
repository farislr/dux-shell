package battery

import (
	"fmt"
	"io"
	"os"
	"strconv"
)

type PowerSupply struct {
	path                        string
	chargeControlStartThreshold string
	chargeControlEndThreshold   string
}

func NewPowerSupply() *PowerSupply {
	return &PowerSupply{
		path:                        "/sys/class/power_supply",
		chargeControlStartThreshold: "charge_control_start_threshold",
		chargeControlEndThreshold:   "charge_control_end_threshold",
	}
}

func (b *PowerSupply) BatteryList() ([]string, error) {
	powerSupplyDirs, err := os.ReadDir(b.path)
	if err != nil {
		return nil, err
	}

	powerSupplies := make([]string, 0)
	for _, d := range powerSupplyDirs {
		powerSupplyContentPath := fmt.Sprintf("%s/%s", b.path, d.Name())

		fileType, err := os.ReadFile(powerSupplyContentPath + "/type")
		if err != nil {
			return nil, err
		}

		if string(fileType) == "Battery\n" {
			if ok := b.isThresholdsExist(d.Name()); !ok {
				continue
			}

			powerSupplies = append(powerSupplies, fmt.Sprintf("%s/%s", b.path, d.Name()))
		}
	}

	return powerSupplies, nil
}

func (b *PowerSupply) BatteryListJSON() ([]Battery, error) {
	powerSupplies, err := b.BatteryList()
	if err != nil {
		return nil, err
	}

	batteries := make([]Battery, 0)
	for _, ps := range powerSupplies {
		modelName, err := os.ReadFile(ps + "/model_name")
		if err != nil {
			return nil, err
		}

		batteries = append(batteries, Battery{
			ModelName: string(modelName),
			Path:      ps,
		})
	}

	return batteries, nil
}

func (b *PowerSupply) SetBatteryChargeLimit(device string, limitPercentage int) error {
	if limitPercentage < 50 || limitPercentage > 100 {
		return fmt.Errorf("invalid limit percentage: %d. Must be between 50 and 100", limitPercentage)
	}

	path := fmt.Sprintf("%s/%s/", b.path, device)

	f, err := os.OpenFile(path+b.chargeControlStartThreshold, os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("failed to open %s for writing: %v", path+b.chargeControlStartThreshold, err)
	}

	io.WriteString(f, strconv.Itoa(limitPercentage))

	return nil
}

func (b *PowerSupply) isThresholdsExist(device string) bool {
	path := fmt.Sprintf("%s/%s/", b.path, device)

	if _, err := os.Stat(path + b.chargeControlEndThreshold); os.IsNotExist(err) {
		return false
	}

	if _, err := os.Stat(path + b.chargeControlStartThreshold); os.IsNotExist(err) {
		return false
	}

	return true
}

type Battery struct {
	ModelName string `json:"model_name"`
	Path      string `json:"path"`
}
