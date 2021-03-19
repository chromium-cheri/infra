// Package assertions contains GoConvey assertions used by pinpoint.
// Like the GoConvey package, it should be dot-imported into tests.
package assertions

import (
	"fmt"

	"github.com/smartystreets/goconvey/convey"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func ShouldBeStatusError(got interface{}, want ...interface{}) string {
	err, ok := got.(error)
	if !ok {
		return fmt.Sprintf("actual value was not of type error: got type %T (value=%v)", got, got)
	}
	wantCode := want[0].(codes.Code)
	s, ok := status.FromError(err)
	if !ok {
		return fmt.Sprintf("error was not a Status error, found %T", err)
	}
	return convey.ShouldEqual(s.Code(), wantCode)
}
