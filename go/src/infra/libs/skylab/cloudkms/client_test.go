package cloudkms

import (
	"context"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	"go.chromium.org/luci/hardcoded/chromeinfra"
)

const keyPath = "projects/cros-test-platform-kms/locations/global/keyRings/tko/cryptoKeys/default"

const encrypted = "CiQAoNHXvpcyi2RC7zBq59dAteQr18b2x1GHwjJDpp3q4cxgOMkSNAAbR4ToOKMp2Hn/5qRtRZq5L74kuv0RUNdaS3gC/WTvogTAHzQ/VKxD3x4nVAKRx/NzYUo="

func TestDecrypt(t *testing.T) {
	Convey("Encrypted string decrypts to the expected result", t, func() {
		ctx := context.Background()
		o := chromeinfra.DefaultAuthOptions()
		o.ServiceAccountJSONPath = "/creds/service_accounts/chromeos-vm-bot-experimental.json"

		c, err := NewClient(ctx, o, keyPath)
		So(err, ShouldBeNil)

		content, err := c.Decrypt(encrypted)
		So(err, ShouldBeNil)
		So(string(content), ShouldEqual, "encrypt me\n")
	})
}
