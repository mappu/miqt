package quick

/*

#include "gen_qquickview.h"
#include <stdlib.h>

*/
import "C"

import (
	"github.com/mappu/miqt/qt6"
	"github.com/mappu/miqt/qt6/qml"
	"runtime"
	"runtime/cgo"
	"unsafe"
)

type QQuickView__ResizeMode int

const (
	QQuickView__SizeViewToRootObject QQuickView__ResizeMode = 0
	QQuickView__SizeRootObjectToView QQuickView__ResizeMode = 1
)

type QQuickView__Status int

const (
	QQuickView__Null    QQuickView__Status = 0
	QQuickView__Ready   QQuickView__Status = 1
	QQuickView__Loading QQuickView__Status = 2
	QQuickView__Error   QQuickView__Status = 3
)

type QQuickView struct {
	h  *C.QQuickView
	gc *[1]unsafe.Pointer
	*QQuickWindow
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QQuickView) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
	this.QQuickWindow.miqtSetGC(gc)
}

func (this *QQuickView) cPointer() *C.QQuickView {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QQuickView) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQQuickView constructs the type using only CGO pointers.
func newQQuickView(h *C.QQuickView) *QQuickView {
	if h == nil {
		return nil
	}
	var outptr_QQuickWindow *C.QQuickWindow = nil
	C.QQuickView_virtbase(h, &outptr_QQuickWindow)

	return &QQuickView{h: h,
		QQuickWindow: newQQuickWindow(outptr_QQuickWindow)}
}

// UnsafeNewQQuickView constructs the type using only unsafe pointers.
func UnsafeNewQQuickView(h unsafe.Pointer) *QQuickView {
	return newQQuickView((*C.QQuickView)(h))
}

// NewQQuickView constructs a new QQuickView object.
func NewQQuickView() *QQuickView {

	return newQQuickView(C.QQuickView_new())
}

// NewQQuickView2 constructs a new QQuickView object.
func NewQQuickView2(engine *qml.QQmlEngine, parent *qt6.QWindow) *QQuickView {

	return newQQuickView(C.QQuickView_new2((*C.QQmlEngine)(engine.UnsafePointer()), (*C.QWindow)(parent.UnsafePointer())))
}

// NewQQuickView3 constructs a new QQuickView object.
func NewQQuickView3(source *qt6.QUrl) *QQuickView {
	defer runtime.KeepAlive(source)

	return newQQuickView(C.QQuickView_new3((*C.QUrl)(source.UnsafePointer())))
}

// NewQQuickView4 constructs a new QQuickView object.
func NewQQuickView4(source *qt6.QUrl, renderControl *QQuickRenderControl) *QQuickView {
	defer runtime.KeepAlive(source)

	return newQQuickView(C.QQuickView_new4((*C.QUrl)(source.UnsafePointer()), renderControl.cPointer()))
}

// NewQQuickView5 constructs a new QQuickView object.
func NewQQuickView5(parent *qt6.QWindow) *QQuickView {

	return newQQuickView(C.QQuickView_new5((*C.QWindow)(parent.UnsafePointer())))
}

// NewQQuickView6 constructs a new QQuickView object.
func NewQQuickView6(source *qt6.QUrl, parent *qt6.QWindow) *QQuickView {
	defer runtime.KeepAlive(source)

	return newQQuickView(C.QQuickView_new6((*C.QUrl)(source.UnsafePointer()), (*C.QWindow)(parent.UnsafePointer())))
}

func (this *QQuickView) MetaObject() *qt6.QMetaObject {
	return qt6.UnsafeNewQMetaObject(unsafe.Pointer(C.QQuickView_metaObject(this.h)))
}

func (this *QQuickView) Metacast(param1 string) unsafe.Pointer {
	param1_Cstring := C.CString(param1)
	defer C.free(unsafe.Pointer(param1_Cstring))
	return (unsafe.Pointer)(C.QQuickView_metacast(this.h, param1_Cstring))
}

func QQuickView_Tr(s string) string {
	s_Cstring := C.CString(s)
	defer C.free(unsafe.Pointer(s_Cstring))
	var _ms C.struct_miqt_string = C.QQuickView_tr(s_Cstring)
	_ret := C.GoStringN(_ms.data, C.int(int64(_ms.len)))
	C.free(unsafe.Pointer(_ms.data))
	return _ret
}

func (this *QQuickView) Source() *qt6.QUrl {
	_goptr := qt6.UnsafeNewQUrl(unsafe.Pointer(C.QQuickView_source(this.h)))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QQuickView) Engine() *qml.QQmlEngine {
	return qml.UnsafeNewQQmlEngine(unsafe.Pointer(C.QQuickView_engine(this.h)))
}

func (this *QQuickView) RootContext() *qml.QQmlContext {
	return qml.UnsafeNewQQmlContext(unsafe.Pointer(C.QQuickView_rootContext(this.h)))
}

func (this *QQuickView) RootObject() *QQuickItem {
	return newQQuickItem(C.QQuickView_rootObject(this.h))
}

func (this *QQuickView) ResizeMode() QQuickView__ResizeMode {
	return (QQuickView__ResizeMode)(C.QQuickView_resizeMode(this.h))
}

