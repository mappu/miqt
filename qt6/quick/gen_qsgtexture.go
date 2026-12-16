package quick

/*

#include "gen_qsgtexture.h"
#include <stdlib.h>

*/
import "C"

import (
	"github.com/mappu/miqt/qt6"
	"runtime"
	"runtime/cgo"
	"unsafe"
)

type QSGTexture__WrapMode int

const (
	QSGTexture__Repeat         QSGTexture__WrapMode = 0
	QSGTexture__ClampToEdge    QSGTexture__WrapMode = 1
	QSGTexture__MirroredRepeat QSGTexture__WrapMode = 2
)

type QSGTexture__Filtering int

const (
	QSGTexture__None    QSGTexture__Filtering = 0
	QSGTexture__Nearest QSGTexture__Filtering = 1
	QSGTexture__Linear  QSGTexture__Filtering = 2
)

type QSGTexture__AnisotropyLevel int

const (
	QSGTexture__AnisotropyNone QSGTexture__AnisotropyLevel = 0
	QSGTexture__Anisotropy2x   QSGTexture__AnisotropyLevel = 1
	QSGTexture__Anisotropy4x   QSGTexture__AnisotropyLevel = 2
	QSGTexture__Anisotropy8x   QSGTexture__AnisotropyLevel = 3
	QSGTexture__Anisotropy16x  QSGTexture__AnisotropyLevel = 4
)

type QSGTexture struct {
	h  *C.QSGTexture
	gc *[1]unsafe.Pointer
	*qt6.QObject
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QSGTexture) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
}

func (this *QSGTexture) cPointer() *C.QSGTexture {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QSGTexture) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQSGTexture constructs the type using only CGO pointers.
func newQSGTexture(h *C.QSGTexture) *QSGTexture {
	if h == nil {
		return nil
	}
	var outptr_QObject *C.QObject = nil
	C.QSGTexture_virtbase(h, &outptr_QObject)

	return &QSGTexture{h: h,
		QObject: qt6.UnsafeNewQObject(unsafe.Pointer(outptr_QObject))}
}

// UnsafeNewQSGTexture constructs the type using only unsafe pointers.
func UnsafeNewQSGTexture(h unsafe.Pointer) *QSGTexture {
	return newQSGTexture((*C.QSGTexture)(h))
}

// NewQSGTexture constructs a new QSGTexture object.
func NewQSGTexture() *QSGTexture {

	return newQSGTexture(C.QSGTexture_new())
}

func (this *QSGTexture) MetaObject() *qt6.QMetaObject {
	return qt6.UnsafeNewQMetaObject(unsafe.Pointer(C.QSGTexture_metaObject(this.h)))
}

func (this *QSGTexture) Metacast(param1 string) unsafe.Pointer {
	param1_Cstring := C.CString(param1)
	defer C.free(unsafe.Pointer(param1_Cstring))
	return (unsafe.Pointer)(C.QSGTexture_metacast(this.h, param1_Cstring))
}

func QSGTexture_Tr(s string) string {
	s_Cstring := C.CString(s)
	defer C.free(unsafe.Pointer(s_Cstring))
	var _ms C.struct_miqt_string = C.QSGTexture_tr(s_Cstring)
	_ret := C.GoStringN(_ms.data, C.int(int64(_ms.len)))
	C.free(unsafe.Pointer(_ms.data))
	return _ret
}

func (this *QSGTexture) ComparisonKey() int64 {
	return (int64)(C.QSGTexture_comparisonKey(this.h))
}

func (this *QSGTexture) TextureSize() *qt6.QSize {
	_goptr := qt6.UnsafeNewQSize(unsafe.Pointer(C.QSGTexture_textureSize(this.h)))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QSGTexture) HasAlphaChannel() bool {
	return (bool)(C.QSGTexture_hasAlphaChannel(this.h))
}

func (this *QSGTexture) HasMipmaps() bool {
	return (bool)(C.QSGTexture_hasMipmaps(this.h))
}

func (this *QSGTexture) NormalizedTextureSubRect() *qt6.QRectF {
	_goptr := qt6.UnsafeNewQRectF(unsafe.Pointer(C.QSGTexture_normalizedTextureSubRect(this.h)))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QSGTexture) IsAtlasTexture() bool {
	return (bool)(C.QSGTexture_isAtlasTexture(this.h))
}

func (this *QSGTexture) SetMipmapFiltering(filter QSGTexture__Filtering) {
	C.QSGTexture_setMipmapFiltering(this.h, (C.int)(filter))
}

func (this *QSGTexture) MipmapFiltering() QSGTexture__Filtering {
	return (QSGTexture__Filtering)(C.QSGTexture_mipmapFiltering(this.h))
}

func (this *QSGTexture) SetFiltering(filter QSGTexture__Filtering) {
	C.QSGTexture_setFiltering(this.h, (C.int)(filter))
}

func (this *QSGTexture) Filtering() QSGTexture__Filtering {
	return (QSGTexture__Filtering)(C.QSGTexture_filtering(this.h))
}

