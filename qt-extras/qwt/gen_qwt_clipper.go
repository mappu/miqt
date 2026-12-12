package qwt

/*

#include "gen_qwt_clipper.h"
#include <stdlib.h>

*/
import "C"

import (
	"github.com/mappu/miqt/qt"
	"runtime"
	"unsafe"
)

type QwtClipper struct {
	h  *C.QwtClipper
	gc *[1]unsafe.Pointer
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QwtClipper) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
}

func (this *QwtClipper) cPointer() *C.QwtClipper {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QwtClipper) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQwtClipper constructs the type using only CGO pointers.
func newQwtClipper(h *C.QwtClipper) *QwtClipper {
	if h == nil {
		return nil
	}

	return &QwtClipper{h: h}
}

// UnsafeNewQwtClipper constructs the type using only unsafe pointers.
func UnsafeNewQwtClipper(h unsafe.Pointer) *QwtClipper {
	return newQwtClipper((*C.QwtClipper)(h))
}

func QwtClipper_ClipPolygon(param1 *qt.QRect, param2 *qt.QPolygon) *qt.QPolygon {
	defer runtime.KeepAlive(param1)
	defer runtime.KeepAlive(param2)
	_goptr := qt.UnsafeNewQPolygon(unsafe.Pointer(C.QwtClipper_clipPolygon((*C.QRect)(param1.UnsafePointer()), (*C.QPolygon)(param2.UnsafePointer()))))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func QwtClipper_ClipPolygon2(param1 *qt.QRectF, param2 *qt.QPolygon) *qt.QPolygon {
	defer runtime.KeepAlive(param1)
	defer runtime.KeepAlive(param2)
	_goptr := qt.UnsafeNewQPolygon(unsafe.Pointer(C.QwtClipper_clipPolygon2((*C.QRectF)(param1.UnsafePointer()), (*C.QPolygon)(param2.UnsafePointer()))))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func QwtClipper_ClipPolygonF(param1 *qt.QRectF, param2 *qt.QPolygonF) *qt.QPolygonF {
	defer runtime.KeepAlive(param1)
	defer runtime.KeepAlive(param2)
	_goptr := qt.UnsafeNewQPolygonF(unsafe.Pointer(C.QwtClipper_clipPolygonF((*C.QRectF)(param1.UnsafePointer()), (*C.QPolygonF)(param2.UnsafePointer()))))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func QwtClipper_ClipCircle(param1 *qt.QRectF, param2 *qt.QPointF, radius float64) []QwtInterval {
	defer runtime.KeepAlive(param1)
	defer runtime.KeepAlive(param2)
	var _ma C.struct_miqt_array = C.QwtClipper_clipCircle((*C.QRectF)(param1.UnsafePointer()), (*C.QPointF)(param2.UnsafePointer()), (C.double)(radius))
	_ret := make([]QwtInterval, int(_ma.len))
	_outCast := unsafe.Slice((**C.QwtInterval)(unsafe.Pointer(_ma.data)), int(_ma.len))
	for i := 0; i < int(_ma.len); i++ {
		_vv_goptr := newQwtInterval(_outCast[i])
		_vv_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
		_ret[i] = *_vv_goptr
	}
	return _ret
}

func QwtClipper_ClipPolygon3(param1 *qt.QRect, param2 *qt.QPolygon, closePolygon bool) *qt.QPolygon {
	defer runtime.KeepAlive(param1)
	defer runtime.KeepAlive(param2)
	_goptr := qt.UnsafeNewQPolygon(unsafe.Pointer(C.QwtClipper_clipPolygon3((*C.QRect)(param1.UnsafePointer()), (*C.QPolygon)(param2.UnsafePointer()), (C.bool)(closePolygon))))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func QwtClipper_ClipPolygon4(param1 *qt.QRectF, param2 *qt.QPolygon, closePolygon bool) *qt.QPolygon {
	defer runtime.KeepAlive(param1)
	defer runtime.KeepAlive(param2)
	_goptr := qt.UnsafeNewQPolygon(unsafe.Pointer(C.QwtClipper_clipPolygon4((*C.QRectF)(param1.UnsafePointer()), (*C.QPolygon)(param2.UnsafePointer()), (C.bool)(closePolygon))))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func QwtClipper_ClipPolygonF2(param1 *qt.QRectF, param2 *qt.QPolygonF, closePolygon bool) *qt.QPolygonF {
	defer runtime.KeepAlive(param1)
	defer runtime.KeepAlive(param2)
	_goptr := qt.UnsafeNewQPolygonF(unsafe.Pointer(C.QwtClipper_clipPolygonF2((*C.QRectF)(param1.UnsafePointer()), (*C.QPolygonF)(param2.UnsafePointer()), (C.bool)(closePolygon))))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

// Delete this object from C++ memory.
func (this *QwtClipper) Delete() {
	C.QwtClipper_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
func (this *QwtClipper) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QwtClipper_delete((*C.QwtClipper)(gc[0]))
	})
	this.miqtSetGC(gc)
}