func (this *QQuickView) SetResizeMode(resizeMode QQuickView__ResizeMode) {
	C.QQuickView_setResizeMode(this.h, (C.int)(resizeMode))
}

func (this *QQuickView) Status() QQuickView__Status {
	return (QQuickView__Status)(C.QQuickView_status(this.h))
}

func (this *QQuickView) Errors() []qml.QQmlError {
	var _ma C.struct_miqt_array = C.QQuickView_errors(this.h)
	_ret := make([]qml.QQmlError, int(_ma.len))
	_outCast := unsafe.Slice((**C.QQmlError)(unsafe.Pointer(_ma.data)), int(_ma.len))
	for i := 0; i < int(_ma.len); i++ {
		_lv_goptr := qml.UnsafeNewQQmlError(unsafe.Pointer(_outCast[i]))
		_lv_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
		_ret[i] = *_lv_goptr
	}
	return _ret
}

func (this *QQuickView) SizeHint() *qt6.QSize {
	_goptr := qt6.UnsafeNewQSize(unsafe.Pointer(C.QQuickView_sizeHint(this.h)))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QQuickView) InitialSize() *qt6.QSize {
	_goptr := qt6.UnsafeNewQSize(unsafe.Pointer(C.QQuickView_initialSize(this.h)))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QQuickView) SetSource(source *qt6.QUrl) {
	defer runtime.KeepAlive(source)
	C.QQuickView_setSource(this.h, (*C.QUrl)(source.UnsafePointer()))
}

func (this *QQuickView) SetInitialProperties(initialProperties map[string]qt6.QVariant) {
	defer runtime.KeepAlive(initialProperties)
	initialProperties_Keys_CArray_ptr := (*C.struct_miqt_string)(C.malloc(C.size_t(int(unsafe.Sizeof(C.struct_miqt_string{})) * len(initialProperties))))
	defer C.free(unsafe.Pointer(initialProperties_Keys_CArray_ptr))
	initialProperties_Keys_CArray := unsafe.Slice(initialProperties_Keys_CArray_ptr, len(initialProperties))
	initialProperties_Values_CArray_ptr := (**C.QVariant)(C.malloc(C.size_t(8 * len(initialProperties))))
	defer C.free(unsafe.Pointer(initialProperties_Values_CArray_ptr))
	initialProperties_Values_CArray := unsafe.Slice(initialProperties_Values_CArray_ptr, len(initialProperties))
	initialProperties_ctr := 0
	for initialProperties_k, initialProperties_v := range initialProperties {
		initialProperties_k_ms := C.struct_miqt_string{}
		initialProperties_k_ms.data = C.CString(initialProperties_k)
		initialProperties_k_ms.len = C.size_t(len(initialProperties_k))
		defer C.free(unsafe.Pointer(initialProperties_k_ms.data))
		initialProperties_Keys_CArray[initialProperties_ctr] = initialProperties_k_ms
		initialProperties_Values_CArray[initialProperties_ctr] = (*C.QVariant)(initialProperties_v.UnsafePointer())
		initialProperties_ctr++
	}
	initialProperties_mm := C.struct_miqt_map{
		len:    C.size_t(len(initialProperties)),
		keys:   unsafe.Pointer(initialProperties_Keys_CArray_ptr),
		values: unsafe.Pointer(initialProperties_Values_CArray_ptr),
	}
	C.QQuickView_setInitialProperties(this.h, initialProperties_mm)
}

func (this *QQuickView) SetContent(url *qt6.QUrl, component *qml.QQmlComponent, item *qt6.QObject) {
	defer runtime.KeepAlive(url)
	C.QQuickView_setContent(this.h, (*C.QUrl)(url.UnsafePointer()), (*C.QQmlComponent)(component.UnsafePointer()), (*C.QObject)(item.UnsafePointer()))
}

func (this *QQuickView) StatusChanged(param1 QQuickView__Status) {
	C.QQuickView_statusChanged(this.h, (C.int)(param1))
}
func (this *QQuickView) OnStatusChanged(slot func(param1 QQuickView__Status)) {
	C.QQuickView_connect_statusChanged(this.h, C.intptr_t(cgo.NewHandle(slot)))
}

//export miqt_exec_callback_QQuickView_statusChanged
func miqt_exec_callback_QQuickView_statusChanged(cb C.intptr_t, param1 C.int) {
	gofunc, ok := cgo.Handle(cb).Value().(func(param1 QQuickView__Status))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := (QQuickView__Status)(param1)

	gofunc(slotval1)
}

func QQuickView_Tr2(s string, c string) string {
	s_Cstring := C.CString(s)
	defer C.free(unsafe.Pointer(s_Cstring))
	c_Cstring := C.CString(c)
	defer C.free(unsafe.Pointer(c_Cstring))
	var _ms C.struct_miqt_string = C.QQuickView_tr2(s_Cstring, c_Cstring)
	_ret := C.GoStringN(_ms.data, C.int(int64(_ms.len)))
	C.free(unsafe.Pointer(_ms.data))
	return _ret
}

func QQuickView_Tr3(s string, c string, n int) string {
	s_Cstring := C.CString(s)
	defer C.free(unsafe.Pointer(s_Cstring))
	c_Cstring := C.CString(c)
	defer C.free(unsafe.Pointer(c_Cstring))
	var _ms C.struct_miqt_string = C.QQuickView_tr3(s_Cstring, c_Cstring, (C.int)(n))
	_ret := C.GoStringN(_ms.data, C.int(int64(_ms.len)))
	C.free(unsafe.Pointer(_ms.data))
	return _ret
}

