package gad

// CheckAxes checks horizontal axis order for senders of uncertainty ellipses
// and ellipsoids (TS 23.032 V19.0.0 §§5.3–5.3b, 5.6–5.6b). Equal axes pass.
// It ignores vertical uncertainty and returns nil for other shapes.
// Decode, Validate and Encode leave the axes in their original order.
func CheckAxes(d Description) error {
	if v, ok := d.(interface{ checkAxes() error }); ok {
		return v.checkAxes()
	}
	return nil
}

// The uncertainty codes increase strictly within each range (§§6.2–6.2b).
func checkAxisOrder(major, minor uint8, octet int) error {
	if major < minor {
		return fieldError("Uncertainty semi-minor", octet, ErrAxisOrder, "")
	}
	return nil
}

func checkScalableAxes(major, minor ScalableUncertainty, octet int) error {
	if major.Extended != minor.Extended {
		return fieldError("Uncertainty semi-minor", octet, ErrUncertaintyRange, "")
	}
	return checkAxisOrder(major.K, minor.K, octet)
}

// Semi-minor octets follow TS 23.032 V19.0.0 §§7.3.3–7.3.3b and 7.3.6–7.3.6b.
func (v EllipsoidPointUncertaintyEllipse) checkAxes() error {
	return checkAxisOrder(uint8(v.SemiMajor), uint8(v.SemiMinor), 9)
}

func (v EllipsoidPointAltitudeUncertaintyEllipsoid) checkAxes() error {
	return checkAxisOrder(uint8(v.SemiMajor), uint8(v.SemiMinor), 11)
}

func (v HighAccuracyEllipsoidPointUncertaintyEllipse) checkAxes() error {
	return checkAxisOrder(uint8(v.SemiMajor), uint8(v.SemiMinor), 11)
}

func (v HighAccuracyEllipsoidPointAltitudeUncertaintyEllipsoid) checkAxes() error {
	return checkAxisOrder(uint8(v.SemiMajor), uint8(v.SemiMinor), 14)
}

func (v HighAccuracyEllipsoidPointScalableUncertaintyEllipse) checkAxes() error {
	return checkScalableAxes(v.SemiMajor, v.SemiMinor, 11)
}

func (v HighAccuracyEllipsoidPointAltitudeScalableUncertaintyEllipsoid) checkAxes() error {
	return checkScalableAxes(v.SemiMajor, v.SemiMinor, 14)
}
