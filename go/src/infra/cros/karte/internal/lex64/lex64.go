package lex64

import (
	"bytes"
	"encoding/base64"
	"strings"
)

const alphabet = "-0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ_abcdefghijklmnopqrstuvwxyz"

var lex64 = base64.NewEncoding(alphabet).WithPadding('=')

func ToString(src []byte) (string, error) {
	buf := new(bytes.Buffer)
	encoder := base64.NewEncoder(lex64, buf)
	_, err := encoder.Write(src)
	if err != nil {
		return "", err
	}
	if err := encoder.Close(); err != nil {
		return "", err
	}
	return string(buf.Bytes()), nil
}

func FromString(encoded string) []byte {
	output := make([]byte, lex64.DecodedLen(len(encoded)))
	decoder := base64.NewDecoder(lex64, strings.NewReader(encoded))
	decoder.Read(output)
	return output
}