// ResolveInterface can only be called from a QQuickView that was directly constructed.
func (this *QQuickView) ResolveInterface(name string, revision int) unsafe.Pointer {
	name_Cstring := C.CString(name)
	defer C.free(unsafe.Pointer(name_Cstring))

	var _dynamic_cast_ok C.bool = false
	_method_ret := (unsafe.Pointer)(C.QQuickView_protectedbase_resolveInterface(&_dynamic_cast_ok, unsafe.Pointer(this.h), name_Cstring, (C.int)(revision)))

	if !_dynamic_cast_ok {
		panic("miqt: can only call protected methods for directly constructed types")
	}

	return _method_ret

}

// Sender can only be called from a QQuickView that was directly constructed.
func (this *QQuickView) Sender() *qt6.QObject {

	var _dynamic_cast_ok C.bool = false
	_method_ret := qt6.UnsafeNewQObject(unsafe.Pointer(C.QQuickView_protectedbase_sender(&_dynamic_cast_ok, unsafe.Pointer(this.h))))

	if !_dynamic_cast_ok {
		panic("miqt: can only call protected methods for directly constructed types")
	}

	return _method_ret

}

// SenderSignalIndex can only be called from a QQuickView that was directly constructed.
func (this *QQuickView) SenderSignalIndex() int {

	var _dynamic_cast_ok C.bool = false
	_method_ret := (int)(C.QQuickView_protectedbase_senderSignalIndex(&_dynamic_cast_ok, unsafe.Pointer(this.h)))

	if !_dynamic_cast_ok {
		panic("miqt: can only call protected methods for directly constructed types")
	}

	return _method_ret

}

// Receivers can only be called from a QQuickView that was directly constructed.
func (this *QQuickView) Receivers(signal string) int {
	signal_Cstring := C.CString(signal)
	defer C.free(unsafe.Pointer(signal_Cstring))

	var _dynamic_cast_ok C.bool = false
	_method_ret := (int)(C.QQuickView_protectedbase_receivers(&_dynamic_cast_ok, unsafe.Pointer(this.h), signal_Cstring))

	if !_dynamic_cast_ok {
		panic("miqt: can only call protected methods for directly constructed types")
	}

	return _method_ret

}

// IsSignalConnected can only be called from a QQuickView that was directly constructed.
func (this *QQuickView) IsSignalConnected(signal *qt6.QMetaMethod) bool {
	defer runtime.KeepAlive(signal)

	var _dynamic_cast_ok C.bool = false
	_method_ret := (bool)(C.QQuickView_protectedbase_isSignalConnected(&_dynamic_cast_ok, unsafe.Pointer(this.h), (*C.QMetaMethod)(signal.UnsafePointer())))

	if !_dynamic_cast_ok {
		panic("miqt: can only call protected methods for directly constructed types")
	}

	return _method_ret

}

func (this *QQuickView) callVirtualBase_ResizeEvent(param1 *qt6.QResizeEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickView_virtualbase_resizeEvent(unsafe.Pointer(this.h), (*C.QResizeEvent)(param1.UnsafePointer()))

}
func (this *QQuickView) OnResizeEvent(slot func(super func(param1 *qt6.QResizeEvent), param1 *qt6.QResizeEvent)) {
	ok := C.QQuickView_override_virtual_resizeEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickView_resizeEvent
func miqt_exec_callback_QQuickView_resizeEvent(self *C.QQuickView, cb C.intptr_t, param1 *C.QResizeEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QResizeEvent), param1 *qt6.QResizeEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQResizeEvent(unsafe.Pointer(param1))

	gofunc((&QQuickView{h: self}).callVirtualBase_ResizeEvent, slotval1)

}

func (this *QQuickView) callVirtualBase_TimerEvent(param1 *qt6.QTimerEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickView_virtualbase_timerEvent(unsafe.Pointer(this.h), (*C.QTimerEvent)(param1.UnsafePointer()))

}
func (this *QQuickView) OnTimerEvent(slot func(super func(param1 *qt6.QTimerEvent), param1 *qt6.QTimerEvent)) {
	ok := C.QQuickView_override_virtual_timerEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickView_timerEvent
func miqt_exec_callback_QQuickView_timerEvent(self *C.QQuickView, cb C.intptr_t, param1 *C.QTimerEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QTimerEvent), param1 *qt6.QTimerEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQTimerEvent(unsafe.Pointer(param1))

	gofunc((&QQuickView{h: self}).callVirtualBase_TimerEvent, slotval1)

}

func (this *QQuickView) callVirtualBase_KeyPressEvent(param1 *qt6.QKeyEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickView_virtualbase_keyPressEvent(unsafe.Pointer(this.h), (*C.QKeyEvent)(param1.UnsafePointer()))

}
func (this *QQuickView) OnKeyPressEvent(slot func(super func(param1 *qt6.QKeyEvent), param1 *qt6.QKeyEvent)) {
	ok := C.QQuickView_override_virtual_keyPressEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickView_keyPressEvent
func miqt_exec_callback_QQuickView_keyPressEvent(self *C.QQuickView, cb C.intptr_t, param1 *C.QKeyEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QKeyEvent), param1 *qt6.QKeyEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQKeyEvent(unsafe.Pointer(param1))

	gofunc((&QQuickView{h: self}).callVirtualBase_KeyPressEvent, slotval1)

}

