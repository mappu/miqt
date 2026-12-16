package quick

/*

#include "gen_qquickgraphicsconfiguration.h"
#include <stdlib.h>

*/
import "C"

import (
	"runtime"
	"unsafe"
)

type QQuickGraphicsConfiguration struct {
	h  *C.QQuickGraphicsConfiguration
	gc *[1]unsafe.Pointer
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QQuickGraphicsConfiguration) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
}

func (this *QQuickGraphicsConfiguration) cPointer() *C.QQuickGraphicsConfiguration {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QQuickGraphicsConfiguration) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQQuickGraphicsConfiguration constructs the type using only CGO pointers.
func newQQuickGraphicsConfiguration(h *C.QQuickGraphicsConfiguration) *QQuickGraphicsConfiguration {
	if h == nil {
		return nil
	}

	return &QQuickGraphicsConfiguration{h: h}
}

// UnsafeNewQQuickGraphicsConfiguration constructs the type using only unsafe pointers.
func UnsafeNewQQuickGraphicsConfiguration(h unsafe.Pointer) *QQuickGraphicsConfiguration {
	return newQQuickGraphicsConfiguration((*C.QQuickGraphicsConfiguration)(h))
}

// NewQQuickGraphicsConfiguration constructs a new QQuickGraphicsConfiguration object.
func NewQQuickGraphicsConfiguration() *QQuickGraphicsConfiguration {

	return newQQuickGraphicsConfiguration(C.QQuickGraphicsConfiguration_new())
}

// NewQQuickGraphicsConfiguration2 constructs a new QQuickGraphicsConfiguration object.
func NewQQuickGraphicsConfiguration2(other *QQuickGraphicsConfiguration) *QQuickGraphicsConfiguration {
	defer runtime.KeepAlive(other)

	return newQQuickGraphicsConfiguration(C.QQuickGraphicsConfiguration_new2(other.cPointer()))
}

func (this *QQuickGraphicsConfiguration) OperatorAssign(other *QQuickGraphicsConfiguration) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(other)
	C.QQuickGraphicsConfiguration_operatorAssign(this.h, other.cPointer())
}

func QQuickGraphicsConfiguration_PreferredInstanceExtensions() [][]byte {
	var _ma C.struct_miqt_array = C.QQuickGraphicsConfiguration_preferredInstanceExtensions()
	_ret := make([][]byte, int(_ma.len))
	_outCast := unsafe.Slice((*C.struct_miqt_string)(unsafe.Pointer(_ma.data)), int(_ma.len))
	for i := 0; i < int(_ma.len); i++ {
		var _lv_bytearray C.struct_miqt_string = _outCast[i]
		_lv_ret := C.GoBytes(unsafe.Pointer(_lv_bytearray.data), C.int(int64(_lv_bytearray.len)))
		C.free(unsafe.Pointer(_lv_bytearray.data))
		_ret[i] = _lv_ret
	}
	return _ret
}

func (this *QQuickGraphicsConfiguration) SetDeviceExtensions(extensions [][]byte) {
	defer runtime.KeepAlive(this)
	extensions_CArray_ptr := (*C.struct_miqt_string)(C.malloc(C.size_t(int(unsafe.Sizeof(C.struct_miqt_string{})) * len(extensions))))
	defer C.free(unsafe.Pointer(extensions_CArray_ptr))
	extensions_CArray := unsafe.Slice(extensions_CArray_ptr, len(extensions))
	for i := range extensions {
		extensions_i_alias := C.struct_miqt_string{}
		if len(extensions[i]) > 0 {
			extensions_i_alias.data = (*C.char)(unsafe.Pointer(&extensions[i][0]))
		} else {
			extensions_i_alias.data = (*C.char)(unsafe.Pointer(nil))
		}
		extensions_i_alias.len = C.size_t(len(extensions[i]))
		extensions_CArray[i] = extensions_i_alias
	}
	extensions_ma := C.struct_miqt_array{len: C.size_t(len(extensions)), data: unsafe.Pointer(extensions_CArray_ptr)}
	C.QQuickGraphicsConfiguration_setDeviceExtensions(this.h, extensions_ma)
}

func (this *QQuickGraphicsConfiguration) DeviceExtensions() [][]byte {
	defer runtime.KeepAlive(this)
	var _ma C.struct_miqt_array = C.QQuickGraphicsConfiguration_deviceExtensions(this.h)
	_ret := make([][]byte, int(_ma.len))
	_outCast := unsafe.Slice((*C.struct_miqt_string)(unsafe.Pointer(_ma.data)), int(_ma.len))
	for i := 0; i < int(_ma.len); i++ {
		var _lv_bytearray C.struct_miqt_string = _outCast[i]
		_lv_ret := C.GoBytes(unsafe.Pointer(_lv_bytearray.data), C.int(int64(_lv_bytearray.len)))
		C.free(unsafe.Pointer(_lv_bytearray.data))
		_ret[i] = _lv_ret
	}
	return _ret
}

func (this *QQuickGraphicsConfiguration) SetDepthBufferFor2D(enable bool) {
	defer runtime.KeepAlive(this)
	C.QQuickGraphicsConfiguration_setDepthBufferFor2D(this.h, (C.bool)(enable))
}

func (this *QQuickGraphicsConfiguration) IsDepthBufferEnabledFor2D() bool {
	defer runtime.KeepAlive(this)
	return (bool)(C.QQuickGraphicsConfiguration_isDepthBufferEnabledFor2D(this.h))
}

// Delete this object from C++ memory.
func (this *QQuickGraphicsConfiguration) Delete() {
	C.QQuickGraphicsConfiguration_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
func (this *QQuickGraphicsConfiguration) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QQuickGraphicsConfiguration_delete((*C.QQuickGraphicsConfiguration)(gc[0]))
	})
	this.miqtSetGC(gc)
}
