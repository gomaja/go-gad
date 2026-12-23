package gad

import "testing"

// TS 23.032 V19.0.0 §§5.3, 5.6 and the field layouts in §7.3.
func TestCheckAxes(t *testing.T) {
	for _, tc := range []struct {
		d     Description
		octet int
	}{
		{EllipsoidPointUncertaintyEllipse{SemiMajor: 1, SemiMinor: 2}, 9},
		{EllipsoidPointAltitudeUncertaintyEllipsoid{SemiMajor: 1, SemiMinor: 2}, 11},
		{HighAccuracyEllipsoidPointUncertaintyEllipse{SemiMajor: 1, SemiMinor: 2}, 11},
		{HighAccuracyEllipsoidPointAltitudeUncertaintyEllipsoid{SemiMajor: 1, SemiMinor: 2}, 14},
		{HighAccuracyEllipsoidPointScalableUncertaintyEllipse{
			SemiMajor: ScalableUncertainty{K: 1}, SemiMinor: ScalableUncertainty{K: 2},
		}, 11},
		{HighAccuracyEllipsoidPointAltitudeScalableUncertaintyEllipsoid{
			SemiMajor: ScalableUncertainty{Extended: true, K: 254},
			SemiMinor: ScalableUncertainty{Extended: true, K: 255},
		}, 14},
	} {
		t.Run(tc.d.Shape().String(), func(t *testing.T) {
			assertFieldError(t, CheckAxes(tc.d), ErrAxisOrder, "Uncertainty semi-minor", tc.octet)
		})
	}
}

func TestCheckAxesAcceptsEqualAxesAndOtherShapes(t *testing.T) {
	for _, c := range shapeCases {
		d, err := Decode(zeroWire(c))
		if err != nil {
			t.Fatal(err)
		}
		if err := CheckAxes(d); err != nil {
			t.Errorf("%s: %v", c.shape, err)
		}
	}
}

func TestCheckAxesIgnoresVerticalUncertainty(t *testing.T) {
	for _, d := range []Description{
		EllipsoidPointAltitudeUncertaintyEllipsoid{SemiMajor: 2, SemiMinor: 1, UncertaintyAltitude: 127},
		HighAccuracyEllipsoidPointAltitudeUncertaintyEllipsoid{SemiMajor: 2, SemiMinor: 2, UncertaintyAltitude: 255},
		HighAccuracyEllipsoidPointAltitudeScalableUncertaintyEllipsoid{
			SemiMajor: ScalableUncertainty{K: 2}, SemiMinor: ScalableUncertainty{K: 1},
			UncertaintyAltitude: ScalableUncertainty{Extended: true, K: 255},
		},
	} {
		if err := CheckAxes(d); err != nil {
			t.Errorf("%s: %v", d.Shape(), err)
		}
	}
}

func TestCheckAxesMixedRanges(t *testing.T) {
	for _, extended := range []bool{false, true} {
		major := ScalableUncertainty{Extended: extended, K: 1}
		minor := ScalableUncertainty{Extended: !extended, K: 2}
		ellipse := &HighAccuracyEllipsoidPointScalableUncertaintyEllipse{SemiMajor: major, SemiMinor: minor}
		ellipsoid := &HighAccuracyEllipsoidPointAltitudeScalableUncertaintyEllipsoid{SemiMajor: major, SemiMinor: minor}
		assertFieldError(t, CheckAxes(ellipse), ErrUncertaintyRange, "Uncertainty semi-minor", 11)
		assertFieldError(t, CheckAxes(ellipsoid), ErrUncertaintyRange, "Uncertainty semi-minor", 14)
	}
}