func (this *QQuickView) callVirtualBase_KeyReleaseEvent(param1 *qt6.QKeyEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickView_virtualbase_keyReleaseEvent(unsafe.Pointer(this.h), (*C.QKeyEvent)(param1.UnsafePointer()))

}
func (this *QQuickView) OnKeyReleaseEvent(slot func(super func(param1 *qt6.QKeyEvent), param1 *qt6.QKeyEvent)) {
	ok := C.QQuickView_override_virtual_keyReleaseEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickView_keyReleaseEvent
func miqt_exec_callback_QQuickView_keyReleaseEvent(self *C.QQuickView, cb C.intptr_t, param1 *C.QKeyEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QKeyEvent), param1 *qt6.QKeyEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQKeyEvent(unsafe.Pointer(param1))

	gofunc((&QQuickView{h: self}).callVirtualBase_KeyReleaseEvent, slotval1)

}

func (this *QQuickView) callVirtualBase_MousePressEvent(param1 *qt6.QMouseEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickView_virtualbase_mousePressEvent(unsafe.Pointer(this.h), (*C.QMouseEvent)(param1.UnsafePointer()))

}
func (this *QQuickView) OnMousePressEvent(slot func(super func(param1 *qt6.QMouseEvent), param1 *qt6.QMouseEvent)) {
	ok := C.QQuickView_override_virtual_mousePressEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickView_mousePressEvent
func miqt_exec_callback_QQuickView_mousePressEvent(self *C.QQuickView, cb C.intptr_t, param1 *C.QMouseEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QMouseEvent), param1 *qt6.QMouseEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQMouseEvent(unsafe.Pointer(param1))

	gofunc((&QQuickView{h: self}).callVirtualBase_MousePressEvent, slotval1)

}

func (this *QQuickView) callVirtualBase_MouseReleaseEvent(param1 *qt6.QMouseEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickView_virtualbase_mouseReleaseEvent(unsafe.Pointer(this.h), (*C.QMouseEvent)(param1.UnsafePointer()))

}
func (this *QQuickView) OnMouseReleaseEvent(slot func(super func(param1 *qt6.QMouseEvent), param1 *qt6.QMouseEvent)) {
	ok := C.QQuickView_override_virtual_mouseReleaseEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickView_mouseReleaseEvent
func miqt_exec_callback_QQuickView_mouseReleaseEvent(self *C.QQuickView, cb C.intptr_t, param1 *C.QMouseEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QMouseEvent), param1 *qt6.QMouseEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQMouseEvent(unsafe.Pointer(param1))

	gofunc((&QQuickView{h: self}).callVirtualBase_MouseReleaseEvent, slotval1)

}

func (this *QQuickView) callVirtualBase_MouseMoveEvent(param1 *qt6.QMouseEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickView_virtualbase_mouseMoveEvent(unsafe.Pointer(this.h), (*C.QMouseEvent)(param1.UnsafePointer()))

}
func (this *QQuickView) OnMouseMoveEvent(slot func(super func(param1 *qt6.QMouseEvent), param1 *qt6.QMouseEvent)) {
	ok := C.QQuickView_override_virtual_mouseMoveEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickView_mouseMoveEvent
func miqt_exec_callback_QQuickView_mouseMoveEvent(self *C.QQuickView, cb C.intptr_t, param1 *C.QMouseEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QMouseEvent), param1 *qt6.QMouseEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQMouseEvent(unsafe.Pointer(param1))

	gofunc((&QQuickView{h: self}).callVirtualBase_MouseMoveEvent, slotval1)

}

func (this *QQuickView) callVirtualBase_FocusObject() *qt6.QObject {

	return qt6.UnsafeNewQObject(unsafe.Pointer(C.QQuickView_virtualbase_focusObject(unsafe.Pointer(this.h))))

}
func (this *QQuickView) OnFocusObject(slot func(super func() *qt6.QObject) *qt6.QObject) {
	ok := C.QQuickView_override_virtual_focusObject(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickView_focusObject
func miqt_exec_callback_QQuickView_focusObject(self *C.QQuickView, cb C.intptr_t) *C.QObject {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func() *qt6.QObject) *qt6.QObject)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc((&QQuickView{h: self}).callVirtualBase_FocusObject)

	return (*C.QObject)(virtualReturn.UnsafePointer())

}

func (this *QQuickView) callVirtualBase_AccessibleRoot() *qt6.QAccessibleInterface {

	return qt6.UnsafeNewQAccessibleInterface(unsafe.Pointer(C.QQuickView_virtualbase_accessibleRoot(unsafe.Pointer(this.h))))

}
func (this *QQuickView) OnAccessibleRoot(slot func(super func() *qt6.QAccessibleInterface) *qt6.QAccessibleInterface) {
	ok := C.QQuickView_override_virtual_accessibleRoot(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickView_accessibleRoot
func miqt_exec_callback_QQuickView_accessibleRoot(self *C.QQuickView, cb C.intptr_t) *C.QAccessibleInterface {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func() *qt6.QAccessibleInterface) *qt6.QAccessibleInterface)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc((&QQuickView{h: self}).callVirtualBase_AccessibleRoot)
	defer runtime.KeepAlive(virtualReturn)

	return (*C.QAccessibleInterface)(virtualReturn.UnsafePointer())

}

