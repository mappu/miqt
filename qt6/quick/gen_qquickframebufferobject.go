package quick

/*

#include "gen_qquickframebufferobject.h"
#include <stdlib.h>

*/
import "C"

import (
	"github.com/mappu/miqt/qt6"
	"runtime"
	"runtime/cgo"
	"unsafe"
)

type QQuickFramebufferObject struct {
	h  *C.QQuickFramebufferObject
	gc *[1]unsafe.Pointer
	*QQuickItem
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QQuickFramebufferObject) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
	this.QQuickItem.miqtSetGC(gc)
}

func (this *QQuickFramebufferObject) cPointer() *C.QQuickFramebufferObject {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QQuickFramebufferObject) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQQuickFramebufferObject constructs the type using only CGO pointers.
func newQQuickFramebufferObject(h *C.QQuickFramebufferObject) *QQuickFramebufferObject {
	if h == nil {
		return nil
	}
	var outptr_QQuickItem *C.QQuickItem = nil
	C.QQuickFramebufferObject_virtbase(h, &outptr_QQuickItem)

	return &QQuickFramebufferObject{h: h,
		QQuickItem: newQQuickItem(outptr_QQuickItem)}
}

// UnsafeNewQQuickFramebufferObject constructs the type using only unsafe pointers.
func UnsafeNewQQuickFramebufferObject(h unsafe.Pointer) *QQuickFramebufferObject {
	return newQQuickFramebufferObject((*C.QQuickFramebufferObject)(h))
}

// NewQQuickFramebufferObject constructs a new QQuickFramebufferObject object.
func NewQQuickFramebufferObject() *QQuickFramebufferObject {

	return newQQuickFramebufferObject(C.QQuickFramebufferObject_new())
}

// NewQQuickFramebufferObject2 constructs a new QQuickFramebufferObject object.
func NewQQuickFramebufferObject2(parent *QQuickItem) *QQuickFramebufferObject {

	return newQQuickFramebufferObject(C.QQuickFramebufferObject_new2(parent.cPointer()))
}

func (this *QQuickFramebufferObject) MetaObject() *qt6.QMetaObject {
	return qt6.UnsafeNewQMetaObject(unsafe.Pointer(C.QQuickFramebufferObject_metaObject(this.h)))
}

func (this *QQuickFramebufferObject) Metacast(param1 string) unsafe.Pointer {
	param1_Cstring := C.CString(param1)
	defer C.free(unsafe.Pointer(param1_Cstring))
	return (unsafe.Pointer)(C.QQuickFramebufferObject_metacast(this.h, param1_Cstring))
}

func QQuickFramebufferObject_Tr(s string) string {
	s_Cstring := C.CString(s)
	defer C.free(unsafe.Pointer(s_Cstring))
	var _ms C.struct_miqt_string = C.QQuickFramebufferObject_tr(s_Cstring)
	_ret := C.GoStringN(_ms.data, C.int(int64(_ms.len)))
	C.free(unsafe.Pointer(_ms.data))
	return _ret
}

func (this *QQuickFramebufferObject) TextureFollowsItemSize() bool {
	return (bool)(C.QQuickFramebufferObject_textureFollowsItemSize(this.h))
}

func (this *QQuickFramebufferObject) SetTextureFollowsItemSize(follows bool) {
	C.QQuickFramebufferObject_setTextureFollowsItemSize(this.h, (C.bool)(follows))
}

func (this *QQuickFramebufferObject) MirrorVertically() bool {
	return (bool)(C.QQuickFramebufferObject_mirrorVertically(this.h))
}

func (this *QQuickFramebufferObject) SetMirrorVertically(enable bool) {
	C.QQuickFramebufferObject_setMirrorVertically(this.h, (C.bool)(enable))
}

func (this *QQuickFramebufferObject) CreateRenderer() *QQuickFramebufferObject__Renderer {
	return newQQuickFramebufferObject__Renderer(C.QQuickFramebufferObject_createRenderer(this.h))
}

func (this *QQuickFramebufferObject) IsTextureProvider() bool {
	return (bool)(C.QQuickFramebufferObject_isTextureProvider(this.h))
}

func (this *QQuickFramebufferObject) TextureProvider() *QSGTextureProvider {
	return newQSGTextureProvider(C.QQuickFramebufferObject_textureProvider(this.h))
}

func (this *QQuickFramebufferObject) ReleaseResources() {
	C.QQuickFramebufferObject_releaseResources(this.h)
}

func (this *QQuickFramebufferObject) TextureFollowsItemSizeChanged(param1 bool) {
	C.QQuickFramebufferObject_textureFollowsItemSizeChanged(this.h, (C.bool)(param1))
}
func (this *QQuickFramebufferObject) OnTextureFollowsItemSizeChanged(slot func(param1 bool)) {
	C.QQuickFramebufferObject_connect_textureFollowsItemSizeChanged(this.h, C.intptr_t(cgo.NewHandle(slot)))
}

//export miqt_exec_callback_QQuickFramebufferObject_textureFollowsItemSizeChanged
func miqt_exec_callback_QQuickFramebufferObject_textureFollowsItemSizeChanged(cb C.intptr_t, param1 C.bool) {
	gofunc, ok := cgo.Handle(cb).Value().(func(param1 bool))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := (bool)(param1)

	gofunc(slotval1)
}

func (this *QQuickFramebufferObject) MirrorVerticallyChanged(param1 bool) {
	C.QQuickFramebufferObject_mirrorVerticallyChanged(this.h, (C.bool)(param1))
}
func (this *QQuickFramebufferObject) OnMirrorVerticallyChanged(slot func(param1 bool)) {
	C.QQuickFramebufferObject_connect_mirrorVerticallyChanged(this.h, C.intptr_t(cgo.NewHandle(slot)))
}

//export miqt_exec_callback_QQuickFramebufferObject_mirrorVerticallyChanged
func miqt_exec_callback_QQuickFramebufferObject_mirrorVerticallyChanged(cb C.intptr_t, param1 C.bool) {
	gofunc, ok := cgo.Handle(cb).Value().(func(param1 bool))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := (bool)(param1)

	gofunc(slotval1)
}

func QQuickFramebufferObject_Tr2(s string, c string) string {
	s_Cstring := C.CString(s)
	defer C.free(unsafe.Pointer(s_Cstring))
	c_Cstring := C.CString(c)
	defer C.free(unsafe.Pointer(c_Cstring))
	var _ms C.struct_miqt_string = C.QQuickFramebufferObject_tr2(s_Cstring, c_Cstring)
	_ret := C.GoStringN(_ms.data, C.int(int64(_ms.len)))
	C.free(unsafe.Pointer(_ms.data))
	return _ret
}

func QQuickFramebufferObject_Tr3(s string, c string, n int) string {
	s_Cstring := C.CString(s)
	defer C.free(unsafe.Pointer(s_Cstring))
	c_Cstring := C.CString(c)
	defer C.free(unsafe.Pointer(c_Cstring))
	var _ms C.struct_miqt_string = C.QQuickFramebufferObject_tr3(s_Cstring, c_Cstring, (C.int)(n))
	_ret := C.GoStringN(_ms.data, C.int(int64(_ms.len)))
	C.free(unsafe.Pointer(_ms.data))
	return _ret
}

