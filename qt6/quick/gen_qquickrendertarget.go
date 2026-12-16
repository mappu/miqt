package quick

/*

#include "gen_qquickrendertarget.h"
#include <stdlib.h>

*/
import "C"

import (
	"github.com/mappu/miqt/qt6"
	"runtime"
	"unsafe"
)

type QQuickRenderTarget struct {
	h  *C.QQuickRenderTarget
	gc *[1]unsafe.Pointer
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QQuickRenderTarget) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
}

func (this *QQuickRenderTarget) cPointer() *C.QQuickRenderTarget {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QQuickRenderTarget) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQQuickRenderTarget constructs the type using only CGO pointers.
func newQQuickRenderTarget(h *C.QQuickRenderTarget) *QQuickRenderTarget {
	if h == nil {
		return nil
	}

	return &QQuickRenderTarget{h: h}
}

// UnsafeNewQQuickRenderTarget constructs the type using only unsafe pointers.
func UnsafeNewQQuickRenderTarget(h unsafe.Pointer) *QQuickRenderTarget {
	return newQQuickRenderTarget((*C.QQuickRenderTarget)(h))
}

// NewQQuickRenderTarget constructs a new QQuickRenderTarget object.
func NewQQuickRenderTarget() *QQuickRenderTarget {

	return newQQuickRenderTarget(C.QQuickRenderTarget_new())
}

// NewQQuickRenderTarget2 constructs a new QQuickRenderTarget object.
func NewQQuickRenderTarget2(other *QQuickRenderTarget) *QQuickRenderTarget {
	defer runtime.KeepAlive(other)

	return newQQuickRenderTarget(C.QQuickRenderTarget_new2(other.cPointer()))
}

func (this *QQuickRenderTarget) OperatorAssign(other *QQuickRenderTarget) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(other)
	C.QQuickRenderTarget_operatorAssign(this.h, other.cPointer())
}

func (this *QQuickRenderTarget) IsNull() bool {
	defer runtime.KeepAlive(this)
	return (bool)(C.QQuickRenderTarget_isNull(this.h))
}

func (this *QQuickRenderTarget) DevicePixelRatio() float64 {
	defer runtime.KeepAlive(this)
	return (float64)(C.QQuickRenderTarget_devicePixelRatio(this.h))
}

func (this *QQuickRenderTarget) SetDevicePixelRatio(ratio float64) {
	defer runtime.KeepAlive(this)
	C.QQuickRenderTarget_setDevicePixelRatio(this.h, (C.double)(ratio))
}

func (this *QQuickRenderTarget) MirrorVertically() bool {
	defer runtime.KeepAlive(this)
	return (bool)(C.QQuickRenderTarget_mirrorVertically(this.h))
}

func (this *QQuickRenderTarget) SetMirrorVertically(enable bool) {
	defer runtime.KeepAlive(this)
	C.QQuickRenderTarget_setMirrorVertically(this.h, (C.bool)(enable))
}

func QQuickRenderTarget_FromOpenGLTexture(textureId uint, format uint, pixelSize *qt6.QSize) *QQuickRenderTarget {
	defer runtime.KeepAlive(pixelSize)
	_goptr := newQQuickRenderTarget(C.QQuickRenderTarget_fromOpenGLTexture((C.uint)(textureId), (C.uint)(format), (*C.QSize)(pixelSize.UnsafePointer())))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func QQuickRenderTarget_FromOpenGLTexture2(textureId uint, pixelSize *qt6.QSize) *QQuickRenderTarget {
	defer runtime.KeepAlive(pixelSize)
	_goptr := newQQuickRenderTarget(C.QQuickRenderTarget_fromOpenGLTexture2((C.uint)(textureId), (*C.QSize)(pixelSize.UnsafePointer())))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func QQuickRenderTarget_FromOpenGLRenderBuffer(renderbufferId uint, pixelSize *qt6.QSize) *QQuickRenderTarget {
	defer runtime.KeepAlive(pixelSize)
	_goptr := newQQuickRenderTarget(C.QQuickRenderTarget_fromOpenGLRenderBuffer((C.uint)(renderbufferId), (*C.QSize)(pixelSize.UnsafePointer())))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func QQuickRenderTarget_FromPaintDevice(device *qt6.QPaintDevice) *QQuickRenderTarget {
	defer runtime.KeepAlive(device)
	_goptr := newQQuickRenderTarget(C.QQuickRenderTarget_fromPaintDevice((*C.QPaintDevice)(device.UnsafePointer())))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func QQuickRenderTarget_FromOpenGLTexture3(textureId uint, format uint, pixelSize *qt6.QSize, sampleCount int) *QQuickRenderTarget {
	defer runtime.KeepAlive(pixelSize)
	_goptr := newQQuickRenderTarget(C.QQuickRenderTarget_fromOpenGLTexture3((C.uint)(textureId), (C.uint)(format), (*C.QSize)(pixelSize.UnsafePointer()), (C.int)(sampleCount)))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func QQuickRenderTarget_FromOpenGLTexture4(textureId uint, pixelSize *qt6.QSize, sampleCount int) *QQuickRenderTarget {
	defer runtime.KeepAlive(pixelSize)
	_goptr := newQQuickRenderTarget(C.QQuickRenderTarget_fromOpenGLTexture4((C.uint)(textureId), (*C.QSize)(pixelSize.UnsafePointer()), (C.int)(sampleCount)))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func QQuickRenderTarget_FromOpenGLRenderBuffer2(renderbufferId uint, pixelSize *qt6.QSize, sampleCount int) *QQuickRenderTarget {
	defer runtime.KeepAlive(pixelSize)
	_goptr := newQQuickRenderTarget(C.QQuickRenderTarget_fromOpenGLRenderBuffer2((C.uint)(renderbufferId), (*C.QSize)(pixelSize.UnsafePointer()), (C.int)(sampleCount)))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

// Delete this object from C++ memory.
func (this *QQuickRenderTarget) Delete() {
	C.QQuickRenderTarget_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
func (this *QQuickRenderTarget) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QQuickRenderTarget_delete((*C.QQuickRenderTarget)(gc[0]))
	})
	this.miqtSetGC(gc)
}
