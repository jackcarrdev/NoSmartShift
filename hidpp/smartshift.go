package hidpp

import (
	"errors"
	"fmt"
)

const (
	featureSmartShift         uint16 = 0x2110
	featureSmartShiftEnhanced uint16 = 0x2111
)

type RatchetMode byte

const (
	ModeAutomatic RatchetMode = 0x00
	ModeFreespin  RatchetMode = 0x01
	ModeRatchet   RatchetMode = 0x02
)

type SmartShift struct {
	dev        *Device
	deviceIdx  byte
	featureIdx byte
	readFn     byte
	writeFn    byte
}

func NewSmartShift(d *Device, deviceIdx byte) (*SmartShift, error) {
	if idx, err := d.GetFeatureIndex(deviceIdx, featureSmartShift); err == nil {
		return &SmartShift{dev: d, deviceIdx: deviceIdx, featureIdx: idx, readFn: 0x00, writeFn: 0x10}, nil
	}
	if idx, err := d.GetFeatureIndex(deviceIdx, featureSmartShiftEnhanced); err == nil {
		return &SmartShift{dev: d, deviceIdx: deviceIdx, featureIdx: idx, readFn: 0x10, writeFn: 0x20}, nil
	}
	return nil, errors.New("hidpp: device does not support SmartShift (0x2110/0x2111)")
}

func (s *SmartShift) Get() (mode RatchetMode, threshold, thresholdDefault byte, err error) {
	resp, err := s.dev.callShort(s.deviceIdx, s.featureIdx, s.readFn, [4]byte{})
	if err != nil {
		return 0, 0, 0, err
	}
	if len(resp) < 7 {
		return 0, 0, 0, fmt.Errorf("hidpp: short response reading SmartShift: % x", resp)
	}
	return RatchetMode(resp[4]), resp[5], resp[6], nil
}

func (s *SmartShift) set(mode RatchetMode, threshold, thresholdDefault byte) error {
	params := [4]byte{byte(mode), threshold, thresholdDefault, 0}
	_, err := s.dev.callShort(s.deviceIdx, s.featureIdx, s.writeFn, params)
	return err
}

func (s *SmartShift) Enable(threshold byte) error {
	if threshold == 0 {
		threshold = 16 // device's own out-of-box default
	}
	return s.set(ModeRatchet, threshold, 0)
}

func (s *SmartShift) Disable(freespin bool) error {
	if freespin {
		return s.set(ModeFreespin, 0, 0)
	}
	return s.set(ModeRatchet, 0xFF, 0xFF)
}