// IsComponentComplete can only be called from a QQuickFramebufferObject that was directly constructed.
func (this *QQuickFramebufferObject) IsComponentComplete() bool {

	var _dynamic_cast_ok C.bool = false
	_method_ret := (bool)(C.QQuickFramebufferObject_protectedbase_isComponentComplete(&_dynamic_cast_ok, unsafe.Pointer(this.h)))

	if !_dynamic_cast_ok {
		panic("miqt: can only call protected methods for directly constructed types")
	}

	return _method_ret

}

// UpdateInputMethod can only be called from a QQuickFramebufferObject that was directly constructed.
func (this *QQuickFramebufferObject) UpdateInputMethod() {

	var _dynamic_cast_ok C.bool = false
	C.QQuickFramebufferObject_protectedbase_updateInputMethod(&_dynamic_cast_ok, unsafe.Pointer(this.h))

	if !_dynamic_cast_ok {
		panic("miqt: can only call protected methods for directly constructed types")
	}

}

// WidthValid can only be called from a QQuickFramebufferObject that was directly constructed.
func (this *QQuickFramebufferObject) WidthValid() bool {

	var _dynamic_cast_ok C.bool = false
	_method_ret := (bool)(C.QQuickFramebufferObject_protectedbase_widthValid(&_dynamic_cast_ok, unsafe.Pointer(this.h)))

	if !_dynamic_cast_ok {
		panic("miqt: can only call protected methods for directly constructed types")
	}

	return _method_ret

}

// HeightValid can only be called from a QQuickFramebufferObject that was directly constructed.
func (this *QQuickFramebufferObject) HeightValid() bool {

	var _dynamic_cast_ok C.bool = false
	_method_ret := (bool)(C.QQuickFramebufferObject_protectedbase_heightValid(&_dynamic_cast_ok, unsafe.Pointer(this.h)))

	if !_dynamic_cast_ok {
		panic("miqt: can only call protected methods for directly constructed types")
	}

	return _method_ret

}

// SetImplicitSize can only be called from a QQuickFramebufferObject that was directly constructed.
func (this *QQuickFramebufferObject) SetImplicitSize(param1 float64, param2 float64) {

	var _dynamic_cast_ok C.bool = false
	C.QQuickFramebufferObject_protectedbase_setImplicitSize(&_dynamic_cast_ok, unsafe.Pointer(this.h), (C.double)(param1), (C.double)(param2))

	if !_dynamic_cast_ok {
		panic("miqt: can only call protected methods for directly constructed types")
	}

}

// Sender can only be called from a QQuickFramebufferObject that was directly constructed.
func (this *QQuickFramebufferObject) Sender() *qt6.QObject {

	var _dynamic_cast_ok C.bool = false
	_method_ret := qt6.UnsafeNewQObject(unsafe.Pointer(C.QQuickFramebufferObject_protectedbase_sender(&_dynamic_cast_ok, unsafe.Pointer(this.h))))

	if !_dynamic_cast_ok {
		panic("miqt: can only call protected methods for directly constructed types")
	}

	return _method_ret

}

// SenderSignalIndex can only be called from a QQuickFramebufferObject that was directly constructed.
func (this *QQuickFramebufferObject) SenderSignalIndex() int {

	var _dynamic_cast_ok C.bool = false
	_method_ret := (int)(C.QQuickFramebufferObject_protectedbase_senderSignalIndex(&_dynamic_cast_ok, unsafe.Pointer(this.h)))

	if !_dynamic_cast_ok {
		panic("miqt: can only call protected methods for directly constructed types")
	}

	return _method_ret

}

// Receivers can only be called from a QQuickFramebufferObject that was directly constructed.
func (this *QQuickFramebufferObject) Receivers(signal string) int {
	signal_Cstring := C.CString(signal)
	defer C.free(unsafe.Pointer(signal_Cstring))

	var _dynamic_cast_ok C.bool = false
	_method_ret := (int)(C.QQuickFramebufferObject_protectedbase_receivers(&_dynamic_cast_ok, unsafe.Pointer(this.h), signal_Cstring))

	if !_dynamic_cast_ok {
		panic("miqt: can only call protected methods for directly constructed types")
	}

	return _method_ret

}

// IsSignalConnected can only be called from a QQuickFramebufferObject that was directly constructed.
func (this *QQuickFramebufferObject) IsSignalConnected(signal *qt6.QMetaMethod) bool {
	defer runtime.KeepAlive(signal)

	var _dynamic_cast_ok C.bool = false
	_method_ret := (bool)(C.QQuickFramebufferObject_protectedbase_isSignalConnected(&_dynamic_cast_ok, unsafe.Pointer(this.h), (*C.QMetaMethod)(signal.UnsafePointer())))

	if !_dynamic_cast_ok {
		panic("miqt: can only call protected methods for directly constructed types")
	}

	return _method_ret

}
func (this *QQuickFramebufferObject) OnCreateRenderer(slot func() *QQuickFramebufferObject__Renderer) {
	ok := C.QQuickFramebufferObject_override_virtual_createRenderer(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickFramebufferObject_createRenderer
func miqt_exec_callback_QQuickFramebufferObject_createRenderer(self *C.QQuickFramebufferObject, cb C.intptr_t) *C.QQuickFramebufferObject__Renderer {
	gofunc, ok := cgo.Handle(cb).Value().(func() *QQuickFramebufferObject__Renderer)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc()
	defer runtime.KeepAlive(virtualReturn)

	return virtualReturn.cPointer()

}

func (this *QQuickFramebufferObject) callVirtualBase_IsTextureProvider() bool {

	return (bool)(C.QQuickFramebufferObject_virtualbase_isTextureProvider(unsafe.Pointer(this.h)))

}
func (this *QQuickFramebufferObject) OnIsTextureProvider(slot func(super func() bool) bool) {
	ok := C.QQuickFramebufferObject_override_virtual_isTextureProvider(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickFramebufferObject_isTextureProvider
func miqt_exec_callback_QQuickFramebufferObject_isTextureProvider(self *C.QQuickFramebufferObject, cb C.intptr_t) C.bool {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func() bool) bool)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc((&QQuickFramebufferObject{h: self}).callVirtualBase_IsTextureProvider)

	return (C.bool)(virtualReturn)

}

func (this *QQuickFramebufferObject) callVirtualBase_TextureProvider() *QSGTextureProvider {

	return newQSGTextureProvider(C.QQuickFramebufferObject_virtualbase_textureProvider(unsafe.Pointer(this.h)))

}
func (this *QQuickFramebufferObject) OnTextureProvider(slot func(super func() *QSGTextureProvider) *QSGTextureProvider) {
	ok := C.QQuickFramebufferObject_override_virtual_textureProvider(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickFramebufferObject_textureProvider
func miqt_exec_callback_QQuickFramebufferObject_textureProvider(self *C.QQuickFramebufferObject, cb C.intptr_t) *C.QSGTextureProvider {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func() *QSGTextureProvider) *QSGTextureProvider)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc((&QQuickFramebufferObject{h: self}).callVirtualBase_TextureProvider)

	return virtualReturn.cPointer()

}

func (this *QQuickFramebufferObject) callVirtualBase_ReleaseResources() {

	C.QQuickFramebufferObject_virtualbase_releaseResources(unsafe.Pointer(this.h))

}
func (this *QQuickFramebufferObject) OnReleaseResources(slot func(super func())) {
	ok := C.QQuickFramebufferObject_override_virtual_releaseResources(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickFramebufferObject_releaseResources
func miqt_exec_callback_QQuickFramebufferObject_releaseResources(self *C.QQuickFramebufferObject, cb C.intptr_t) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func()))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	gofunc((&QQuickFramebufferObject{h: self}).callVirtualBase_ReleaseResources)

}

func (this *QQuickFramebufferObject) callVirtualBase_GeometryChange(newGeometry *qt6.QRectF, oldGeometry *qt6.QRectF) {
	defer runtime.KeepAlive(newGeometry)
	defer runtime.KeepAlive(oldGeometry)

	C.QQuickFramebufferObject_virtualbase_geometryChange(unsafe.Pointer(this.h), (*C.QRectF)(newGeometry.UnsafePointer()), (*C.QRectF)(oldGeometry.UnsafePointer()))

}
func (this *QQuickFramebufferObject) OnGeometryChange(slot func(super func(newGeometry *qt6.QRectF, oldGeometry *qt6.QRectF), newGeometry *qt6.QRectF, oldGeometry *qt6.QRectF)) {
	ok := C.QQuickFramebufferObject_override_virtual_geometryChange(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickFramebufferObject_geometryChange
func miqt_exec_callback_QQuickFramebufferObject_geometryChange(self *C.QQuickFramebufferObject, cb C.intptr_t, newGeometry *C.QRectF, oldGeometry *C.QRectF) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(newGeometry *qt6.QRectF, oldGeometry *qt6.QRectF), newGeometry *qt6.QRectF, oldGeometry *qt6.QRectF))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQRectF(unsafe.Pointer(newGeometry))

	slotval2 := qt6.UnsafeNewQRectF(unsafe.Pointer(oldGeometry))

	gofunc((&QQuickFramebufferObject{h: self}).callVirtualBase_GeometryChange, slotval1, slotval2)

}

