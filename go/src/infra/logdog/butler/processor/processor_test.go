package processor

import (
	. "github.com/smartystreets/goconvey/convey"
	"testing"

	"infra/logdog/types"
)

func TestProcessorRegistry(t *testing.T) {
	Convey(`Processor for text MIME type is TextProcessor.`, t, func() {
		proc, err := GetForMIMEType(types.ContentTypeText)
		So(err, ShouldBeNil)
		So(proc, ShouldHaveSameTypeAs, new(TextProcessor))
	})

	Convey(`Processor for binary MIME type is BinaryProcessor.`, t, func() {
		proc, err := GetForMIMEType(types.ContentTypeBinary)
		So(err, ShouldBeNil)
		So(proc, ShouldHaveSameTypeAs, new(BinaryProcessor))
	})

	Convey(`Given an empty ProcessorRegistry`, t, func() {
		reg := new(ProcessorRegistry)

		Convey(`Lookup when empty should return nil.`, func() {
			_, err := reg.GetForMIMEType(types.ContentTypeText)
			So(err, ShouldNotBeNil)
		})

		Convey(`When populated with ContentTypeText.`, func() {
			reg.RegisterMIMEType(types.ContentTypeText, func() Processor { return nil })

			Convey(`Lookup for unregistered type should return nil.`, func() {
				_, err := reg.GetForMIMEType(types.ContentTypeBinary)
				So(err, ShouldNotBeNil)
			})

			Convey(`Duplicate regirations should panic.`, func() {
				So(func() {
					reg.RegisterMIMEType(types.ContentTypeText, func() Processor { return nil })
				}, ShouldPanic)
			})
		})
	})
}
