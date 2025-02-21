package plist

import (
	"encoding/xml"
)

type Content struct {
	Key    []string `xml:"key"`
	Real   []string `xml:"real"`
	Array  []Array  `xml:"array"`
	Dict   []Dict   `xml:"dict"`
	String []string `xml:"string"`
}

type PList struct {
	XMLName xml.Name `xml:"plist"`
	Content
}

type Array struct {
	XMLName xml.Name `xml:"array"`
	Content
}

type Dict struct {
	XMLName xml.Name `xml:"dict"`
	Content
}

func BytesToPList(bytes []byte) (*PList, error) {
	var plist PList
	err := xml.Unmarshal(bytes, &plist)
	if err != nil {
		return nil, err
	}
	return &plist, nil
}

func StringToPList(content string) (*PList, error) {
	return BytesToPList([]byte(content))
}

func ContentToProto(content *Content) *Node {
	out := &Node{}
	out.Key = content.Key
	out.Real = content.Real
	for _, item := range content.Array {
		out.Array = append(out.Array, ArrayToProto(&item))
	}
	for _, item := range content.Dict {
		out.Dict = append(out.Dict, DictToProto(&item))
	}
	for _, item := range content.String {
		out.Str = append(out.Str, item)
	}
	return out
}

func DictToProto(dict *Dict) *Node {
	out := &Node{}
	out.Name = "dict"
	content := ContentToProto(&dict.Content)
	out.Key = content.Key
	out.Real = content.Real
	out.Array = content.Array
	out.Dict = content.Dict
	out.Str = content.Str
	return out
}

func ArrayToProto(array *Array) *Node {
	out := &Node{}
	out.Name = "array"
	content := ContentToProto(&array.Content)
	out.Key = content.Key
	out.Real = content.Real
	out.Array = content.Array
	out.Dict = content.Dict
	out.Str = content.Str
	return out
}


func PlistToProto(plist *Array) *Node {
	out := &Node{}
	out.Name = "array"
	content := ContentToProto(&plist.Content)
	out.Key = content.Key
	out.Real = content.Real
	out.Array = content.Array
	out.Dict = content.Dict
	out.Str = content.Str
	return out
}
