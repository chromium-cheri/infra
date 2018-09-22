package frontend

import (
	"testing"

	gomock "github.com/golang/mock/gomock"
	. "github.com/smartystreets/goconvey/convey"
)

func TestLeaker(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	m := NewMockLeaker(ctrl)

	Convey("this one lies", t, func() {
		m.EXPECT().Echo(gomock.Any()).AnyTimes().Return(4)
		So(m.Echo(1), ShouldEqual, 4)
	})

	// This will fail
	Convey("and this one dies", t, func() {
		m.EXPECT().Echo(2).AnyTimes().Return(2)
		So(m.Echo(2), ShouldEqual, 2)
	})

	// Change Convey on line 5 to SkipConvey to see this failure
	Convey("and this one leads to unhelpful error message", t, func() {
		So(m.NeverCall(), ShouldBeNil)
	})
}