func (this *QQuickView) callVirtualBase_ExposeEvent(param1 *qt6.QExposeEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickView_virtualbase_exposeEvent(unsafe.Pointer(this.h), (*C.QExposeEvent)(param1.UnsafePointer()))

}
func (this *QQuickView) OnExposeEvent(slot func(super func(param1 *qt6.QExposeEvent), param1 *qt6.QExposeEvent)) {
	ok := C.QQuickView_override_virtual_exposeEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickView_exposeEvent
func miqt_exec_callback_QQuickView_exposeEvent(self *C.QQuickView, cb C.intptr_t, param1 *C.QExposeEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QExposeEvent), param1 *qt6.QExposeEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQExposeEvent(unsafe.Pointer(param1))

	gofunc((&QQuickView{h: self}).callVirtualBase_ExposeEvent, slotval1)

}

func (this *QQuickView) callVirtualBase_ShowEvent(param1 *qt6.QShowEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickView_virtualbase_showEvent(unsafe.Pointer(this.h), (*C.QShowEvent)(param1.UnsafePointer()))

}
func (this *QQuickView) OnShowEvent(slot func(super func(param1 *qt6.QShowEvent), param1 *qt6.QShowEvent)) {
	ok := C.QQuickView_override_virtual_showEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickView_showEvent
func miqt_exec_callback_QQuickView_showEvent(self *C.QQuickView, cb C.intptr_t, param1 *C.QShowEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QShowEvent), param1 *qt6.QShowEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQShowEvent(unsafe.Pointer(param1))

	gofunc((&QQuickView{h: self}).callVirtualBase_ShowEvent, slotval1)

}

func (this *QQuickView) callVirtualBase_HideEvent(param1 *qt6.QHideEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickView_virtualbase_hideEvent(unsafe.Pointer(this.h), (*C.QHideEvent)(param1.UnsafePointer()))

}
func (this *QQuickView) OnHideEvent(slot func(super func(param1 *qt6.QHideEvent), param1 *qt6.QHideEvent)) {
	ok := C.QQuickView_override_virtual_hideEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickView_hideEvent
func miqt_exec_callback_QQuickView_hideEvent(self *C.QQuickView, cb C.intptr_t, param1 *C.QHideEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QHideEvent), param1 *qt6.QHideEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQHideEvent(unsafe.Pointer(param1))

	gofunc((&QQuickView{h: self}).callVirtualBase_HideEvent, slotval1)

}

func (this *QQuickView) callVirtualBase_CloseEvent(param1 *qt6.QCloseEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickView_virtualbase_closeEvent(unsafe.Pointer(this.h), (*C.QCloseEvent)(param1.UnsafePointer()))

}
func (this *QQuickView) OnCloseEvent(slot func(super func(param1 *qt6.QCloseEvent), param1 *qt6.QCloseEvent)) {
	ok := C.QQuickView_override_virtual_closeEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickView_closeEvent
func miqt_exec_callback_QQuickView_closeEvent(self *C.QQuickView, cb C.intptr_t, param1 *C.QCloseEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QCloseEvent), param1 *qt6.QCloseEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQCloseEvent(unsafe.Pointer(param1))

	gofunc((&QQuickView{h: self}).callVirtualBase_CloseEvent, slotval1)

}

func (this *QQuickView) callVirtualBase_FocusInEvent(param1 *qt6.QFocusEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickView_virtualbase_focusInEvent(unsafe.Pointer(this.h), (*C.QFocusEvent)(param1.UnsafePointer()))

}
func (this *QQuickView) OnFocusInEvent(slot func(super func(param1 *qt6.QFocusEvent), param1 *qt6.QFocusEvent)) {
	ok := C.QQuickView_override_virtual_focusInEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickView_focusInEvent
func miqt_exec_callback_QQuickView_focusInEvent(self *C.QQuickView, cb C.intptr_t, param1 *C.QFocusEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QFocusEvent), param1 *qt6.QFocusEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQFocusEvent(unsafe.Pointer(param1))

	gofunc((&QQuickView{h: self}).callVirtualBase_FocusInEvent, slotval1)

}

func (this *QQuickView) callVirtualBase_FocusOutEvent(param1 *qt6.QFocusEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickView_virtualbase_focusOutEvent(unsafe.Pointer(this.h), (*C.QFocusEvent)(param1.UnsafePointer()))

}
func (this *QQuickView) OnFocusOutEvent(slot func(super func(param1 *qt6.QFocusEvent), param1 *qt6.QFocusEvent)) {
	ok := C.QQuickView_override_virtual_focusOutEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickView_focusOutEvent
func miqt_exec_callback_QQuickView_focusOutEvent(self *C.QQuickView, cb C.intptr_t, param1 *C.QFocusEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QFocusEvent), param1 *qt6.QFocusEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQFocusEvent(unsafe.Pointer(param1))

	gofunc((&QQuickView{h: self}).callVirtualBase_FocusOutEvent, slotval1)

}

