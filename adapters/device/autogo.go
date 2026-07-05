package device

import (
	"github.com/Dasongzi1366/AutoGo/device"
)

type autogoDevice struct{}

// NewAutogoDevice 创建基于 AutoGo 的 Device 实现
func NewAutogoDevice() Device {
	return &autogoDevice{}
}

func (a *autogoDevice) Screenshot() ([]byte, error) {
	// AutoGo 截图实现占位，后续补充
	return nil, nil
}

func (a *autogoDevice) Width() int {
	w, _, _, _ := device.GetDisplayInfo(0)
	return w
}

func (a *autogoDevice) Height() int {
	_, h, _, _ := device.GetDisplayInfo(0)
	return h
}
