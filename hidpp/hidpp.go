package hidpp

import (
	"errors"
	"fmt"
	"time"

	hid "github.com/sstallion/go-hid"
)

type Device struct {
	hd *hid.Device
}

func FindDevice(vid, pid, usagePage uint16) (*hid.Device, error) {
	var path, fallback string
	err := hid.Enumerate(vid, pid, func(info *hid.DeviceInfo) error {
		if fallback == "" {
			fallback = info.Path
		}
		if usagePage != 0 && info.UsagePage == usagePage {
			path = info.Path
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if path == "" && usagePage == 0 {
		path = fallback
	}
	if path == "" {
		return nil, fmt.Errorf("hidpp: no interface with usage page 0x%04x for vid=0x%04x pid=0x%04x (run the list command to see available usage pages)", usagePage, vid, pid)
	}
	return hid.OpenPath(path)
}

func Open(vid, pid, usagePage uint16) (*Device, error) {
	hd, err := FindDevice(vid, pid, usagePage)
	if err != nil {
		return nil, err
	}
	return &Device{hd: hd}, nil
}

func (d *Device) Close() error { return d.hd.Close() }

func (d *Device) sendLong(deviceIdx, featureIdx, funcSW byte, params [16]byte) error {
	buf := make([]byte, 20)
	buf[0] = 0x11
	buf[1] = deviceIdx
	buf[2] = featureIdx
	buf[3] = funcSW
	copy(buf[4:], params[:])
	_, err := d.hd.Write(buf)
	return err
}

func (d *Device) readReport(timeout time.Duration) ([]byte, error) {
	buf := make([]byte, 20)
	n, err := d.hd.ReadWithTimeout(buf, timeout)
	if err != nil {
		return nil, err
	}
	return buf[:n], nil
}

var ErrHIDPPError = errors.New("hidpp: device returned an error response")

func (d *Device) callShort(deviceIdx, featureIdx, funcSW byte, params [4]byte) ([]byte, error) {
	var long [16]byte
	copy(long[:], params[:])
	if err := d.sendLong(deviceIdx, featureIdx, funcSW, long); err != nil {
		return nil, err
	}
	for i := 0; i < 5; i++ {
		resp, err := d.readReport(2 * time.Second)
		if err != nil {
			return nil, err
		}
		if len(resp) < 4 {
			continue
		}
		if (resp[0] == 0x10 || resp[0] == 0x11) && resp[2] == 0x8F {
			return nil, fmt.Errorf("%w: code 0x%02x", ErrHIDPPError, resp[5])
		}
		if resp[1] == deviceIdx && resp[2] == featureIdx && (resp[3]&0xF0) == (funcSW&0xF0) {
			return resp, nil
		}
	}
	return nil, errors.New("hidpp: no matching response")
}

const rootFeatureIdx = 0x00

func (d *Device) GetFeatureIndex(deviceIdx byte, featureID uint16) (byte, error) {
	params := [4]byte{byte(featureID >> 8), byte(featureID), 0, 0}
	resp, err := d.callShort(deviceIdx, rootFeatureIdx, 0x00|0x01, params) // function 0, swID 1
	if err != nil {
		return 0, err
	}
	idx := resp[4]
	if idx == 0 {
		return 0, fmt.Errorf("hidpp: feature 0x%04x not supported by this device", featureID)
	}
	return idx, nil
}