func (this *QQuickView) callVirtualBase_Event(param1 *qt6.QEvent) bool {
	defer runtime.KeepAlive(param1)

	return (bool)(C.QQuickView_virtualbase_event(unsafe.Pointer(this.h), (*C.QEvent)(param1.UnsafePointer())))

}
func (this *QQuickView) OnEvent(slot func(super func(param1 *qt6.QEvent) bool, param1 *qt6.QEvent) bool) {
	ok := C.QQuickView_override_virtual_event(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickView_event
func miqt_exec_callback_QQuickView_event(self *C.QQuickView, cb C.intptr_t, param1 *C.QEvent) C.bool {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QEvent) bool, param1 *qt6.QEvent) bool)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQEvent(unsafe.Pointer(param1))

	virtualReturn := gofunc((&QQuickView{h: self}).callVirtualBase_Event, slotval1)

	return (C.bool)(virtualReturn)

}

func (this *QQuickView) callVirtualBase_MouseDoubleClickEvent(param1 *qt6.QMouseEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickView_virtualbase_mouseDoubleClickEvent(unsafe.Pointer(this.h), (*C.QMouseEvent)(param1.UnsafePointer()))

}
func (this *QQuickView) OnMouseDoubleClickEvent(slot func(super func(param1 *qt6.QMouseEvent), param1 *qt6.QMouseEvent)) {
	ok := C.QQuickView_override_virtual_mouseDoubleClickEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickView_mouseDoubleClickEvent
func miqt_exec_callback_QQuickView_mouseDoubleClickEvent(self *C.QQuickView, cb C.intptr_t, param1 *C.QMouseEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QMouseEvent), param1 *qt6.QMouseEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQMouseEvent(unsafe.Pointer(param1))

	gofunc((&QQuickView{h: self}).callVirtualBase_MouseDoubleClickEvent, slotval1)

}

func (this *QQuickView) callVirtualBase_WheelEvent(param1 *qt6.QWheelEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickView_virtualbase_wheelEvent(unsafe.Pointer(this.h), (*C.QWheelEvent)(param1.UnsafePointer()))

}
func (this *QQuickView) OnWheelEvent(slot func(super func(param1 *qt6.QWheelEvent), param1 *qt6.QWheelEvent)) {
	ok := C.QQuickView_override_virtual_wheelEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickView_wheelEvent
func miqt_exec_callback_QQuickView_wheelEvent(self *C.QQuickView, cb C.intptr_t, param1 *C.QWheelEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QWheelEvent), param1 *qt6.QWheelEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQWheelEvent(unsafe.Pointer(param1))

	gofunc((&QQuickView{h: self}).callVirtualBase_WheelEvent, slotval1)

}

func (this *QQuickView) callVirtualBase_TabletEvent(param1 *qt6.QTabletEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickView_virtualbase_tabletEvent(unsafe.Pointer(this.h), (*C.QTabletEvent)(param1.UnsafePointer()))

}
func (this *QQuickView) OnTabletEvent(slot func(super func(param1 *qt6.QTabletEvent), param1 *qt6.QTabletEvent)) {
	ok := C.QQuickView_override_virtual_tabletEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickView_tabletEvent
func miqt_exec_callback_QQuickView_tabletEvent(self *C.QQuickView, cb C.intptr_t, param1 *C.QTabletEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QTabletEvent), param1 *qt6.QTabletEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQTabletEvent(unsafe.Pointer(param1))

	gofunc((&QQuickView{h: self}).callVirtualBase_TabletEvent, slotval1)

}

func (this *QQuickView) callVirtualBase_SurfaceType() qt6.QSurface__SurfaceType {

	return (qt6.QSurface__SurfaceType)(C.QQuickView_virtualbase_surfaceType(unsafe.Pointer(this.h)))

}
func (this *QQuickView) OnSurfaceType(slot func(super func() qt6.QSurface__SurfaceType) qt6.QSurface__SurfaceType) {
	ok := C.QQuickView_override_virtual_surfaceType(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickView_surfaceType
func miqt_exec_callback_QQuickView_surfaceType(self *C.QQuickView, cb C.intptr_t) C.int {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func() qt6.QSurface__SurfaceType) qt6.QSurface__SurfaceType)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc((&QQuickView{h: self}).callVirtualBase_SurfaceType)

	return (C.int)(virtualReturn)

}

func (this *QQuickView) callVirtualBase_Format() *qt6.QSurfaceFormat {

	_goptr := qt6.UnsafeNewQSurfaceFormat(unsafe.Pointer(C.QQuickView_virtualbase_format(unsafe.Pointer(this.h))))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr

}
func (this *QQuickView) OnFormat(slot func(super func() *qt6.QSurfaceFormat) *qt6.QSurfaceFormat) {
	ok := C.QQuickView_override_virtual_format(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickView_format
func miqt_exec_callback_QQuickView_format(self *C.QQuickView, cb C.intptr_t) *C.QSurfaceFormat {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func() *qt6.QSurfaceFormat) *qt6.QSurfaceFormat)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc((&QQuickView{h: self}).callVirtualBase_Format)
	defer runtime.KeepAlive(virtualReturn)

	return C.QQuickView_virtualreturncopy_QSurfaceFormat((*C.QSurfaceFormat)(virtualReturn.UnsafePointer()))

}

