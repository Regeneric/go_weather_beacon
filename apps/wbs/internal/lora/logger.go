package lora

import (
	"wbs/internal/hlog"

	"github.com/Regeneric/iot-drivers/libs/sx126x"
)

type LogAdapter struct {
	Log *hlog.SerialLog
}

func (l LogAdapter) With(kv ...any) sx126x.Logger { return l }
func (l LogAdapter) Debug(msg string, kv ...any)  { l.Log.Debug(msg, kv...) }
func (l LogAdapter) Info(msg string, kv ...any)   { l.Log.Info(msg, kv...) }
func (l LogAdapter) Warn(msg string, kv ...any)   { l.Log.Warn(msg, kv...) }
func (l LogAdapter) Error(msg string, kv ...any)  { l.Log.Error(msg, kv...) }
