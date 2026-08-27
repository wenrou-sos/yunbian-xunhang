package domain

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
)

type ID string

func NewID(prefix string) ID {
	var raw [10]byte
	if _, err := rand.Read(raw[:]); err != nil {
		panic("secure identifier generation failed: " + err.Error())
	}
	return ID(prefix + "_" + hex.EncodeToString(raw[:]))
}

func ParseID(value, prefix string) (ID, error) {
	value = strings.TrimSpace(value)
	if len(value) != len(prefix)+1+20 || !strings.HasPrefix(value, prefix+"_") {
		return "", WithDetail(NewError(CodeInvalid, "标识格式不正确"), "id", value)
	}
	if _, err := hex.DecodeString(value[len(prefix)+1:]); err != nil {
		return "", WithDetail(NewError(CodeInvalid, "标识格式不正确"), "id", value)
	}
	return ID(value), nil
}

func (id ID) String() string { return string(id) }
func (id ID) Empty() bool    { return id == "" }
