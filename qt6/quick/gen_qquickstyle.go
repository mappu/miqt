package quick

/*

#include "gen_qquickstyle.h"
#include <stdlib.h>

*/
import "C"

import (
	"runtime"
	"unsafe"
)

type QQuickStyle struct {
	h  *C.QQuickStyle
	gc *[1]unsafe.Pointer
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QQuickStyle) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
}

func (this *QQuickStyle) cPointer() *C.QQuickStyle {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QQuickStyle) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQQuickStyle constructs the type using only CGO pointers.
func newQQuickStyle(h *C.QQuickStyle) *QQuickStyle {
	if h == nil {
		return nil
	}

	return &QQuickStyle{h: h}
}

// UnsafeNewQQuickStyle constructs the type using only unsafe pointers.
func UnsafeNewQQuickStyle(h unsafe.Pointer) *QQuickStyle {
	return newQQuickStyle((*C.QQuickStyle)(h))
}

func QQuickStyle_Name() string {
	var _ms C.struct_miqt_string = C.QQuickStyle_name()
	_ret := C.GoStringN(_ms.data, C.int(int64(_ms.len)))
	C.free(unsafe.Pointer(_ms.data))
	return _ret
}

func QQuickStyle_SetStyle(style string) {
	style_ms := C.struct_miqt_string{}
	style_ms.data = C.CString(style)
	style_ms.len = C.size_t(len(style))
	defer C.free(unsafe.Pointer(style_ms.data))
	C.QQuickStyle_setStyle(style_ms)
}

func QQuickStyle_SetFallbackStyle(style string) {
	style_ms := C.struct_miqt_string{}
	style_ms.data = C.CString(style)
	style_ms.len = C.size_t(len(style))
	defer C.free(unsafe.Pointer(style_ms.data))
	C.QQuickStyle_setFallbackStyle(style_ms)
}

// Delete this object from C++ memory.
func (this *QQuickStyle) Delete() {
	C.QQuickStyle_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
func (this *QQuickStyle) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QQuickStyle_delete((*C.QQuickStyle)(gc[0]))
	})
	this.miqtSetGC(gc)
}
