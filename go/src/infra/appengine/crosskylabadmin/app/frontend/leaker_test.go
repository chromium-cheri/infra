package frontend

import (
	"testing"

	gomock "github.com/golang/mock/gomock"
	. "github.com/smartystreets/goconvey/convey"
)

type ConveyReporter struct{}

func (c *ConveyReporter) Errorf(f string, args ...interface{}) {
	Printf(f, args...)
}

func (c *ConveyReporter) Fatalf(f string, args ...interface{}) {
	Printf(f, args...)
	So(false, ShouldBeTrue)
}

func TestLeaker(t *testing.T) {
	Convey("toplvl", t, func() {
		// ctrl := gomock.NewController(t)
		ctrl := gomock.NewController(&ConveyReporter{})
		defer ctrl.Finish()
		m := NewMockLeaker(ctrl)

		Convey("this one lies", func() {
			m.EXPECT().Echo(gomock.Any()).AnyTimes().Return(4)
			So(m.Echo(1), ShouldEqual, 4)
		})

		// This will fail
		SkipConvey("and this one dies", func() {
			m.EXPECT().Echo(2).AnyTimes().Return(2)
			So(m.Echo(2), ShouldEqual, 2)
		})

		// Change Convey on line 5 to SkipConvey to see this failure
		Convey("and this one leads to unhelpful error message", func() {
			So(m.NeverCall(), ShouldBeNil)
		})
	})
}