func (this *QQuickView) callVirtualBase_Size() *qt6.QSize {

	_goptr := qt6.UnsafeNewQSize(unsafe.Pointer(C.QQuickView_virtualbase_size(unsafe.Pointer(this.h))))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr

}
func (this *QQuickView) OnSize(slot func(super func() *qt6.QSize) *qt6.QSize) {
	ok := C.QQuickView_override_virtual_size(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickView_size
func miqt_exec_callback_QQuickView_size(self *C.QQuickView, cb C.intptr_t) *C.QSize {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func() *qt6.QSize) *qt6.QSize)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc((&QQuickView{h: self}).callVirtualBase_Size)
	defer runtime.KeepAlive(virtualReturn)

	return C.QQuickView_virtualreturncopy_QSize((*C.QSize)(virtualReturn.UnsafePointer()))

}

func (this *QQuickView) callVirtualBase_PaintEvent(param1 *qt6.QPaintEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickView_virtualbase_paintEvent(unsafe.Pointer(this.h), (*C.QPaintEvent)(param1.UnsafePointer()))

}
func (this *QQuickView) OnPaintEvent(slot func(super func(param1 *qt6.QPaintEvent), param1 *qt6.QPaintEvent)) {
	ok := C.QQuickView_override_virtual_paintEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickView_paintEvent
func miqt_exec_callback_QQuickView_paintEvent(self *C.QQuickView, cb C.intptr_t, param1 *C.QPaintEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QPaintEvent), param1 *qt6.QPaintEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQPaintEvent(unsafe.Pointer(param1))

	gofunc((&QQuickView{h: self}).callVirtualBase_PaintEvent, slotval1)

}

func (this *QQuickView) callVirtualBase_MoveEvent(param1 *qt6.QMoveEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickView_virtualbase_moveEvent(unsafe.Pointer(this.h), (*C.QMoveEvent)(param1.UnsafePointer()))

}
func (this *QQuickView) OnMoveEvent(slot func(super func(param1 *qt6.QMoveEvent), param1 *qt6.QMoveEvent)) {
	ok := C.QQuickView_override_virtual_moveEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickView_moveEvent
func miqt_exec_callback_QQuickView_moveEvent(self *C.QQuickView, cb C.intptr_t, param1 *C.QMoveEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QMoveEvent), param1 *qt6.QMoveEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQMoveEvent(unsafe.Pointer(param1))

	gofunc((&QQuickView{h: self}).callVirtualBase_MoveEvent, slotval1)

}

func (this *QQuickView) callVirtualBase_TouchEvent(param1 *qt6.QTouchEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickView_virtualbase_touchEvent(unsafe.Pointer(this.h), (*C.QTouchEvent)(param1.UnsafePointer()))

}
func (this *QQuickView) OnTouchEvent(slot func(super func(param1 *qt6.QTouchEvent), param1 *qt6.QTouchEvent)) {
	ok := C.QQuickView_override_virtual_touchEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickView_touchEvent
func miqt_exec_callback_QQuickView_touchEvent(self *C.QQuickView, cb C.intptr_t, param1 *C.QTouchEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QTouchEvent), param1 *qt6.QTouchEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQTouchEvent(unsafe.Pointer(param1))

	gofunc((&QQuickView{h: self}).callVirtualBase_TouchEvent, slotval1)

}

func (this *QQuickView) callVirtualBase_NativeEvent(eventType []byte, message unsafe.Pointer, result *uintptr) bool {
	defer runtime.KeepAlive(eventType)
	eventType_alias := C.struct_miqt_string{}
	if len(eventType) > 0 {
		eventType_alias.data = (*C.char)(unsafe.Pointer(&eventType[0]))
	} else {
		eventType_alias.data = (*C.char)(unsafe.Pointer(nil))
	}
	eventType_alias.len = C.size_t(len(eventType))

	return (bool)(C.QQuickView_virtualbase_nativeEvent(unsafe.Pointer(this.h), eventType_alias, message, (*C.intptr_t)(unsafe.Pointer(result))))

}
func (this *QQuickView) OnNativeEvent(slot func(super func(eventType []byte, message unsafe.Pointer, result *uintptr) bool, eventType []byte, message unsafe.Pointer, result *uintptr) bool) {
	ok := C.QQuickView_override_virtual_nativeEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickView_nativeEvent
func miqt_exec_callback_QQuickView_nativeEvent(self *C.QQuickView, cb C.intptr_t, eventType C.struct_miqt_string, message unsafe.Pointer, result *C.intptr_t) C.bool {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(eventType []byte, message unsafe.Pointer, result *uintptr) bool, eventType []byte, message unsafe.Pointer, result *uintptr) bool)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	var eventType_bytearray C.struct_miqt_string = eventType
	eventType_ret := C.GoBytes(unsafe.Pointer(eventType_bytearray.data), C.int(int64(eventType_bytearray.len)))
	C.free(unsafe.Pointer(eventType_bytearray.data))
	slotval1 := eventType_ret
	slotval2 := (unsafe.Pointer)(message)

	slotval3 := (*uintptr)(unsafe.Pointer(result))

	virtualReturn := gofunc((&QQuickView{h: self}).callVirtualBase_NativeEvent, slotval1, slotval2, slotval3)

	return (C.bool)(virtualReturn)

}