func (this *QQuickFramebufferObject) callVirtualBase_UpdatePaintNode(param1 *QSGNode, param2 *QQuickItem__UpdatePaintNodeData) *QSGNode {
	defer runtime.KeepAlive(param1)
	defer runtime.KeepAlive(param2)

	return newQSGNode(C.QQuickFramebufferObject_virtualbase_updatePaintNode(unsafe.Pointer(this.h), param1.cPointer(), param2.cPointer()))

}
func (this *QQuickFramebufferObject) OnUpdatePaintNode(slot func(super func(param1 *QSGNode, param2 *QQuickItem__UpdatePaintNodeData) *QSGNode, param1 *QSGNode, param2 *QQuickItem__UpdatePaintNodeData) *QSGNode) {
	ok := C.QQuickFramebufferObject_override_virtual_updatePaintNode(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickFramebufferObject_updatePaintNode
func miqt_exec_callback_QQuickFramebufferObject_updatePaintNode(self *C.QQuickFramebufferObject, cb C.intptr_t, param1 *C.QSGNode, param2 *C.QQuickItem__UpdatePaintNodeData) *C.QSGNode {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *QSGNode, param2 *QQuickItem__UpdatePaintNodeData) *QSGNode, param1 *QSGNode, param2 *QQuickItem__UpdatePaintNodeData) *QSGNode)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := newQSGNode(param1)

	slotval2 := newQQuickItem__UpdatePaintNodeData(param2)

	virtualReturn := gofunc((&QQuickFramebufferObject{h: self}).callVirtualBase_UpdatePaintNode, slotval1, slotval2)
	defer runtime.KeepAlive(virtualReturn)

	return virtualReturn.cPointer()

}

func (this *QQuickFramebufferObject) callVirtualBase_BoundingRect() *qt6.QRectF {

	_goptr := qt6.UnsafeNewQRectF(unsafe.Pointer(C.QQuickFramebufferObject_virtualbase_boundingRect(unsafe.Pointer(this.h))))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr

}
func (this *QQuickFramebufferObject) OnBoundingRect(slot func(super func() *qt6.QRectF) *qt6.QRectF) {
	ok := C.QQuickFramebufferObject_override_virtual_boundingRect(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickFramebufferObject_boundingRect
func miqt_exec_callback_QQuickFramebufferObject_boundingRect(self *C.QQuickFramebufferObject, cb C.intptr_t) *C.QRectF {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func() *qt6.QRectF) *qt6.QRectF)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc((&QQuickFramebufferObject{h: self}).callVirtualBase_BoundingRect)
	defer runtime.KeepAlive(virtualReturn)

	return C.QQuickFramebufferObject_virtualreturncopy_QRectF((*C.QRectF)(virtualReturn.UnsafePointer()))

}

func (this *QQuickFramebufferObject) callVirtualBase_ClipRect() *qt6.QRectF {

	_goptr := qt6.UnsafeNewQRectF(unsafe.Pointer(C.QQuickFramebufferObject_virtualbase_clipRect(unsafe.Pointer(this.h))))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr

}
func (this *QQuickFramebufferObject) OnClipRect(slot func(super func() *qt6.QRectF) *qt6.QRectF) {
	ok := C.QQuickFramebufferObject_override_virtual_clipRect(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickFramebufferObject_clipRect
func miqt_exec_callback_QQuickFramebufferObject_clipRect(self *C.QQuickFramebufferObject, cb C.intptr_t) *C.QRectF {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func() *qt6.QRectF) *qt6.QRectF)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc((&QQuickFramebufferObject{h: self}).callVirtualBase_ClipRect)
	defer runtime.KeepAlive(virtualReturn)

	return C.QQuickFramebufferObject_virtualreturncopy_QRectF((*C.QRectF)(virtualReturn.UnsafePointer()))

}

func (this *QQuickFramebufferObject) callVirtualBase_Contains(point *qt6.QPointF) bool {
	defer runtime.KeepAlive(point)

	return (bool)(C.QQuickFramebufferObject_virtualbase_contains(unsafe.Pointer(this.h), (*C.QPointF)(point.UnsafePointer())))

}
func (this *QQuickFramebufferObject) OnContains(slot func(super func(point *qt6.QPointF) bool, point *qt6.QPointF) bool) {
	ok := C.QQuickFramebufferObject_override_virtual_contains(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickFramebufferObject_contains
func miqt_exec_callback_QQuickFramebufferObject_contains(self *C.QQuickFramebufferObject, cb C.intptr_t, point *C.QPointF) C.bool {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(point *qt6.QPointF) bool, point *qt6.QPointF) bool)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQPointF(unsafe.Pointer(point))

	virtualReturn := gofunc((&QQuickFramebufferObject{h: self}).callVirtualBase_Contains, slotval1)

	return (C.bool)(virtualReturn)

}

