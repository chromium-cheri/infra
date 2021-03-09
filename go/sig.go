package main

import (
        "encoding/asn1"
        //"encoding/base64"
        "encoding/hex"
        "fmt"
	"io/ioutil"
        "math/big"
)

func main() {
        // Unwrap base64 URL encoding
        //data, err := base64.RawURLEncoding.DecodeString("MEUCIFDxZTT3m89GWjf8bIzGI94ahhp1s3Vo5LKR-ax8fQfiAiEA60tgefX_OeUCQBiBW68XukFy-3CDYF6BWJAcJmSZ13s")
	data, err := ioutil.ReadFile("signature.sig")
	if err != nil {
                panic(err)
        }

        fmt.Println(hex.Dump(data))

        // Decode ASN.1
        var sig struct {
                R, S *big.Int
        }
        if _, err := asn1.Unmarshal(data, &sig); err != nil {
                panic(err)
        }
        fmt.Printf("R: %x\nS: %x\n", sig.R, sig.S)

        // Write out R and S, padded, to a 64-byte buffer.
        rBytes := sig.R.Bytes()
        sBytes := sig.S.Bytes()
        if len(rBytes) > 32 || len(sBytes) > 32 {
                panic("Not a P-256 signature")
        }

        var buf [64]byte
        copy(buf[32-len(rBytes):], rBytes)
        copy(buf[64-len(sBytes):], sBytes)

        fmt.Printf("%x\n", buf)
}