func (this *QQuickView) callVirtualBase_EventFilter(watched *qt6.QObject, event *qt6.QEvent) bool {
	defer runtime.KeepAlive(event)

	return (bool)(C.QQuickView_virtualbase_eventFilter(unsafe.Pointer(this.h), (*C.QObject)(watched.UnsafePointer()), (*C.QEvent)(event.UnsafePointer())))

}
func (this *QQuickView) OnEventFilter(slot func(super func(watched *qt6.QObject, event *qt6.QEvent) bool, watched *qt6.QObject, event *qt6.QEvent) bool) {
	ok := C.QQuickView_override_virtual_eventFilter(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickView_eventFilter
func miqt_exec_callback_QQuickView_eventFilter(self *C.QQuickView, cb C.intptr_t, watched *C.QObject, event *C.QEvent) C.bool {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(watched *qt6.QObject, event *qt6.QEvent) bool, watched *qt6.QObject, event *qt6.QEvent) bool)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQObject(unsafe.Pointer(watched))

	slotval2 := qt6.UnsafeNewQEvent(unsafe.Pointer(event))

	virtualReturn := gofunc((&QQuickView{h: self}).callVirtualBase_EventFilter, slotval1, slotval2)

	return (C.bool)(virtualReturn)

}

func (this *QQuickView) callVirtualBase_ChildEvent(event *qt6.QChildEvent) {
	defer runtime.KeepAlive(event)

	C.QQuickView_virtualbase_childEvent(unsafe.Pointer(this.h), (*C.QChildEvent)(event.UnsafePointer()))

}
func (this *QQuickView) OnChildEvent(slot func(super func(event *qt6.QChildEvent), event *qt6.QChildEvent)) {
	ok := C.QQuickView_override_virtual_childEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickView_childEvent
func miqt_exec_callback_QQuickView_childEvent(self *C.QQuickView, cb C.intptr_t, event *C.QChildEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(event *qt6.QChildEvent), event *qt6.QChildEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQChildEvent(unsafe.Pointer(event))

	gofunc((&QQuickView{h: self}).callVirtualBase_ChildEvent, slotval1)

}

func (this *QQuickView) callVirtualBase_CustomEvent(event *qt6.QEvent) {
	defer runtime.KeepAlive(event)

	C.QQuickView_virtualbase_customEvent(unsafe.Pointer(this.h), (*C.QEvent)(event.UnsafePointer()))

}
func (this *QQuickView) OnCustomEvent(slot func(super func(event *qt6.QEvent), event *qt6.QEvent)) {
	ok := C.QQuickView_override_virtual_customEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickView_customEvent
func miqt_exec_callback_QQuickView_customEvent(self *C.QQuickView, cb C.intptr_t, event *C.QEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(event *qt6.QEvent), event *qt6.QEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQEvent(unsafe.Pointer(event))

	gofunc((&QQuickView{h: self}).callVirtualBase_CustomEvent, slotval1)

}

func (this *QQuickView) callVirtualBase_ConnectNotify(signal *qt6.QMetaMethod) {
	defer runtime.KeepAlive(signal)

	C.QQuickView_virtualbase_connectNotify(unsafe.Pointer(this.h), (*C.QMetaMethod)(signal.UnsafePointer()))

}
func (this *QQuickView) OnConnectNotify(slot func(super func(signal *qt6.QMetaMethod), signal *qt6.QMetaMethod)) {
	ok := C.QQuickView_override_virtual_connectNotify(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickView_connectNotify
func miqt_exec_callback_QQuickView_connectNotify(self *C.QQuickView, cb C.intptr_t, signal *C.QMetaMethod) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(signal *qt6.QMetaMethod), signal *qt6.QMetaMethod))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQMetaMethod(unsafe.Pointer(signal))

	gofunc((&QQuickView{h: self}).callVirtualBase_ConnectNotify, slotval1)

}

func (this *QQuickView) callVirtualBase_DisconnectNotify(signal *qt6.QMetaMethod) {
	defer runtime.KeepAlive(signal)

	C.QQuickView_virtualbase_disconnectNotify(unsafe.Pointer(this.h), (*C.QMetaMethod)(signal.UnsafePointer()))

}
func (this *QQuickView) OnDisconnectNotify(slot func(super func(signal *qt6.QMetaMethod), signal *qt6.QMetaMethod)) {
	ok := C.QQuickView_override_virtual_disconnectNotify(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickView_disconnectNotify
func miqt_exec_callback_QQuickView_disconnectNotify(self *C.QQuickView, cb C.intptr_t, signal *C.QMetaMethod) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(signal *qt6.QMetaMethod), signal *qt6.QMetaMethod))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQMetaMethod(unsafe.Pointer(signal))

	gofunc((&QQuickView{h: self}).callVirtualBase_DisconnectNotify, slotval1)

}

// Delete this object from C++ memory.
func (this *QQuickView) Delete() {
	C.QQuickView_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
// This is a QObject class, so this is unsupported: the bindings do not
// keep it alive during calls into C++, and its parent may delete it.
func (this *QQuickView) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QQuickView_delete((*C.QQuickView)(gc[0]))
	})
	this.miqtSetGC(gc)
}