func (this *QSGTexture) SetAnisotropyLevel(level QSGTexture__AnisotropyLevel) {
	C.QSGTexture_setAnisotropyLevel(this.h, (C.int)(level))
}

func (this *QSGTexture) AnisotropyLevel() QSGTexture__AnisotropyLevel {
	return (QSGTexture__AnisotropyLevel)(C.QSGTexture_anisotropyLevel(this.h))
}

func (this *QSGTexture) SetHorizontalWrapMode(hwrap QSGTexture__WrapMode) {
	C.QSGTexture_setHorizontalWrapMode(this.h, (C.int)(hwrap))
}

func (this *QSGTexture) HorizontalWrapMode() QSGTexture__WrapMode {
	return (QSGTexture__WrapMode)(C.QSGTexture_horizontalWrapMode(this.h))
}

func (this *QSGTexture) SetVerticalWrapMode(vwrap QSGTexture__WrapMode) {
	C.QSGTexture_setVerticalWrapMode(this.h, (C.int)(vwrap))
}

func (this *QSGTexture) VerticalWrapMode() QSGTexture__WrapMode {
	return (QSGTexture__WrapMode)(C.QSGTexture_verticalWrapMode(this.h))
}

func (this *QSGTexture) ConvertToNormalizedSourceRect(rect *qt6.QRectF) *qt6.QRectF {
	defer runtime.KeepAlive(rect)
	_goptr := qt6.UnsafeNewQRectF(unsafe.Pointer(C.QSGTexture_convertToNormalizedSourceRect(this.h, (*C.QRectF)(rect.UnsafePointer()))))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func QSGTexture_Tr2(s string, c string) string {
	s_Cstring := C.CString(s)
	defer C.free(unsafe.Pointer(s_Cstring))
	c_Cstring := C.CString(c)
	defer C.free(unsafe.Pointer(c_Cstring))
	var _ms C.struct_miqt_string = C.QSGTexture_tr2(s_Cstring, c_Cstring)
	_ret := C.GoStringN(_ms.data, C.int(int64(_ms.len)))
	C.free(unsafe.Pointer(_ms.data))
	return _ret
}

func QSGTexture_Tr3(s string, c string, n int) string {
	s_Cstring := C.CString(s)
	defer C.free(unsafe.Pointer(s_Cstring))
	c_Cstring := C.CString(c)
	defer C.free(unsafe.Pointer(c_Cstring))
	var _ms C.struct_miqt_string = C.QSGTexture_tr3(s_Cstring, c_Cstring, (C.int)(n))
	_ret := C.GoStringN(_ms.data, C.int(int64(_ms.len)))
	C.free(unsafe.Pointer(_ms.data))
	return _ret
}

// ResolveInterface can only be called from a QSGTexture that was directly constructed.
func (this *QSGTexture) ResolveInterface(name string, revision int) unsafe.Pointer {
	name_Cstring := C.CString(name)
	defer C.free(unsafe.Pointer(name_Cstring))

	var _dynamic_cast_ok C.bool = false
	_method_ret := (unsafe.Pointer)(C.QSGTexture_protectedbase_resolveInterface(&_dynamic_cast_ok, unsafe.Pointer(this.h), name_Cstring, (C.int)(revision)))

	if !_dynamic_cast_ok {
		panic("miqt: can only call protected methods for directly constructed types")
	}

	return _method_ret

}

// Sender can only be called from a QSGTexture that was directly constructed.
func (this *QSGTexture) Sender() *qt6.QObject {

	var _dynamic_cast_ok C.bool = false
	_method_ret := qt6.UnsafeNewQObject(unsafe.Pointer(C.QSGTexture_protectedbase_sender(&_dynamic_cast_ok, unsafe.Pointer(this.h))))

	if !_dynamic_cast_ok {
		panic("miqt: can only call protected methods for directly constructed types")
	}

	return _method_ret

}

// SenderSignalIndex can only be called from a QSGTexture that was directly constructed.
func (this *QSGTexture) SenderSignalIndex() int {

	var _dynamic_cast_ok C.bool = false
	_method_ret := (int)(C.QSGTexture_protectedbase_senderSignalIndex(&_dynamic_cast_ok, unsafe.Pointer(this.h)))

	if !_dynamic_cast_ok {
		panic("miqt: can only call protected methods for directly constructed types")
	}

	return _method_ret

}

// Receivers can only be called from a QSGTexture that was directly constructed.
func (this *QSGTexture) Receivers(signal string) int {
	signal_Cstring := C.CString(signal)
	defer C.free(unsafe.Pointer(signal_Cstring))

	var _dynamic_cast_ok C.bool = false
	_method_ret := (int)(C.QSGTexture_protectedbase_receivers(&_dynamic_cast_ok, unsafe.Pointer(this.h), signal_Cstring))

	if !_dynamic_cast_ok {
		panic("miqt: can only call protected methods for directly constructed types")
	}

	return _method_ret

}

// IsSignalConnected can only be called from a QSGTexture that was directly constructed.
func (this *QSGTexture) IsSignalConnected(signal *qt6.QMetaMethod) bool {
	defer runtime.KeepAlive(signal)

	var _dynamic_cast_ok C.bool = false
	_method_ret := (bool)(C.QSGTexture_protectedbase_isSignalConnected(&_dynamic_cast_ok, unsafe.Pointer(this.h), (*C.QMetaMethod)(signal.UnsafePointer())))

	if !_dynamic_cast_ok {
		panic("miqt: can only call protected methods for directly constructed types")
	}

	return _method_ret

}
func (this *QSGTexture) OnComparisonKey(slot func() int64) {
	ok := C.QSGTexture_override_virtual_comparisonKey(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGTexture_comparisonKey
func miqt_exec_callback_QSGTexture_comparisonKey(self *C.QSGTexture, cb C.intptr_t) C.longlong {
	gofunc, ok := cgo.Handle(cb).Value().(func() int64)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc()

	return (C.longlong)(virtualReturn)

}
func (this *QSGTexture) OnTextureSize(slot func() *qt6.QSize) {
	ok := C.QSGTexture_override_virtual_textureSize(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGTexture_textureSize
func miqt_exec_callback_QSGTexture_textureSize(self *C.QSGTexture, cb C.intptr_t) *C.QSize {
	gofunc, ok := cgo.Handle(cb).Value().(func() *qt6.QSize)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc()
	defer runtime.KeepAlive(virtualReturn)

	return C.QSGTexture_virtualreturncopy_QSize((*C.QSize)(virtualReturn.UnsafePointer()))

}
func (this *QSGTexture) OnHasAlphaChannel(slot func() bool) {
	ok := C.QSGTexture_override_virtual_hasAlphaChannel(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGTexture_hasAlphaChannel
func miqt_exec_callback_QSGTexture_hasAlphaChannel(self *C.QSGTexture, cb C.intptr_t) C.bool {
	gofunc, ok := cgo.Handle(cb).Value().(func() bool)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc()

	return (C.bool)(virtualReturn)

}
func (this *QSGTexture) OnHasMipmaps(slot func() bool) {
	ok := C.QSGTexture_override_virtual_hasMipmaps(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGTexture_hasMipmaps
func miqt_exec_callback_QSGTexture_hasMipmaps(self *C.QSGTexture, cb C.intptr_t) C.bool {
	gofunc, ok := cgo.Handle(cb).Value().(func() bool)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc()

	return (C.bool)(virtualReturn)

}

func (this *QSGTexture) callVirtualBase_NormalizedTextureSubRect() *qt6.QRectF {

	_goptr := qt6.UnsafeNewQRectF(unsafe.Pointer(C.QSGTexture_virtualbase_normalizedTextureSubRect(unsafe.Pointer(this.h))))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr

}
func (this *QSGTexture) OnNormalizedTextureSubRect(slot func(super func() *qt6.QRectF) *qt6.QRectF) {
	ok := C.QSGTexture_override_virtual_normalizedTextureSubRect(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGTexture_normalizedTextureSubRect
func miqt_exec_callback_QSGTexture_normalizedTextureSubRect(self *C.QSGTexture, cb C.intptr_t) *C.QRectF {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func() *qt6.QRectF) *qt6.QRectF)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc((&QSGTexture{h: self}).callVirtualBase_NormalizedTextureSubRect)
	defer runtime.KeepAlive(virtualReturn)

	return C.QSGTexture_virtualreturncopy_QRectF((*C.QRectF)(virtualReturn.UnsafePointer()))

}

func (this *QSGTexture) callVirtualBase_IsAtlasTexture() bool {

	return (bool)(C.QSGTexture_virtualbase_isAtlasTexture(unsafe.Pointer(this.h)))

}
func (this *QSGTexture) OnIsAtlasTexture(slot func(super func() bool) bool) {
	ok := C.QSGTexture_override_virtual_isAtlasTexture(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGTexture_isAtlasTexture
func miqt_exec_callback_QSGTexture_isAtlasTexture(self *C.QSGTexture, cb C.intptr_t) C.bool {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func() bool) bool)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc((&QSGTexture{h: self}).callVirtualBase_IsAtlasTexture)

	return (C.bool)(virtualReturn)

}

func (this *QSGTexture) callVirtualBase_Event(event *qt6.QEvent) bool {
	defer runtime.KeepAlive(event)

	return (bool)(C.QSGTexture_virtualbase_event(unsafe.Pointer(this.h), (*C.QEvent)(event.UnsafePointer())))

}
func (this *QSGTexture) OnEvent(slot func(super func(event *qt6.QEvent) bool, event *qt6.QEvent) bool) {
	ok := C.QSGTexture_override_virtual_event(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGTexture_event
func miqt_exec_callback_QSGTexture_event(self *C.QSGTexture, cb C.intptr_t, event *C.QEvent) C.bool {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(event *qt6.QEvent) bool, event *qt6.QEvent) bool)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQEvent(unsafe.Pointer(event))

	virtualReturn := gofunc((&QSGTexture{h: self}).callVirtualBase_Event, slotval1)

	return (C.bool)(virtualReturn)

}

func (this *QSGTexture) callVirtualBase_EventFilter(watched *qt6.QObject, event *qt6.QEvent) bool {
	defer runtime.KeepAlive(event)

	return (bool)(C.QSGTexture_virtualbase_eventFilter(unsafe.Pointer(this.h), (*C.QObject)(watched.UnsafePointer()), (*C.QEvent)(event.UnsafePointer())))

}
func (this *QSGTexture) OnEventFilter(slot func(super func(watched *qt6.QObject, event *qt6.QEvent) bool, watched *qt6.QObject, event *qt6.QEvent) bool) {
	ok := C.QSGTexture_override_virtual_eventFilter(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGTexture_eventFilter
func miqt_exec_callback_QSGTexture_eventFilter(self *C.QSGTexture, cb C.intptr_t, watched *C.QObject, event *C.QEvent) C.bool {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(watched *qt6.QObject, event *qt6.QEvent) bool, watched *qt6.QObject, event *qt6.QEvent) bool)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQObject(unsafe.Pointer(watched))

	slotval2 := qt6.UnsafeNewQEvent(unsafe.Pointer(event))

	virtualReturn := gofunc((&QSGTexture{h: self}).callVirtualBase_EventFilter, slotval1, slotval2)

	return (C.bool)(virtualReturn)

}

func (this *QSGTexture) callVirtualBase_TimerEvent(event *qt6.QTimerEvent) {
	defer runtime.KeepAlive(event)

	C.QSGTexture_virtualbase_timerEvent(unsafe.Pointer(this.h), (*C.QTimerEvent)(event.UnsafePointer()))

}
func (this *QSGTexture) OnTimerEvent(slot func(super func(event *qt6.QTimerEvent), event *qt6.QTimerEvent)) {
	ok := C.QSGTexture_override_virtual_timerEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGTexture_timerEvent
func miqt_exec_callback_QSGTexture_timerEvent(self *C.QSGTexture, cb C.intptr_t, event *C.QTimerEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(event *qt6.QTimerEvent), event *qt6.QTimerEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQTimerEvent(unsafe.Pointer(event))

	gofunc((&QSGTexture{h: self}).callVirtualBase_TimerEvent, slotval1)

}

func (this *QSGTexture) callVirtualBase_ChildEvent(event *qt6.QChildEvent) {
	defer runtime.KeepAlive(event)

	C.QSGTexture_virtualbase_childEvent(unsafe.Pointer(this.h), (*C.QChildEvent)(event.UnsafePointer()))

}
func (this *QSGTexture) OnChildEvent(slot func(super func(event *qt6.QChildEvent), event *qt6.QChildEvent)) {
	ok := C.QSGTexture_override_virtual_childEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGTexture_childEvent
func miqt_exec_callback_QSGTexture_childEvent(self *C.QSGTexture, cb C.intptr_t, event *C.QChildEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(event *qt6.QChildEvent), event *qt6.QChildEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQChildEvent(unsafe.Pointer(event))

	gofunc((&QSGTexture{h: self}).callVirtualBase_ChildEvent, slotval1)

}

func (this *QSGTexture) callVirtualBase_CustomEvent(event *qt6.QEvent) {
	defer runtime.KeepAlive(event)

	C.QSGTexture_virtualbase_customEvent(unsafe.Pointer(this.h), (*C.QEvent)(event.UnsafePointer()))

}
func (this *QSGTexture) OnCustomEvent(slot func(super func(event *qt6.QEvent), event *qt6.QEvent)) {
	ok := C.QSGTexture_override_virtual_customEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGTexture_customEvent
func miqt_exec_callback_QSGTexture_customEvent(self *C.QSGTexture, cb C.intptr_t, event *C.QEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(event *qt6.QEvent), event *qt6.QEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQEvent(unsafe.Pointer(event))

	gofunc((&QSGTexture{h: self}).callVirtualBase_CustomEvent, slotval1)

}

func (this *QSGTexture) callVirtualBase_ConnectNotify(signal *qt6.QMetaMethod) {
	defer runtime.KeepAlive(signal)

	C.QSGTexture_virtualbase_connectNotify(unsafe.Pointer(this.h), (*C.QMetaMethod)(signal.UnsafePointer()))

}
func (this *QSGTexture) OnConnectNotify(slot func(super func(signal *qt6.QMetaMethod), signal *qt6.QMetaMethod)) {
	ok := C.QSGTexture_override_virtual_connectNotify(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGTexture_connectNotify
func miqt_exec_callback_QSGTexture_connectNotify(self *C.QSGTexture, cb C.intptr_t, signal *C.QMetaMethod) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(signal *qt6.QMetaMethod), signal *qt6.QMetaMethod))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQMetaMethod(unsafe.Pointer(signal))

	gofunc((&QSGTexture{h: self}).callVirtualBase_ConnectNotify, slotval1)

}

func (this *QSGTexture) callVirtualBase_DisconnectNotify(signal *qt6.QMetaMethod) {
	defer runtime.KeepAlive(signal)

	C.QSGTexture_virtualbase_disconnectNotify(unsafe.Pointer(this.h), (*C.QMetaMethod)(signal.UnsafePointer()))

}
func (this *QSGTexture) OnDisconnectNotify(slot func(super func(signal *qt6.QMetaMethod), signal *qt6.QMetaMethod)) {
	ok := C.QSGTexture_override_virtual_disconnectNotify(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGTexture_disconnectNotify
func miqt_exec_callback_QSGTexture_disconnectNotify(self *C.QSGTexture, cb C.intptr_t, signal *C.QMetaMethod) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(signal *qt6.QMetaMethod), signal *qt6.QMetaMethod))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQMetaMethod(unsafe.Pointer(signal))

	gofunc((&QSGTexture{h: self}).callVirtualBase_DisconnectNotify, slotval1)

}

// Delete this object from C++ memory.
func (this *QSGTexture) Delete() {
	C.QSGTexture_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
// This is a QObject class, so this is unsupported: the bindings do not
// keep it alive during calls into C++, and its parent may delete it.
func (this *QSGTexture) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QSGTexture_delete((*C.QSGTexture)(gc[0]))
	})
	this.miqtSetGC(gc)
}

type QSGDynamicTexture struct {
	h  *C.QSGDynamicTexture
	gc *[1]unsafe.Pointer
	*QSGTexture
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QSGDynamicTexture) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
	this.QSGTexture.miqtSetGC(gc)
}

func (this *QSGDynamicTexture) cPointer() *C.QSGDynamicTexture {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QSGDynamicTexture) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQSGDynamicTexture constructs the type using only CGO pointers.
func newQSGDynamicTexture(h *C.QSGDynamicTexture) *QSGDynamicTexture {
	if h == nil {
		return nil
	}
	var outptr_QSGTexture *C.QSGTexture = nil
	C.QSGDynamicTexture_virtbase(h, &outptr_QSGTexture)

	return &QSGDynamicTexture{h: h,
		QSGTexture: newQSGTexture(outptr_QSGTexture)}
}

// UnsafeNewQSGDynamicTexture constructs the type using only unsafe pointers.
func UnsafeNewQSGDynamicTexture(h unsafe.Pointer) *QSGDynamicTexture {
	return newQSGDynamicTexture((*C.QSGDynamicTexture)(h))
}

// NewQSGDynamicTexture constructs a new QSGDynamicTexture object.
func NewQSGDynamicTexture() *QSGDynamicTexture {

	return newQSGDynamicTexture(C.QSGDynamicTexture_new())
}

func (this *QSGDynamicTexture) MetaObject() *qt6.QMetaObject {
	return qt6.UnsafeNewQMetaObject(unsafe.Pointer(C.QSGDynamicTexture_metaObject(this.h)))
}

func (this *QSGDynamicTexture) Metacast(param1 string) unsafe.Pointer {
	param1_Cstring := C.CString(param1)
	defer C.free(unsafe.Pointer(param1_Cstring))
	return (unsafe.Pointer)(C.QSGDynamicTexture_metacast(this.h, param1_Cstring))
}

func QSGDynamicTexture_Tr(s string) string {
	s_Cstring := C.CString(s)
	defer C.free(unsafe.Pointer(s_Cstring))
	var _ms C.struct_miqt_string = C.QSGDynamicTexture_tr(s_Cstring)
	_ret := C.GoStringN(_ms.data, C.int(int64(_ms.len)))
	C.free(unsafe.Pointer(_ms.data))
	return _ret
}

func (this *QSGDynamicTexture) UpdateTexture() bool {
	return (bool)(C.QSGDynamicTexture_updateTexture(this.h))
}

func QSGDynamicTexture_Tr2(s string, c string) string {
	s_Cstring := C.CString(s)
	defer C.free(unsafe.Pointer(s_Cstring))
	c_Cstring := C.CString(c)
	defer C.free(unsafe.Pointer(c_Cstring))
	var _ms C.struct_miqt_string = C.QSGDynamicTexture_tr2(s_Cstring, c_Cstring)
	_ret := C.GoStringN(_ms.data, C.int(int64(_ms.len)))
	C.free(unsafe.Pointer(_ms.data))
	return _ret
}

func QSGDynamicTexture_Tr3(s string, c string, n int) string {
	s_Cstring := C.CString(s)
	defer C.free(unsafe.Pointer(s_Cstring))
	c_Cstring := C.CString(c)
	defer C.free(unsafe.Pointer(c_Cstring))
	var _ms C.struct_miqt_string = C.QSGDynamicTexture_tr3(s_Cstring, c_Cstring, (C.int)(n))
	_ret := C.GoStringN(_ms.data, C.int(int64(_ms.len)))
	C.free(unsafe.Pointer(_ms.data))
	return _ret
}

// ResolveInterface can only be called from a QSGDynamicTexture that was directly constructed.
func (this *QSGDynamicTexture) ResolveInterface(name string, revision int) unsafe.Pointer {
	name_Cstring := C.CString(name)
	defer C.free(unsafe.Pointer(name_Cstring))

	var _dynamic_cast_ok C.bool = false
	_method_ret := (unsafe.Pointer)(C.QSGDynamicTexture_protectedbase_resolveInterface(&_dynamic_cast_ok, unsafe.Pointer(this.h), name_Cstring, (C.int)(revision)))

	if !_dynamic_cast_ok {
		panic("miqt: can only call protected methods for directly constructed types")
	}

	return _method_ret

}

// Sender can only be called from a QSGDynamicTexture that was directly constructed.
func (this *QSGDynamicTexture) Sender() *qt6.QObject {

	var _dynamic_cast_ok C.bool = false
	_method_ret := qt6.UnsafeNewQObject(unsafe.Pointer(C.QSGDynamicTexture_protectedbase_sender(&_dynamic_cast_ok, unsafe.Pointer(this.h))))

	if !_dynamic_cast_ok {
		panic("miqt: can only call protected methods for directly constructed types")
	}

	return _method_ret

}

// SenderSignalIndex can only be called from a QSGDynamicTexture that was directly constructed.
func (this *QSGDynamicTexture) SenderSignalIndex() int {

	var _dynamic_cast_ok C.bool = false
	_method_ret := (int)(C.QSGDynamicTexture_protectedbase_senderSignalIndex(&_dynamic_cast_ok, unsafe.Pointer(this.h)))

	if !_dynamic_cast_ok {
		panic("miqt: can only call protected methods for directly constructed types")
	}

	return _method_ret

}

// Receivers can only be called from a QSGDynamicTexture that was directly constructed.
func (this *QSGDynamicTexture) Receivers(signal string) int {
	signal_Cstring := C.CString(signal)
	defer C.free(unsafe.Pointer(signal_Cstring))

	var _dynamic_cast_ok C.bool = false
	_method_ret := (int)(C.QSGDynamicTexture_protectedbase_receivers(&_dynamic_cast_ok, unsafe.Pointer(this.h), signal_Cstring))

	if !_dynamic_cast_ok {
		panic("miqt: can only call protected methods for directly constructed types")
	}

	return _method_ret

}

// IsSignalConnected can only be called from a QSGDynamicTexture that was directly constructed.
func (this *QSGDynamicTexture) IsSignalConnected(signal *qt6.QMetaMethod) bool {
	defer runtime.KeepAlive(signal)

	var _dynamic_cast_ok C.bool = false
	_method_ret := (bool)(C.QSGDynamicTexture_protectedbase_isSignalConnected(&_dynamic_cast_ok, unsafe.Pointer(this.h), (*C.QMetaMethod)(signal.UnsafePointer())))

	if !_dynamic_cast_ok {
		panic("miqt: can only call protected methods for directly constructed types")
	}

	return _method_ret

}
func (this *QSGDynamicTexture) OnUpdateTexture(slot func() bool) {
	ok := C.QSGDynamicTexture_override_virtual_updateTexture(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGDynamicTexture_updateTexture
func miqt_exec_callback_QSGDynamicTexture_updateTexture(self *C.QSGDynamicTexture, cb C.intptr_t) C.bool {
	gofunc, ok := cgo.Handle(cb).Value().(func() bool)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc()

	return (C.bool)(virtualReturn)

}
func (this *QSGDynamicTexture) OnComparisonKey(slot func() int64) {
	ok := C.QSGDynamicTexture_override_virtual_comparisonKey(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGDynamicTexture_comparisonKey
func miqt_exec_callback_QSGDynamicTexture_comparisonKey(self *C.QSGDynamicTexture, cb C.intptr_t) C.longlong {
	gofunc, ok := cgo.Handle(cb).Value().(func() int64)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc()

	return (C.longlong)(virtualReturn)

}
func (this *QSGDynamicTexture) OnTextureSize(slot func() *qt6.QSize) {
	ok := C.QSGDynamicTexture_override_virtual_textureSize(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGDynamicTexture_textureSize
func miqt_exec_callback_QSGDynamicTexture_textureSize(self *C.QSGDynamicTexture, cb C.intptr_t) *C.QSize {
	gofunc, ok := cgo.Handle(cb).Value().(func() *qt6.QSize)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc()
	defer runtime.KeepAlive(virtualReturn)

	return C.QSGDynamicTexture_virtualreturncopy_QSize((*C.QSize)(virtualReturn.UnsafePointer()))

}
func (this *QSGDynamicTexture) OnHasAlphaChannel(slot func() bool) {
	ok := C.QSGDynamicTexture_override_virtual_hasAlphaChannel(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGDynamicTexture_hasAlphaChannel
func miqt_exec_callback_QSGDynamicTexture_hasAlphaChannel(self *C.QSGDynamicTexture, cb C.intptr_t) C.bool {
	gofunc, ok := cgo.Handle(cb).Value().(func() bool)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc()

	return (C.bool)(virtualReturn)

}
func (this *QSGDynamicTexture) OnHasMipmaps(slot func() bool) {
	ok := C.QSGDynamicTexture_override_virtual_hasMipmaps(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGDynamicTexture_hasMipmaps
func miqt_exec_callback_QSGDynamicTexture_hasMipmaps(self *C.QSGDynamicTexture, cb C.intptr_t) C.bool {
	gofunc, ok := cgo.Handle(cb).Value().(func() bool)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc()

	return (C.bool)(virtualReturn)

}

func (this *QSGDynamicTexture) callVirtualBase_NormalizedTextureSubRect() *qt6.QRectF {

	_goptr := qt6.UnsafeNewQRectF(unsafe.Pointer(C.QSGDynamicTexture_virtualbase_normalizedTextureSubRect(unsafe.Pointer(this.h))))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr

}
func (this *QSGDynamicTexture) OnNormalizedTextureSubRect(slot func(super func() *qt6.QRectF) *qt6.QRectF) {
	ok := C.QSGDynamicTexture_override_virtual_normalizedTextureSubRect(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGDynamicTexture_normalizedTextureSubRect
func miqt_exec_callback_QSGDynamicTexture_normalizedTextureSubRect(self *C.QSGDynamicTexture, cb C.intptr_t) *C.QRectF {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func() *qt6.QRectF) *qt6.QRectF)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc((&QSGDynamicTexture{h: self}).callVirtualBase_NormalizedTextureSubRect)
	defer runtime.KeepAlive(virtualReturn)

	return C.QSGDynamicTexture_virtualreturncopy_QRectF((*C.QRectF)(virtualReturn.UnsafePointer()))

}

func (this *QSGDynamicTexture) callVirtualBase_IsAtlasTexture() bool {

	return (bool)(C.QSGDynamicTexture_virtualbase_isAtlasTexture(unsafe.Pointer(this.h)))

}
func (this *QSGDynamicTexture) OnIsAtlasTexture(slot func(super func() bool) bool) {
	ok := C.QSGDynamicTexture_override_virtual_isAtlasTexture(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGDynamicTexture_isAtlasTexture
func miqt_exec_callback_QSGDynamicTexture_isAtlasTexture(self *C.QSGDynamicTexture, cb C.intptr_t) C.bool {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func() bool) bool)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc((&QSGDynamicTexture{h: self}).callVirtualBase_IsAtlasTexture)

	return (C.bool)(virtualReturn)

}

func (this *QSGDynamicTexture) callVirtualBase_Event(event *qt6.QEvent) bool {
	defer runtime.KeepAlive(event)

	return (bool)(C.QSGDynamicTexture_virtualbase_event(unsafe.Pointer(this.h), (*C.QEvent)(event.UnsafePointer())))

}
func (this *QSGDynamicTexture) OnEvent(slot func(super func(event *qt6.QEvent) bool, event *qt6.QEvent) bool) {
	ok := C.QSGDynamicTexture_override_virtual_event(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGDynamicTexture_event
func miqt_exec_callback_QSGDynamicTexture_event(self *C.QSGDynamicTexture, cb C.intptr_t, event *C.QEvent) C.bool {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(event *qt6.QEvent) bool, event *qt6.QEvent) bool)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQEvent(unsafe.Pointer(event))

	virtualReturn := gofunc((&QSGDynamicTexture{h: self}).callVirtualBase_Event, slotval1)

	return (C.bool)(virtualReturn)

}

func (this *QSGDynamicTexture) callVirtualBase_EventFilter(watched *qt6.QObject, event *qt6.QEvent) bool {
	defer runtime.KeepAlive(event)

	return (bool)(C.QSGDynamicTexture_virtualbase_eventFilter(unsafe.Pointer(this.h), (*C.QObject)(watched.UnsafePointer()), (*C.QEvent)(event.UnsafePointer())))

}
func (this *QSGDynamicTexture) OnEventFilter(slot func(super func(watched *qt6.QObject, event *qt6.QEvent) bool, watched *qt6.QObject, event *qt6.QEvent) bool) {
	ok := C.QSGDynamicTexture_override_virtual_eventFilter(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGDynamicTexture_eventFilter
func miqt_exec_callback_QSGDynamicTexture_eventFilter(self *C.QSGDynamicTexture, cb C.intptr_t, watched *C.QObject, event *C.QEvent) C.bool {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(watched *qt6.QObject, event *qt6.QEvent) bool, watched *qt6.QObject, event *qt6.QEvent) bool)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQObject(unsafe.Pointer(watched))

	slotval2 := qt6.UnsafeNewQEvent(unsafe.Pointer(event))

	virtualReturn := gofunc((&QSGDynamicTexture{h: self}).callVirtualBase_EventFilter, slotval1, slotval2)

	return (C.bool)(virtualReturn)

}

func (this *QSGDynamicTexture) callVirtualBase_TimerEvent(event *qt6.QTimerEvent) {
	defer runtime.KeepAlive(event)

	C.QSGDynamicTexture_virtualbase_timerEvent(unsafe.Pointer(this.h), (*C.QTimerEvent)(event.UnsafePointer()))

}
func (this *QSGDynamicTexture) OnTimerEvent(slot func(super func(event *qt6.QTimerEvent), event *qt6.QTimerEvent)) {
	ok := C.QSGDynamicTexture_override_virtual_timerEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGDynamicTexture_timerEvent
func miqt_exec_callback_QSGDynamicTexture_timerEvent(self *C.QSGDynamicTexture, cb C.intptr_t, event *C.QTimerEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(event *qt6.QTimerEvent), event *qt6.QTimerEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQTimerEvent(unsafe.Pointer(event))

	gofunc((&QSGDynamicTexture{h: self}).callVirtualBase_TimerEvent, slotval1)

}

func (this *QSGDynamicTexture) callVirtualBase_ChildEvent(event *qt6.QChildEvent) {
	defer runtime.KeepAlive(event)

	C.QSGDynamicTexture_virtualbase_childEvent(unsafe.Pointer(this.h), (*C.QChildEvent)(event.UnsafePointer()))

}
func (this *QSGDynamicTexture) OnChildEvent(slot func(super func(event *qt6.QChildEvent), event *qt6.QChildEvent)) {
	ok := C.QSGDynamicTexture_override_virtual_childEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGDynamicTexture_childEvent
func miqt_exec_callback_QSGDynamicTexture_childEvent(self *C.QSGDynamicTexture, cb C.intptr_t, event *C.QChildEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(event *qt6.QChildEvent), event *qt6.QChildEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQChildEvent(unsafe.Pointer(event))

	gofunc((&QSGDynamicTexture{h: self}).callVirtualBase_ChildEvent, slotval1)

}

func (this *QSGDynamicTexture) callVirtualBase_CustomEvent(event *qt6.QEvent) {
	defer runtime.KeepAlive(event)

	C.QSGDynamicTexture_virtualbase_customEvent(unsafe.Pointer(this.h), (*C.QEvent)(event.UnsafePointer()))

}
func (this *QSGDynamicTexture) OnCustomEvent(slot func(super func(event *qt6.QEvent), event *qt6.QEvent)) {
	ok := C.QSGDynamicTexture_override_virtual_customEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGDynamicTexture_customEvent
func miqt_exec_callback_QSGDynamicTexture_customEvent(self *C.QSGDynamicTexture, cb C.intptr_t, event *C.QEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(event *qt6.QEvent), event *qt6.QEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQEvent(unsafe.Pointer(event))

	gofunc((&QSGDynamicTexture{h: self}).callVirtualBase_CustomEvent, slotval1)

}

func (this *QSGDynamicTexture) callVirtualBase_ConnectNotify(signal *qt6.QMetaMethod) {
	defer runtime.KeepAlive(signal)

	C.QSGDynamicTexture_virtualbase_connectNotify(unsafe.Pointer(this.h), (*C.QMetaMethod)(signal.UnsafePointer()))

}
func (this *QSGDynamicTexture) OnConnectNotify(slot func(super func(signal *qt6.QMetaMethod), signal *qt6.QMetaMethod)) {
	ok := C.QSGDynamicTexture_override_virtual_connectNotify(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGDynamicTexture_connectNotify
func miqt_exec_callback_QSGDynamicTexture_connectNotify(self *C.QSGDynamicTexture, cb C.intptr_t, signal *C.QMetaMethod) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(signal *qt6.QMetaMethod), signal *qt6.QMetaMethod))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQMetaMethod(unsafe.Pointer(signal))

	gofunc((&QSGDynamicTexture{h: self}).callVirtualBase_ConnectNotify, slotval1)

}

func (this *QSGDynamicTexture) callVirtualBase_DisconnectNotify(signal *qt6.QMetaMethod) {
	defer runtime.KeepAlive(signal)

	C.QSGDynamicTexture_virtualbase_disconnectNotify(unsafe.Pointer(this.h), (*C.QMetaMethod)(signal.UnsafePointer()))

}
func (this *QSGDynamicTexture) OnDisconnectNotify(slot func(super func(signal *qt6.QMetaMethod), signal *qt6.QMetaMethod)) {
	ok := C.QSGDynamicTexture_override_virtual_disconnectNotify(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGDynamicTexture_disconnectNotify
func miqt_exec_callback_QSGDynamicTexture_disconnectNotify(self *C.QSGDynamicTexture, cb C.intptr_t, signal *C.QMetaMethod) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(signal *qt6.QMetaMethod), signal *qt6.QMetaMethod))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQMetaMethod(unsafe.Pointer(signal))

	gofunc((&QSGDynamicTexture{h: self}).callVirtualBase_DisconnectNotify, slotval1)

}

// Delete this object from C++ memory.
func (this *QSGDynamicTexture) Delete() {
	C.QSGDynamicTexture_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
// This is a QObject class, so this is unsupported: the bindings do not
// keep it alive during calls into C++, and its parent may delete it.
func (this *QSGDynamicTexture) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QSGDynamicTexture_delete((*C.QSGDynamicTexture)(gc[0]))
	})
	this.miqtSetGC(gc)
}
