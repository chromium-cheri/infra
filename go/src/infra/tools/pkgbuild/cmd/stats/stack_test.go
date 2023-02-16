package main

import (
	"fmt"
	. "github.com/smartystreets/goconvey/convey"
	"testing"
)

func TestCustomStack(t *testing.T) {
	t.Parallel()

	Convey("Stack tests", t, func() {
		s := NewStack()

		Convey("Empty", func() {
			So(s.Size, ShouldEqual, 0)
			So(s.IsEmpty(), ShouldBeTrue)
		})
		Convey("Adding and removing single item", func() {
			s.Push("single")
			So(s.Size, ShouldEqual, 1)
			So(s.Top(), ShouldEqual, "single")
			So(s.IsEmpty(), ShouldBeFalse)
			So(s.Pop(), ShouldEqual, "single")
			So(s.Size, ShouldEqual, 0)
			So(s.IsEmpty(), ShouldBeTrue)

		})
		Convey("Adding and removing multiple items", func() {
			// Testing for the ~curr num of 3pp pkgs
			test_num := 100
			for i := 0; i < test_num; i++ {
				s.Push(fmt.Sprint(i))
				So(s.Size, ShouldEqual, i+1)
				So(s.Top(), ShouldEqual, fmt.Sprint(i))
			}
			for i := test_num; i > 1; i-- {
				So(s.Pop(), ShouldEqual, fmt.Sprint(i-1))
				So(s.Top(), ShouldEqual, fmt.Sprint(i-2))
				So(s.Size, ShouldEqual, i-1)
			}
			So(s.Pop(), ShouldEqual, fmt.Sprint(0))
			So(s.Size, ShouldEqual, 0)
		})
		Convey("Reversed empty stack", func() {
			So(s.Reversed(), ShouldBeEmpty)
		})
		Convey("Reversed single item stack", func() {
			s.Push("single")
			So(s.Reversed(), ShouldResemble, []string{"single"})
		})
		Convey("Reversed multiple item stack", func() {
			sItems := []string{"A", "B", "C"}
			for _, item := range sItems {
				s.Push(item)
			}
			fmt.Println(s.Reversed())
			So(s.Reversed(), ShouldHaveLength, len(sItems))
			So(s.Reversed(), ShouldResemble, []string{"C", "B", "A"})
		})
	})
}
