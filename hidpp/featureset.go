package hidpp

import "fmt"

const featureFeatureSet uint16 = 0x0001

type FeatureEntry struct {
	Index   byte
	ID      uint16
	Type    byte
	Version byte
}

func ListFeatures(d *Device, deviceIdx byte) ([]FeatureEntry, error) {
	fsIdx, err := d.GetFeatureIndex(deviceIdx, featureFeatureSet)
	if err != nil {
		return nil, fmt.Errorf("hidpp: cannot resolve FeatureSet (0x0001): %w", err)
	}

	resp, err := d.callShort(deviceIdx, fsIdx, 0x00, [4]byte{})
	if err != nil {
		return nil, fmt.Errorf("hidpp: getCount failed: %w", err)
	}
	count := resp[4]

	var out []FeatureEntry
	for i := byte(1); i <= count; i++ {
		r, err := d.callShort(deviceIdx, fsIdx, 0x10, [4]byte{i, 0, 0, 0})
		if err != nil {
			return nil, fmt.Errorf("hidpp: getFeatureID(%d) failed: %w", i, err)
		}
		out = append(out, FeatureEntry{
			Index: i,
			ID:    uint16(r[4])<<8 | uint16(r[5]),
			Type:  r[6],
		})
	}
	return out, nil
}
