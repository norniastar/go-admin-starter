package errors

import (
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
)

func NewCode(code int, message string) error {
	return gerror.NewCode(gcode.New(code, message, nil), message)
}
