package quick

/*

#include "gen_qquickgraphicsdevice.h"
#include <stdlib.h>

*/
import "C"

import (
	"runtime"
	"unsafe"
)

type QQuickGraphicsDevice struct {
	h  *C.QQuickGraphicsDevice
	gc *[1]unsafe.Pointer
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QQuickGraphicsDevice) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
}

func (this *QQuickGraphicsDevice) cPointer() *C.QQuickGraphicsDevice {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QQuickGraphicsDevice) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQQuickGraphicsDevice constructs the type using only CGO pointers.
func newQQuickGraphicsDevice(h *C.QQuickGraphicsDevice) *QQuickGraphicsDevice {
	if h == nil {
		return nil
	}

	return &QQuickGraphicsDevice{h: h}
}

// UnsafeNewQQuickGraphicsDevice constructs the type using only unsafe pointers.
func UnsafeNewQQuickGraphicsDevice(h unsafe.Pointer) *QQuickGraphicsDevice {
	return newQQuickGraphicsDevice((*C.QQuickGraphicsDevice)(h))
}

// NewQQuickGraphicsDevice constructs a new QQuickGraphicsDevice object.
func NewQQuickGraphicsDevice() *QQuickGraphicsDevice {

	return newQQuickGraphicsDevice(C.QQuickGraphicsDevice_new())
}

// NewQQuickGraphicsDevice2 constructs a new QQuickGraphicsDevice object.
func NewQQuickGraphicsDevice2(other *QQuickGraphicsDevice) *QQuickGraphicsDevice {
	defer runtime.KeepAlive(other)

	return newQQuickGraphicsDevice(C.QQuickGraphicsDevice_new2(other.cPointer()))
}

func (this *QQuickGraphicsDevice) OperatorAssign(other *QQuickGraphicsDevice) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(other)
	C.QQuickGraphicsDevice_operatorAssign(this.h, other.cPointer())
}

func (this *QQuickGraphicsDevice) IsNull() bool {
	defer runtime.KeepAlive(this)
	return (bool)(C.QQuickGraphicsDevice_isNull(this.h))
}

// Delete this object from C++ memory.
func (this *QQuickGraphicsDevice) Delete() {
	C.QQuickGraphicsDevice_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
func (this *QQuickGraphicsDevice) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QQuickGraphicsDevice_delete((*C.QQuickGraphicsDevice)(gc[0]))
	})
	this.miqtSetGC(gc)
}