func (this *QQuickFramebufferObject) callVirtualBase_InputMethodQuery(query qt6.InputMethodQuery) *qt6.QVariant {

	_goptr := qt6.UnsafeNewQVariant(unsafe.Pointer(C.QQuickFramebufferObject_virtualbase_inputMethodQuery(unsafe.Pointer(this.h), (C.int)(query))))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr

}
func (this *QQuickFramebufferObject) OnInputMethodQuery(slot func(super func(query qt6.InputMethodQuery) *qt6.QVariant, query qt6.InputMethodQuery) *qt6.QVariant) {
	ok := C.QQuickFramebufferObject_override_virtual_inputMethodQuery(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickFramebufferObject_inputMethodQuery
func miqt_exec_callback_QQuickFramebufferObject_inputMethodQuery(self *C.QQuickFramebufferObject, cb C.intptr_t, query C.int) *C.QVariant {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(query qt6.InputMethodQuery) *qt6.QVariant, query qt6.InputMethodQuery) *qt6.QVariant)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := (qt6.InputMethodQuery)(query)

	virtualReturn := gofunc((&QQuickFramebufferObject{h: self}).callVirtualBase_InputMethodQuery, slotval1)
	defer runtime.KeepAlive(virtualReturn)

	return C.QQuickFramebufferObject_virtualreturncopy_QVariant((*C.QVariant)(virtualReturn.UnsafePointer()))

}

func (this *QQuickFramebufferObject) callVirtualBase_Event(param1 *qt6.QEvent) bool {
	defer runtime.KeepAlive(param1)

	return (bool)(C.QQuickFramebufferObject_virtualbase_event(unsafe.Pointer(this.h), (*C.QEvent)(param1.UnsafePointer())))

}
func (this *QQuickFramebufferObject) OnEvent(slot func(super func(param1 *qt6.QEvent) bool, param1 *qt6.QEvent) bool) {
	ok := C.QQuickFramebufferObject_override_virtual_event(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickFramebufferObject_event
func miqt_exec_callback_QQuickFramebufferObject_event(self *C.QQuickFramebufferObject, cb C.intptr_t, param1 *C.QEvent) C.bool {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QEvent) bool, param1 *qt6.QEvent) bool)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQEvent(unsafe.Pointer(param1))

	virtualReturn := gofunc((&QQuickFramebufferObject{h: self}).callVirtualBase_Event, slotval1)

	return (C.bool)(virtualReturn)

}

func (this *QQuickFramebufferObject) callVirtualBase_ItemChange(param1 QQuickItem__ItemChange, param2 *QQuickItem__ItemChangeData) {
	defer runtime.KeepAlive(param2)

	C.QQuickFramebufferObject_virtualbase_itemChange(unsafe.Pointer(this.h), (C.int)(param1), param2.cPointer())

}
func (this *QQuickFramebufferObject) OnItemChange(slot func(super func(param1 QQuickItem__ItemChange, param2 *QQuickItem__ItemChangeData), param1 QQuickItem__ItemChange, param2 *QQuickItem__ItemChangeData)) {
	ok := C.QQuickFramebufferObject_override_virtual_itemChange(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickFramebufferObject_itemChange
func miqt_exec_callback_QQuickFramebufferObject_itemChange(self *C.QQuickFramebufferObject, cb C.intptr_t, param1 C.int, param2 *C.QQuickItem__ItemChangeData) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 QQuickItem__ItemChange, param2 *QQuickItem__ItemChangeData), param1 QQuickItem__ItemChange, param2 *QQuickItem__ItemChangeData))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := (QQuickItem__ItemChange)(param1)

	slotval2 := newQQuickItem__ItemChangeData(param2)

	gofunc((&QQuickFramebufferObject{h: self}).callVirtualBase_ItemChange, slotval1, slotval2)

}

func (this *QQuickFramebufferObject) callVirtualBase_ClassBegin() {

	C.QQuickFramebufferObject_virtualbase_classBegin(unsafe.Pointer(this.h))

}
func (this *QQuickFramebufferObject) OnClassBegin(slot func(super func())) {
	ok := C.QQuickFramebufferObject_override_virtual_classBegin(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickFramebufferObject_classBegin
func miqt_exec_callback_QQuickFramebufferObject_classBegin(self *C.QQuickFramebufferObject, cb C.intptr_t) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func()))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	gofunc((&QQuickFramebufferObject{h: self}).callVirtualBase_ClassBegin)

}

func (this *QQuickFramebufferObject) callVirtualBase_ComponentComplete() {

	C.QQuickFramebufferObject_virtualbase_componentComplete(unsafe.Pointer(this.h))

}
func (this *QQuickFramebufferObject) OnComponentComplete(slot func(super func())) {
	ok := C.QQuickFramebufferObject_override_virtual_componentComplete(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickFramebufferObject_componentComplete
func miqt_exec_callback_QQuickFramebufferObject_componentComplete(self *C.QQuickFramebufferObject, cb C.intptr_t) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func()))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	gofunc((&QQuickFramebufferObject{h: self}).callVirtualBase_ComponentComplete)

}

func (this *QQuickFramebufferObject) callVirtualBase_KeyPressEvent(event *qt6.QKeyEvent) {
	defer runtime.KeepAlive(event)

	C.QQuickFramebufferObject_virtualbase_keyPressEvent(unsafe.Pointer(this.h), (*C.QKeyEvent)(event.UnsafePointer()))

}
func (this *QQuickFramebufferObject) OnKeyPressEvent(slot func(super func(event *qt6.QKeyEvent), event *qt6.QKeyEvent)) {
	ok := C.QQuickFramebufferObject_override_virtual_keyPressEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickFramebufferObject_keyPressEvent
func miqt_exec_callback_QQuickFramebufferObject_keyPressEvent(self *C.QQuickFramebufferObject, cb C.intptr_t, event *C.QKeyEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(event *qt6.QKeyEvent), event *qt6.QKeyEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQKeyEvent(unsafe.Pointer(event))

	gofunc((&QQuickFramebufferObject{h: self}).callVirtualBase_KeyPressEvent, slotval1)

}

func (this *QQuickFramebufferObject) callVirtualBase_KeyReleaseEvent(event *qt6.QKeyEvent) {
	defer runtime.KeepAlive(event)

	C.QQuickFramebufferObject_virtualbase_keyReleaseEvent(unsafe.Pointer(this.h), (*C.QKeyEvent)(event.UnsafePointer()))

}
func (this *QQuickFramebufferObject) OnKeyReleaseEvent(slot func(super func(event *qt6.QKeyEvent), event *qt6.QKeyEvent)) {
	ok := C.QQuickFramebufferObject_override_virtual_keyReleaseEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickFramebufferObject_keyReleaseEvent
func miqt_exec_callback_QQuickFramebufferObject_keyReleaseEvent(self *C.QQuickFramebufferObject, cb C.intptr_t, event *C.QKeyEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(event *qt6.QKeyEvent), event *qt6.QKeyEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQKeyEvent(unsafe.Pointer(event))

	gofunc((&QQuickFramebufferObject{h: self}).callVirtualBase_KeyReleaseEvent, slotval1)

}

func (this *QQuickFramebufferObject) callVirtualBase_InputMethodEvent(param1 *qt6.QInputMethodEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickFramebufferObject_virtualbase_inputMethodEvent(unsafe.Pointer(this.h), (*C.QInputMethodEvent)(param1.UnsafePointer()))

}
func (this *QQuickFramebufferObject) OnInputMethodEvent(slot func(super func(param1 *qt6.QInputMethodEvent), param1 *qt6.QInputMethodEvent)) {
	ok := C.QQuickFramebufferObject_override_virtual_inputMethodEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickFramebufferObject_inputMethodEvent
func miqt_exec_callback_QQuickFramebufferObject_inputMethodEvent(self *C.QQuickFramebufferObject, cb C.intptr_t, param1 *C.QInputMethodEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QInputMethodEvent), param1 *qt6.QInputMethodEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQInputMethodEvent(unsafe.Pointer(param1))

	gofunc((&QQuickFramebufferObject{h: self}).callVirtualBase_InputMethodEvent, slotval1)

}

func (this *QQuickFramebufferObject) callVirtualBase_FocusInEvent(param1 *qt6.QFocusEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickFramebufferObject_virtualbase_focusInEvent(unsafe.Pointer(this.h), (*C.QFocusEvent)(param1.UnsafePointer()))

}
func (this *QQuickFramebufferObject) OnFocusInEvent(slot func(super func(param1 *qt6.QFocusEvent), param1 *qt6.QFocusEvent)) {
	ok := C.QQuickFramebufferObject_override_virtual_focusInEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickFramebufferObject_focusInEvent
func miqt_exec_callback_QQuickFramebufferObject_focusInEvent(self *C.QQuickFramebufferObject, cb C.intptr_t, param1 *C.QFocusEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QFocusEvent), param1 *qt6.QFocusEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQFocusEvent(unsafe.Pointer(param1))

	gofunc((&QQuickFramebufferObject{h: self}).callVirtualBase_FocusInEvent, slotval1)

}

func (this *QQuickFramebufferObject) callVirtualBase_FocusOutEvent(param1 *qt6.QFocusEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickFramebufferObject_virtualbase_focusOutEvent(unsafe.Pointer(this.h), (*C.QFocusEvent)(param1.UnsafePointer()))

}
func (this *QQuickFramebufferObject) OnFocusOutEvent(slot func(super func(param1 *qt6.QFocusEvent), param1 *qt6.QFocusEvent)) {
	ok := C.QQuickFramebufferObject_override_virtual_focusOutEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickFramebufferObject_focusOutEvent
func miqt_exec_callback_QQuickFramebufferObject_focusOutEvent(self *C.QQuickFramebufferObject, cb C.intptr_t, param1 *C.QFocusEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QFocusEvent), param1 *qt6.QFocusEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQFocusEvent(unsafe.Pointer(param1))

	gofunc((&QQuickFramebufferObject{h: self}).callVirtualBase_FocusOutEvent, slotval1)

}

func (this *QQuickFramebufferObject) callVirtualBase_MousePressEvent(event *qt6.QMouseEvent) {
	defer runtime.KeepAlive(event)

	C.QQuickFramebufferObject_virtualbase_mousePressEvent(unsafe.Pointer(this.h), (*C.QMouseEvent)(event.UnsafePointer()))

}
func (this *QQuickFramebufferObject) OnMousePressEvent(slot func(super func(event *qt6.QMouseEvent), event *qt6.QMouseEvent)) {
	ok := C.QQuickFramebufferObject_override_virtual_mousePressEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickFramebufferObject_mousePressEvent
func miqt_exec_callback_QQuickFramebufferObject_mousePressEvent(self *C.QQuickFramebufferObject, cb C.intptr_t, event *C.QMouseEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(event *qt6.QMouseEvent), event *qt6.QMouseEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQMouseEvent(unsafe.Pointer(event))

	gofunc((&QQuickFramebufferObject{h: self}).callVirtualBase_MousePressEvent, slotval1)

}

func (this *QQuickFramebufferObject) callVirtualBase_MouseMoveEvent(event *qt6.QMouseEvent) {
	defer runtime.KeepAlive(event)

	C.QQuickFramebufferObject_virtualbase_mouseMoveEvent(unsafe.Pointer(this.h), (*C.QMouseEvent)(event.UnsafePointer()))

}
func (this *QQuickFramebufferObject) OnMouseMoveEvent(slot func(super func(event *qt6.QMouseEvent), event *qt6.QMouseEvent)) {
	ok := C.QQuickFramebufferObject_override_virtual_mouseMoveEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickFramebufferObject_mouseMoveEvent
func miqt_exec_callback_QQuickFramebufferObject_mouseMoveEvent(self *C.QQuickFramebufferObject, cb C.intptr_t, event *C.QMouseEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(event *qt6.QMouseEvent), event *qt6.QMouseEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQMouseEvent(unsafe.Pointer(event))

	gofunc((&QQuickFramebufferObject{h: self}).callVirtualBase_MouseMoveEvent, slotval1)

}

func (this *QQuickFramebufferObject) callVirtualBase_MouseReleaseEvent(event *qt6.QMouseEvent) {
	defer runtime.KeepAlive(event)

	C.QQuickFramebufferObject_virtualbase_mouseReleaseEvent(unsafe.Pointer(this.h), (*C.QMouseEvent)(event.UnsafePointer()))

}
func (this *QQuickFramebufferObject) OnMouseReleaseEvent(slot func(super func(event *qt6.QMouseEvent), event *qt6.QMouseEvent)) {
	ok := C.QQuickFramebufferObject_override_virtual_mouseReleaseEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickFramebufferObject_mouseReleaseEvent
func miqt_exec_callback_QQuickFramebufferObject_mouseReleaseEvent(self *C.QQuickFramebufferObject, cb C.intptr_t, event *C.QMouseEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(event *qt6.QMouseEvent), event *qt6.QMouseEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQMouseEvent(unsafe.Pointer(event))

	gofunc((&QQuickFramebufferObject{h: self}).callVirtualBase_MouseReleaseEvent, slotval1)

}

func (this *QQuickFramebufferObject) callVirtualBase_MouseDoubleClickEvent(event *qt6.QMouseEvent) {
	defer runtime.KeepAlive(event)

	C.QQuickFramebufferObject_virtualbase_mouseDoubleClickEvent(unsafe.Pointer(this.h), (*C.QMouseEvent)(event.UnsafePointer()))

}
func (this *QQuickFramebufferObject) OnMouseDoubleClickEvent(slot func(super func(event *qt6.QMouseEvent), event *qt6.QMouseEvent)) {
	ok := C.QQuickFramebufferObject_override_virtual_mouseDoubleClickEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickFramebufferObject_mouseDoubleClickEvent
func miqt_exec_callback_QQuickFramebufferObject_mouseDoubleClickEvent(self *C.QQuickFramebufferObject, cb C.intptr_t, event *C.QMouseEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(event *qt6.QMouseEvent), event *qt6.QMouseEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQMouseEvent(unsafe.Pointer(event))

	gofunc((&QQuickFramebufferObject{h: self}).callVirtualBase_MouseDoubleClickEvent, slotval1)

}

func (this *QQuickFramebufferObject) callVirtualBase_MouseUngrabEvent() {

	C.QQuickFramebufferObject_virtualbase_mouseUngrabEvent(unsafe.Pointer(this.h))

}
func (this *QQuickFramebufferObject) OnMouseUngrabEvent(slot func(super func())) {
	ok := C.QQuickFramebufferObject_override_virtual_mouseUngrabEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickFramebufferObject_mouseUngrabEvent
func miqt_exec_callback_QQuickFramebufferObject_mouseUngrabEvent(self *C.QQuickFramebufferObject, cb C.intptr_t) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func()))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	gofunc((&QQuickFramebufferObject{h: self}).callVirtualBase_MouseUngrabEvent)

}

func (this *QQuickFramebufferObject) callVirtualBase_TouchUngrabEvent() {

	C.QQuickFramebufferObject_virtualbase_touchUngrabEvent(unsafe.Pointer(this.h))

}
func (this *QQuickFramebufferObject) OnTouchUngrabEvent(slot func(super func())) {
	ok := C.QQuickFramebufferObject_override_virtual_touchUngrabEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickFramebufferObject_touchUngrabEvent
func miqt_exec_callback_QQuickFramebufferObject_touchUngrabEvent(self *C.QQuickFramebufferObject, cb C.intptr_t) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func()))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	gofunc((&QQuickFramebufferObject{h: self}).callVirtualBase_TouchUngrabEvent)

}

func (this *QQuickFramebufferObject) callVirtualBase_WheelEvent(event *qt6.QWheelEvent) {
	defer runtime.KeepAlive(event)

	C.QQuickFramebufferObject_virtualbase_wheelEvent(unsafe.Pointer(this.h), (*C.QWheelEvent)(event.UnsafePointer()))

}
func (this *QQuickFramebufferObject) OnWheelEvent(slot func(super func(event *qt6.QWheelEvent), event *qt6.QWheelEvent)) {
	ok := C.QQuickFramebufferObject_override_virtual_wheelEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickFramebufferObject_wheelEvent
func miqt_exec_callback_QQuickFramebufferObject_wheelEvent(self *C.QQuickFramebufferObject, cb C.intptr_t, event *C.QWheelEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(event *qt6.QWheelEvent), event *qt6.QWheelEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQWheelEvent(unsafe.Pointer(event))

	gofunc((&QQuickFramebufferObject{h: self}).callVirtualBase_WheelEvent, slotval1)

}

func (this *QQuickFramebufferObject) callVirtualBase_TouchEvent(event *qt6.QTouchEvent) {
	defer runtime.KeepAlive(event)

	C.QQuickFramebufferObject_virtualbase_touchEvent(unsafe.Pointer(this.h), (*C.QTouchEvent)(event.UnsafePointer()))

}
func (this *QQuickFramebufferObject) OnTouchEvent(slot func(super func(event *qt6.QTouchEvent), event *qt6.QTouchEvent)) {
	ok := C.QQuickFramebufferObject_override_virtual_touchEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickFramebufferObject_touchEvent
func miqt_exec_callback_QQuickFramebufferObject_touchEvent(self *C.QQuickFramebufferObject, cb C.intptr_t, event *C.QTouchEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(event *qt6.QTouchEvent), event *qt6.QTouchEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQTouchEvent(unsafe.Pointer(event))

	gofunc((&QQuickFramebufferObject{h: self}).callVirtualBase_TouchEvent, slotval1)

}

func (this *QQuickFramebufferObject) callVirtualBase_HoverEnterEvent(event *qt6.QHoverEvent) {
	defer runtime.KeepAlive(event)

	C.QQuickFramebufferObject_virtualbase_hoverEnterEvent(unsafe.Pointer(this.h), (*C.QHoverEvent)(event.UnsafePointer()))

}
func (this *QQuickFramebufferObject) OnHoverEnterEvent(slot func(super func(event *qt6.QHoverEvent), event *qt6.QHoverEvent)) {
	ok := C.QQuickFramebufferObject_override_virtual_hoverEnterEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickFramebufferObject_hoverEnterEvent
func miqt_exec_callback_QQuickFramebufferObject_hoverEnterEvent(self *C.QQuickFramebufferObject, cb C.intptr_t, event *C.QHoverEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(event *qt6.QHoverEvent), event *qt6.QHoverEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQHoverEvent(unsafe.Pointer(event))

	gofunc((&QQuickFramebufferObject{h: self}).callVirtualBase_HoverEnterEvent, slotval1)

}

func (this *QQuickFramebufferObject) callVirtualBase_HoverMoveEvent(event *qt6.QHoverEvent) {
	defer runtime.KeepAlive(event)

	C.QQuickFramebufferObject_virtualbase_hoverMoveEvent(unsafe.Pointer(this.h), (*C.QHoverEvent)(event.UnsafePointer()))

}
func (this *QQuickFramebufferObject) OnHoverMoveEvent(slot func(super func(event *qt6.QHoverEvent), event *qt6.QHoverEvent)) {
	ok := C.QQuickFramebufferObject_override_virtual_hoverMoveEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickFramebufferObject_hoverMoveEvent
func miqt_exec_callback_QQuickFramebufferObject_hoverMoveEvent(self *C.QQuickFramebufferObject, cb C.intptr_t, event *C.QHoverEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(event *qt6.QHoverEvent), event *qt6.QHoverEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQHoverEvent(unsafe.Pointer(event))

	gofunc((&QQuickFramebufferObject{h: self}).callVirtualBase_HoverMoveEvent, slotval1)

}

func (this *QQuickFramebufferObject) callVirtualBase_HoverLeaveEvent(event *qt6.QHoverEvent) {
	defer runtime.KeepAlive(event)

	C.QQuickFramebufferObject_virtualbase_hoverLeaveEvent(unsafe.Pointer(this.h), (*C.QHoverEvent)(event.UnsafePointer()))

}
func (this *QQuickFramebufferObject) OnHoverLeaveEvent(slot func(super func(event *qt6.QHoverEvent), event *qt6.QHoverEvent)) {
	ok := C.QQuickFramebufferObject_override_virtual_hoverLeaveEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickFramebufferObject_hoverLeaveEvent
func miqt_exec_callback_QQuickFramebufferObject_hoverLeaveEvent(self *C.QQuickFramebufferObject, cb C.intptr_t, event *C.QHoverEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(event *qt6.QHoverEvent), event *qt6.QHoverEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQHoverEvent(unsafe.Pointer(event))

	gofunc((&QQuickFramebufferObject{h: self}).callVirtualBase_HoverLeaveEvent, slotval1)

}

func (this *QQuickFramebufferObject) callVirtualBase_DragEnterEvent(param1 *qt6.QDragEnterEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickFramebufferObject_virtualbase_dragEnterEvent(unsafe.Pointer(this.h), (*C.QDragEnterEvent)(param1.UnsafePointer()))

}
func (this *QQuickFramebufferObject) OnDragEnterEvent(slot func(super func(param1 *qt6.QDragEnterEvent), param1 *qt6.QDragEnterEvent)) {
	ok := C.QQuickFramebufferObject_override_virtual_dragEnterEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickFramebufferObject_dragEnterEvent
func miqt_exec_callback_QQuickFramebufferObject_dragEnterEvent(self *C.QQuickFramebufferObject, cb C.intptr_t, param1 *C.QDragEnterEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QDragEnterEvent), param1 *qt6.QDragEnterEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQDragEnterEvent(unsafe.Pointer(param1))

	gofunc((&QQuickFramebufferObject{h: self}).callVirtualBase_DragEnterEvent, slotval1)

}

func (this *QQuickFramebufferObject) callVirtualBase_DragMoveEvent(param1 *qt6.QDragMoveEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickFramebufferObject_virtualbase_dragMoveEvent(unsafe.Pointer(this.h), (*C.QDragMoveEvent)(param1.UnsafePointer()))

}
func (this *QQuickFramebufferObject) OnDragMoveEvent(slot func(super func(param1 *qt6.QDragMoveEvent), param1 *qt6.QDragMoveEvent)) {
	ok := C.QQuickFramebufferObject_override_virtual_dragMoveEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickFramebufferObject_dragMoveEvent
func miqt_exec_callback_QQuickFramebufferObject_dragMoveEvent(self *C.QQuickFramebufferObject, cb C.intptr_t, param1 *C.QDragMoveEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QDragMoveEvent), param1 *qt6.QDragMoveEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQDragMoveEvent(unsafe.Pointer(param1))

	gofunc((&QQuickFramebufferObject{h: self}).callVirtualBase_DragMoveEvent, slotval1)

}

func (this *QQuickFramebufferObject) callVirtualBase_DragLeaveEvent(param1 *qt6.QDragLeaveEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickFramebufferObject_virtualbase_dragLeaveEvent(unsafe.Pointer(this.h), (*C.QDragLeaveEvent)(param1.UnsafePointer()))

}
func (this *QQuickFramebufferObject) OnDragLeaveEvent(slot func(super func(param1 *qt6.QDragLeaveEvent), param1 *qt6.QDragLeaveEvent)) {
	ok := C.QQuickFramebufferObject_override_virtual_dragLeaveEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickFramebufferObject_dragLeaveEvent
func miqt_exec_callback_QQuickFramebufferObject_dragLeaveEvent(self *C.QQuickFramebufferObject, cb C.intptr_t, param1 *C.QDragLeaveEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QDragLeaveEvent), param1 *qt6.QDragLeaveEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQDragLeaveEvent(unsafe.Pointer(param1))

	gofunc((&QQuickFramebufferObject{h: self}).callVirtualBase_DragLeaveEvent, slotval1)

}

func (this *QQuickFramebufferObject) callVirtualBase_DropEvent(param1 *qt6.QDropEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickFramebufferObject_virtualbase_dropEvent(unsafe.Pointer(this.h), (*C.QDropEvent)(param1.UnsafePointer()))

}
func (this *QQuickFramebufferObject) OnDropEvent(slot func(super func(param1 *qt6.QDropEvent), param1 *qt6.QDropEvent)) {
	ok := C.QQuickFramebufferObject_override_virtual_dropEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickFramebufferObject_dropEvent
func miqt_exec_callback_QQuickFramebufferObject_dropEvent(self *C.QQuickFramebufferObject, cb C.intptr_t, param1 *C.QDropEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QDropEvent), param1 *qt6.QDropEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQDropEvent(unsafe.Pointer(param1))

	gofunc((&QQuickFramebufferObject{h: self}).callVirtualBase_DropEvent, slotval1)

}

func (this *QQuickFramebufferObject) callVirtualBase_ChildMouseEventFilter(param1 *QQuickItem, param2 *qt6.QEvent) bool {
	defer runtime.KeepAlive(param2)

	return (bool)(C.QQuickFramebufferObject_virtualbase_childMouseEventFilter(unsafe.Pointer(this.h), param1.cPointer(), (*C.QEvent)(param2.UnsafePointer())))

}
func (this *QQuickFramebufferObject) OnChildMouseEventFilter(slot func(super func(param1 *QQuickItem, param2 *qt6.QEvent) bool, param1 *QQuickItem, param2 *qt6.QEvent) bool) {
	ok := C.QQuickFramebufferObject_override_virtual_childMouseEventFilter(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickFramebufferObject_childMouseEventFilter
func miqt_exec_callback_QQuickFramebufferObject_childMouseEventFilter(self *C.QQuickFramebufferObject, cb C.intptr_t, param1 *C.QQuickItem, param2 *C.QEvent) C.bool {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *QQuickItem, param2 *qt6.QEvent) bool, param1 *QQuickItem, param2 *qt6.QEvent) bool)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := newQQuickItem(param1)

	slotval2 := qt6.UnsafeNewQEvent(unsafe.Pointer(param2))

	virtualReturn := gofunc((&QQuickFramebufferObject{h: self}).callVirtualBase_ChildMouseEventFilter, slotval1, slotval2)

	return (C.bool)(virtualReturn)

}

func (this *QQuickFramebufferObject) callVirtualBase_UpdatePolish() {

	C.QQuickFramebufferObject_virtualbase_updatePolish(unsafe.Pointer(this.h))

}
func (this *QQuickFramebufferObject) OnUpdatePolish(slot func(super func())) {
	ok := C.QQuickFramebufferObject_override_virtual_updatePolish(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickFramebufferObject_updatePolish
func miqt_exec_callback_QQuickFramebufferObject_updatePolish(self *C.QQuickFramebufferObject, cb C.intptr_t) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func()))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	gofunc((&QQuickFramebufferObject{h: self}).callVirtualBase_UpdatePolish)

}

func (this *QQuickFramebufferObject) callVirtualBase_EventFilter(watched *qt6.QObject, event *qt6.QEvent) bool {
	defer runtime.KeepAlive(event)

	return (bool)(C.QQuickFramebufferObject_virtualbase_eventFilter(unsafe.Pointer(this.h), (*C.QObject)(watched.UnsafePointer()), (*C.QEvent)(event.UnsafePointer())))

}
func (this *QQuickFramebufferObject) OnEventFilter(slot func(super func(watched *qt6.QObject, event *qt6.QEvent) bool, watched *qt6.QObject, event *qt6.QEvent) bool) {
	ok := C.QQuickFramebufferObject_override_virtual_eventFilter(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickFramebufferObject_eventFilter
func miqt_exec_callback_QQuickFramebufferObject_eventFilter(self *C.QQuickFramebufferObject, cb C.intptr_t, watched *C.QObject, event *C.QEvent) C.bool {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(watched *qt6.QObject, event *qt6.QEvent) bool, watched *qt6.QObject, event *qt6.QEvent) bool)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQObject(unsafe.Pointer(watched))

	slotval2 := qt6.UnsafeNewQEvent(unsafe.Pointer(event))

	virtualReturn := gofunc((&QQuickFramebufferObject{h: self}).callVirtualBase_EventFilter, slotval1, slotval2)

	return (C.bool)(virtualReturn)

}

func (this *QQuickFramebufferObject) callVirtualBase_TimerEvent(event *qt6.QTimerEvent) {
	defer runtime.KeepAlive(event)

	C.QQuickFramebufferObject_virtualbase_timerEvent(unsafe.Pointer(this.h), (*C.QTimerEvent)(event.UnsafePointer()))

}
func (this *QQuickFramebufferObject) OnTimerEvent(slot func(super func(event *qt6.QTimerEvent), event *qt6.QTimerEvent)) {
	ok := C.QQuickFramebufferObject_override_virtual_timerEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickFramebufferObject_timerEvent
func miqt_exec_callback_QQuickFramebufferObject_timerEvent(self *C.QQuickFramebufferObject, cb C.intptr_t, event *C.QTimerEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(event *qt6.QTimerEvent), event *qt6.QTimerEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQTimerEvent(unsafe.Pointer(event))

	gofunc((&QQuickFramebufferObject{h: self}).callVirtualBase_TimerEvent, slotval1)

}

func (this *QQuickFramebufferObject) callVirtualBase_ChildEvent(event *qt6.QChildEvent) {
	defer runtime.KeepAlive(event)

	C.QQuickFramebufferObject_virtualbase_childEvent(unsafe.Pointer(this.h), (*C.QChildEvent)(event.UnsafePointer()))

}
func (this *QQuickFramebufferObject) OnChildEvent(slot func(super func(event *qt6.QChildEvent), event *qt6.QChildEvent)) {
	ok := C.QQuickFramebufferObject_override_virtual_childEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickFramebufferObject_childEvent
func miqt_exec_callback_QQuickFramebufferObject_childEvent(self *C.QQuickFramebufferObject, cb C.intptr_t, event *C.QChildEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(event *qt6.QChildEvent), event *qt6.QChildEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQChildEvent(unsafe.Pointer(event))

	gofunc((&QQuickFramebufferObject{h: self}).callVirtualBase_ChildEvent, slotval1)

}

func (this *QQuickFramebufferObject) callVirtualBase_CustomEvent(event *qt6.QEvent) {
	defer runtime.KeepAlive(event)

	C.QQuickFramebufferObject_virtualbase_customEvent(unsafe.Pointer(this.h), (*C.QEvent)(event.UnsafePointer()))

}
func (this *QQuickFramebufferObject) OnCustomEvent(slot func(super func(event *qt6.QEvent), event *qt6.QEvent)) {
	ok := C.QQuickFramebufferObject_override_virtual_customEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickFramebufferObject_customEvent
func miqt_exec_callback_QQuickFramebufferObject_customEvent(self *C.QQuickFramebufferObject, cb C.intptr_t, event *C.QEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(event *qt6.QEvent), event *qt6.QEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQEvent(unsafe.Pointer(event))

	gofunc((&QQuickFramebufferObject{h: self}).callVirtualBase_CustomEvent, slotval1)

}

func (this *QQuickFramebufferObject) callVirtualBase_ConnectNotify(signal *qt6.QMetaMethod) {
	defer runtime.KeepAlive(signal)

	C.QQuickFramebufferObject_virtualbase_connectNotify(unsafe.Pointer(this.h), (*C.QMetaMethod)(signal.UnsafePointer()))

}
func (this *QQuickFramebufferObject) OnConnectNotify(slot func(super func(signal *qt6.QMetaMethod), signal *qt6.QMetaMethod)) {
	ok := C.QQuickFramebufferObject_override_virtual_connectNotify(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickFramebufferObject_connectNotify
func miqt_exec_callback_QQuickFramebufferObject_connectNotify(self *C.QQuickFramebufferObject, cb C.intptr_t, signal *C.QMetaMethod) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(signal *qt6.QMetaMethod), signal *qt6.QMetaMethod))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQMetaMethod(unsafe.Pointer(signal))

	gofunc((&QQuickFramebufferObject{h: self}).callVirtualBase_ConnectNotify, slotval1)

}

func (this *QQuickFramebufferObject) callVirtualBase_DisconnectNotify(signal *qt6.QMetaMethod) {
	defer runtime.KeepAlive(signal)

	C.QQuickFramebufferObject_virtualbase_disconnectNotify(unsafe.Pointer(this.h), (*C.QMetaMethod)(signal.UnsafePointer()))

}
func (this *QQuickFramebufferObject) OnDisconnectNotify(slot func(super func(signal *qt6.QMetaMethod), signal *qt6.QMetaMethod)) {
	ok := C.QQuickFramebufferObject_override_virtual_disconnectNotify(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickFramebufferObject_disconnectNotify
func miqt_exec_callback_QQuickFramebufferObject_disconnectNotify(self *C.QQuickFramebufferObject, cb C.intptr_t, signal *C.QMetaMethod) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(signal *qt6.QMetaMethod), signal *qt6.QMetaMethod))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQMetaMethod(unsafe.Pointer(signal))

	gofunc((&QQuickFramebufferObject{h: self}).callVirtualBase_DisconnectNotify, slotval1)

}

// Delete this object from C++ memory.
func (this *QQuickFramebufferObject) Delete() {
	C.QQuickFramebufferObject_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
// This is a QObject class, so this is unsupported: the bindings do not
// keep it alive during calls into C++, and its parent may delete it.
func (this *QQuickFramebufferObject) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QQuickFramebufferObject_delete((*C.QQuickFramebufferObject)(gc[0]))
	})
	this.miqtSetGC(gc)
}

type QQuickFramebufferObject__Renderer struct {
	h  *C.QQuickFramebufferObject__Renderer
	gc *[1]unsafe.Pointer
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QQuickFramebufferObject__Renderer) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
}

func (this *QQuickFramebufferObject__Renderer) cPointer() *C.QQuickFramebufferObject__Renderer {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QQuickFramebufferObject__Renderer) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQQuickFramebufferObject__Renderer constructs the type using only CGO pointers.
func newQQuickFramebufferObject__Renderer(h *C.QQuickFramebufferObject__Renderer) *QQuickFramebufferObject__Renderer {
	if h == nil {
		return nil
	}

	return &QQuickFramebufferObject__Renderer{h: h}
}

// UnsafeNewQQuickFramebufferObject__Renderer constructs the type using only unsafe pointers.
func UnsafeNewQQuickFramebufferObject__Renderer(h unsafe.Pointer) *QQuickFramebufferObject__Renderer {
	return newQQuickFramebufferObject__Renderer((*C.QQuickFramebufferObject__Renderer)(h))
}

func (this *QQuickFramebufferObject__Renderer) OperatorAssign(param1 *QQuickFramebufferObject__Renderer) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(param1)
	C.QQuickFramebufferObject__Renderer_operatorAssign(this.h, param1.cPointer())
}
