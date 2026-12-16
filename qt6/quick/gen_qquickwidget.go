package quick

/*

#include "gen_qquickwidget.h"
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

type QQuickWidget__ResizeMode int

const (
	QQuickWidget__SizeViewToRootObject QQuickWidget__ResizeMode = 0
	QQuickWidget__SizeRootObjectToView QQuickWidget__ResizeMode = 1
)

type QQuickWidget__Status int

const (
	QQuickWidget__Null    QQuickWidget__Status = 0
	QQuickWidget__Ready   QQuickWidget__Status = 1
	QQuickWidget__Loading QQuickWidget__Status = 2
	QQuickWidget__Error   QQuickWidget__Status = 3
)

type QQuickWidget struct {
	h  *C.QQuickWidget
	gc *[1]unsafe.Pointer
	*qt6.QWidget
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QQuickWidget) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
}

func (this *QQuickWidget) cPointer() *C.QQuickWidget {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QQuickWidget) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQQuickWidget constructs the type using only CGO pointers.
func newQQuickWidget(h *C.QQuickWidget) *QQuickWidget {
	if h == nil {
		return nil
	}
	var outptr_QWidget *C.QWidget = nil
	C.QQuickWidget_virtbase(h, &outptr_QWidget)

	return &QQuickWidget{h: h,
		QWidget: qt6.UnsafeNewQWidget(unsafe.Pointer(outptr_QWidget))}
}

// UnsafeNewQQuickWidget constructs the type using only unsafe pointers.
func UnsafeNewQQuickWidget(h unsafe.Pointer) *QQuickWidget {
	return newQQuickWidget((*C.QQuickWidget)(h))
}

// NewQQuickWidget constructs a new QQuickWidget object.
func NewQQuickWidget(parent *qt6.QWidget) *QQuickWidget {

	return newQQuickWidget(C.QQuickWidget_new((*C.QWidget)(parent.UnsafePointer())))
}

// NewQQuickWidget2 constructs a new QQuickWidget object.
func NewQQuickWidget2() *QQuickWidget {

	return newQQuickWidget(C.QQuickWidget_new2())
}

// NewQQuickWidget3 constructs a new QQuickWidget object.
func NewQQuickWidget3(engine *qml.QQmlEngine, parent *qt6.QWidget) *QQuickWidget {

	return newQQuickWidget(C.QQuickWidget_new3((*C.QQmlEngine)(engine.UnsafePointer()), (*C.QWidget)(parent.UnsafePointer())))
}

// NewQQuickWidget4 constructs a new QQuickWidget object.
func NewQQuickWidget4(source *qt6.QUrl) *QQuickWidget {
	defer runtime.KeepAlive(source)

	return newQQuickWidget(C.QQuickWidget_new4((*C.QUrl)(source.UnsafePointer())))
}

// NewQQuickWidget5 constructs a new QQuickWidget object.
func NewQQuickWidget5(source *qt6.QUrl, parent *qt6.QWidget) *QQuickWidget {
	defer runtime.KeepAlive(source)

	return newQQuickWidget(C.QQuickWidget_new5((*C.QUrl)(source.UnsafePointer()), (*C.QWidget)(parent.UnsafePointer())))
}

func (this *QQuickWidget) MetaObject() *qt6.QMetaObject {
	return qt6.UnsafeNewQMetaObject(unsafe.Pointer(C.QQuickWidget_metaObject(this.h)))
}

func (this *QQuickWidget) Metacast(param1 string) unsafe.Pointer {
	param1_Cstring := C.CString(param1)
	defer C.free(unsafe.Pointer(param1_Cstring))
	return (unsafe.Pointer)(C.QQuickWidget_metacast(this.h, param1_Cstring))
}

func QQuickWidget_Tr(s string) string {
	s_Cstring := C.CString(s)
	defer C.free(unsafe.Pointer(s_Cstring))
	var _ms C.struct_miqt_string = C.QQuickWidget_tr(s_Cstring)
	_ret := C.GoStringN(_ms.data, C.int(int64(_ms.len)))
	C.free(unsafe.Pointer(_ms.data))
	return _ret
}

func (this *QQuickWidget) Source() *qt6.QUrl {
	_goptr := qt6.UnsafeNewQUrl(unsafe.Pointer(C.QQuickWidget_source(this.h)))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QQuickWidget) Engine() *qml.QQmlEngine {
	return qml.UnsafeNewQQmlEngine(unsafe.Pointer(C.QQuickWidget_engine(this.h)))
}

func (this *QQuickWidget) RootContext() *qml.QQmlContext {
	return qml.UnsafeNewQQmlContext(unsafe.Pointer(C.QQuickWidget_rootContext(this.h)))
}

func (this *QQuickWidget) RootObject() *QQuickItem {
	return newQQuickItem(C.QQuickWidget_rootObject(this.h))
}

func (this *QQuickWidget) ResizeMode() QQuickWidget__ResizeMode {
	return (QQuickWidget__ResizeMode)(C.QQuickWidget_resizeMode(this.h))
}

func (this *QQuickWidget) SetResizeMode(resizeMode QQuickWidget__ResizeMode) {
	C.QQuickWidget_setResizeMode(this.h, (C.int)(resizeMode))
}

func (this *QQuickWidget) Status() QQuickWidget__Status {
	return (QQuickWidget__Status)(C.QQuickWidget_status(this.h))
}

func (this *QQuickWidget) Errors() []qml.QQmlError {
	var _ma C.struct_miqt_array = C.QQuickWidget_errors(this.h)
	_ret := make([]qml.QQmlError, int(_ma.len))
	_outCast := unsafe.Slice((**C.QQmlError)(unsafe.Pointer(_ma.data)), int(_ma.len))
	for i := 0; i < int(_ma.len); i++ {
		_lv_goptr := qml.UnsafeNewQQmlError(unsafe.Pointer(_outCast[i]))
		_lv_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
		_ret[i] = *_lv_goptr
	}
	return _ret
}

func (this *QQuickWidget) SizeHint() *qt6.QSize {
	_goptr := qt6.UnsafeNewQSize(unsafe.Pointer(C.QQuickWidget_sizeHint(this.h)))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QQuickWidget) InitialSize() *qt6.QSize {
	_goptr := qt6.UnsafeNewQSize(unsafe.Pointer(C.QQuickWidget_initialSize(this.h)))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QQuickWidget) SetFormat(format *qt6.QSurfaceFormat) {
	defer runtime.KeepAlive(format)
	C.QQuickWidget_setFormat(this.h, (*C.QSurfaceFormat)(format.UnsafePointer()))
}

func (this *QQuickWidget) Format() *qt6.QSurfaceFormat {
	_goptr := qt6.UnsafeNewQSurfaceFormat(unsafe.Pointer(C.QQuickWidget_format(this.h)))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QQuickWidget) GrabFramebuffer() *qt6.QImage {
	_goptr := qt6.UnsafeNewQImage(unsafe.Pointer(C.QQuickWidget_grabFramebuffer(this.h)))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QQuickWidget) SetClearColor(color *qt6.QColor) {
	defer runtime.KeepAlive(color)
	C.QQuickWidget_setClearColor(this.h, (*C.QColor)(color.UnsafePointer()))
}

func (this *QQuickWidget) QuickWindow() *QQuickWindow {
	return newQQuickWindow(C.QQuickWidget_quickWindow(this.h))
}

func (this *QQuickWidget) SetSource(source *qt6.QUrl) {
	defer runtime.KeepAlive(source)
	C.QQuickWidget_setSource(this.h, (*C.QUrl)(source.UnsafePointer()))
}

func (this *QQuickWidget) SetContent(url *qt6.QUrl, component *qml.QQmlComponent, item *qt6.QObject) {
	defer runtime.KeepAlive(url)
	C.QQuickWidget_setContent(this.h, (*C.QUrl)(url.UnsafePointer()), (*C.QQmlComponent)(component.UnsafePointer()), (*C.QObject)(item.UnsafePointer()))
}

func (this *QQuickWidget) StatusChanged(param1 QQuickWidget__Status) {
	C.QQuickWidget_statusChanged(this.h, (C.int)(param1))
}
func (this *QQuickWidget) OnStatusChanged(slot func(param1 QQuickWidget__Status)) {
	C.QQuickWidget_connect_statusChanged(this.h, C.intptr_t(cgo.NewHandle(slot)))
}

//export miqt_exec_callback_QQuickWidget_statusChanged
func miqt_exec_callback_QQuickWidget_statusChanged(cb C.intptr_t, param1 C.int) {
	gofunc, ok := cgo.Handle(cb).Value().(func(param1 QQuickWidget__Status))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := (QQuickWidget__Status)(param1)

	gofunc(slotval1)
}

func (this *QQuickWidget) SceneGraphError(error QQuickWindow__SceneGraphError, message string) {
	message_ms := C.struct_miqt_string{}
	message_ms.data = C.CString(message)
	message_ms.len = C.size_t(len(message))
	defer C.free(unsafe.Pointer(message_ms.data))
	C.QQuickWidget_sceneGraphError(this.h, (C.int)(error), message_ms)
}
func (this *QQuickWidget) OnSceneGraphError(slot func(error QQuickWindow__SceneGraphError, message string)) {
	C.QQuickWidget_connect_sceneGraphError(this.h, C.intptr_t(cgo.NewHandle(slot)))
}

//export miqt_exec_callback_QQuickWidget_sceneGraphError
func miqt_exec_callback_QQuickWidget_sceneGraphError(cb C.intptr_t, error C.int, message C.struct_miqt_string) {
	gofunc, ok := cgo.Handle(cb).Value().(func(error QQuickWindow__SceneGraphError, message string))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := (QQuickWindow__SceneGraphError)(error)

	var message_ms C.struct_miqt_string = message
	message_ret := C.GoStringN(message_ms.data, C.int(int64(message_ms.len)))
	C.free(unsafe.Pointer(message_ms.data))
	slotval2 := message_ret

	gofunc(slotval1, slotval2)
}

func QQuickWidget_Tr2(s string, c string) string {
	s_Cstring := C.CString(s)
	defer C.free(unsafe.Pointer(s_Cstring))
	c_Cstring := C.CString(c)
	defer C.free(unsafe.Pointer(c_Cstring))
	var _ms C.struct_miqt_string = C.QQuickWidget_tr2(s_Cstring, c_Cstring)
	_ret := C.GoStringN(_ms.data, C.int(int64(_ms.len)))
	C.free(unsafe.Pointer(_ms.data))
	return _ret
}

func QQuickWidget_Tr3(s string, c string, n int) string {
	s_Cstring := C.CString(s)
	defer C.free(unsafe.Pointer(s_Cstring))
	c_Cstring := C.CString(c)
	defer C.free(unsafe.Pointer(c_Cstring))
	var _ms C.struct_miqt_string = C.QQuickWidget_tr3(s_Cstring, c_Cstring, (C.int)(n))
	_ret := C.GoStringN(_ms.data, C.int(int64(_ms.len)))
	C.free(unsafe.Pointer(_ms.data))
	return _ret
}

// UpdateMicroFocus can only be called from a QQuickWidget that was directly constructed.
func (this *QQuickWidget) UpdateMicroFocus() {

	var _dynamic_cast_ok C.bool = false
	C.QQuickWidget_protectedbase_updateMicroFocus(&_dynamic_cast_ok, unsafe.Pointer(this.h))

	if !_dynamic_cast_ok {
		panic("miqt: can only call protected methods for directly constructed types")
	}

}

// Create can only be called from a QQuickWidget that was directly constructed.
func (this *QQuickWidget) Create() {

	var _dynamic_cast_ok C.bool = false
	C.QQuickWidget_protectedbase_create(&_dynamic_cast_ok, unsafe.Pointer(this.h))

	if !_dynamic_cast_ok {
		panic("miqt: can only call protected methods for directly constructed types")
	}

}

// Destroy can only be called from a QQuickWidget that was directly constructed.
func (this *QQuickWidget) Destroy() {

	var _dynamic_cast_ok C.bool = false
	C.QQuickWidget_protectedbase_destroy(&_dynamic_cast_ok, unsafe.Pointer(this.h))

	if !_dynamic_cast_ok {
		panic("miqt: can only call protected methods for directly constructed types")
	}

}

// FocusNextChild can only be called from a QQuickWidget that was directly constructed.
func (this *QQuickWidget) FocusNextChild() bool {

	var _dynamic_cast_ok C.bool = false
	_method_ret := (bool)(C.QQuickWidget_protectedbase_focusNextChild(&_dynamic_cast_ok, unsafe.Pointer(this.h)))

	if !_dynamic_cast_ok {
		panic("miqt: can only call protected methods for directly constructed types")
	}

	return _method_ret

}

// FocusPreviousChild can only be called from a QQuickWidget that was directly constructed.
func (this *QQuickWidget) FocusPreviousChild() bool {

	var _dynamic_cast_ok C.bool = false
	_method_ret := (bool)(C.QQuickWidget_protectedbase_focusPreviousChild(&_dynamic_cast_ok, unsafe.Pointer(this.h)))

	if !_dynamic_cast_ok {
		panic("miqt: can only call protected methods for directly constructed types")
	}

	return _method_ret

}

// Sender can only be called from a QQuickWidget that was directly constructed.
func (this *QQuickWidget) Sender() *qt6.QObject {

	var _dynamic_cast_ok C.bool = false
	_method_ret := qt6.UnsafeNewQObject(unsafe.Pointer(C.QQuickWidget_protectedbase_sender(&_dynamic_cast_ok, unsafe.Pointer(this.h))))

	if !_dynamic_cast_ok {
		panic("miqt: can only call protected methods for directly constructed types")
	}

	return _method_ret

}

// SenderSignalIndex can only be called from a QQuickWidget that was directly constructed.
func (this *QQuickWidget) SenderSignalIndex() int {

	var _dynamic_cast_ok C.bool = false
	_method_ret := (int)(C.QQuickWidget_protectedbase_senderSignalIndex(&_dynamic_cast_ok, unsafe.Pointer(this.h)))

	if !_dynamic_cast_ok {
		panic("miqt: can only call protected methods for directly constructed types")
	}

	return _method_ret

}

// Receivers can only be called from a QQuickWidget that was directly constructed.
func (this *QQuickWidget) Receivers(signal string) int {
	signal_Cstring := C.CString(signal)
	defer C.free(unsafe.Pointer(signal_Cstring))

	var _dynamic_cast_ok C.bool = false
	_method_ret := (int)(C.QQuickWidget_protectedbase_receivers(&_dynamic_cast_ok, unsafe.Pointer(this.h), signal_Cstring))

	if !_dynamic_cast_ok {
		panic("miqt: can only call protected methods for directly constructed types")
	}

	return _method_ret

}

// IsSignalConnected can only be called from a QQuickWidget that was directly constructed.
func (this *QQuickWidget) IsSignalConnected(signal *qt6.QMetaMethod) bool {
	defer runtime.KeepAlive(signal)

	var _dynamic_cast_ok C.bool = false
	_method_ret := (bool)(C.QQuickWidget_protectedbase_isSignalConnected(&_dynamic_cast_ok, unsafe.Pointer(this.h), (*C.QMetaMethod)(signal.UnsafePointer())))

	if !_dynamic_cast_ok {
		panic("miqt: can only call protected methods for directly constructed types")
	}

	return _method_ret

}

func (this *QQuickWidget) callVirtualBase_SizeHint() *qt6.QSize {

	_goptr := qt6.UnsafeNewQSize(unsafe.Pointer(C.QQuickWidget_virtualbase_sizeHint(unsafe.Pointer(this.h))))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr

}
func (this *QQuickWidget) OnSizeHint(slot func(super func() *qt6.QSize) *qt6.QSize) {
	ok := C.QQuickWidget_override_virtual_sizeHint(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_sizeHint
func miqt_exec_callback_QQuickWidget_sizeHint(self *C.QQuickWidget, cb C.intptr_t) *C.QSize {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func() *qt6.QSize) *qt6.QSize)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc((&QQuickWidget{h: self}).callVirtualBase_SizeHint)
	defer runtime.KeepAlive(virtualReturn)

	return C.QQuickWidget_virtualreturncopy_QSize((*C.QSize)(virtualReturn.UnsafePointer()))

}

func (this *QQuickWidget) callVirtualBase_ResizeEvent(param1 *qt6.QResizeEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickWidget_virtualbase_resizeEvent(unsafe.Pointer(this.h), (*C.QResizeEvent)(param1.UnsafePointer()))

}
func (this *QQuickWidget) OnResizeEvent(slot func(super func(param1 *qt6.QResizeEvent), param1 *qt6.QResizeEvent)) {
	ok := C.QQuickWidget_override_virtual_resizeEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_resizeEvent
func miqt_exec_callback_QQuickWidget_resizeEvent(self *C.QQuickWidget, cb C.intptr_t, param1 *C.QResizeEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QResizeEvent), param1 *qt6.QResizeEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQResizeEvent(unsafe.Pointer(param1))

	gofunc((&QQuickWidget{h: self}).callVirtualBase_ResizeEvent, slotval1)

}

func (this *QQuickWidget) callVirtualBase_TimerEvent(param1 *qt6.QTimerEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickWidget_virtualbase_timerEvent(unsafe.Pointer(this.h), (*C.QTimerEvent)(param1.UnsafePointer()))

}
func (this *QQuickWidget) OnTimerEvent(slot func(super func(param1 *qt6.QTimerEvent), param1 *qt6.QTimerEvent)) {
	ok := C.QQuickWidget_override_virtual_timerEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_timerEvent
func miqt_exec_callback_QQuickWidget_timerEvent(self *C.QQuickWidget, cb C.intptr_t, param1 *C.QTimerEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QTimerEvent), param1 *qt6.QTimerEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQTimerEvent(unsafe.Pointer(param1))

	gofunc((&QQuickWidget{h: self}).callVirtualBase_TimerEvent, slotval1)

}

func (this *QQuickWidget) callVirtualBase_KeyPressEvent(param1 *qt6.QKeyEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickWidget_virtualbase_keyPressEvent(unsafe.Pointer(this.h), (*C.QKeyEvent)(param1.UnsafePointer()))

}
func (this *QQuickWidget) OnKeyPressEvent(slot func(super func(param1 *qt6.QKeyEvent), param1 *qt6.QKeyEvent)) {
	ok := C.QQuickWidget_override_virtual_keyPressEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_keyPressEvent
func miqt_exec_callback_QQuickWidget_keyPressEvent(self *C.QQuickWidget, cb C.intptr_t, param1 *C.QKeyEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QKeyEvent), param1 *qt6.QKeyEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQKeyEvent(unsafe.Pointer(param1))

	gofunc((&QQuickWidget{h: self}).callVirtualBase_KeyPressEvent, slotval1)

}

func (this *QQuickWidget) callVirtualBase_KeyReleaseEvent(param1 *qt6.QKeyEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickWidget_virtualbase_keyReleaseEvent(unsafe.Pointer(this.h), (*C.QKeyEvent)(param1.UnsafePointer()))

}
func (this *QQuickWidget) OnKeyReleaseEvent(slot func(super func(param1 *qt6.QKeyEvent), param1 *qt6.QKeyEvent)) {
	ok := C.QQuickWidget_override_virtual_keyReleaseEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_keyReleaseEvent
func miqt_exec_callback_QQuickWidget_keyReleaseEvent(self *C.QQuickWidget, cb C.intptr_t, param1 *C.QKeyEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QKeyEvent), param1 *qt6.QKeyEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQKeyEvent(unsafe.Pointer(param1))

	gofunc((&QQuickWidget{h: self}).callVirtualBase_KeyReleaseEvent, slotval1)

}

func (this *QQuickWidget) callVirtualBase_MousePressEvent(param1 *qt6.QMouseEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickWidget_virtualbase_mousePressEvent(unsafe.Pointer(this.h), (*C.QMouseEvent)(param1.UnsafePointer()))

}
func (this *QQuickWidget) OnMousePressEvent(slot func(super func(param1 *qt6.QMouseEvent), param1 *qt6.QMouseEvent)) {
	ok := C.QQuickWidget_override_virtual_mousePressEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_mousePressEvent
func miqt_exec_callback_QQuickWidget_mousePressEvent(self *C.QQuickWidget, cb C.intptr_t, param1 *C.QMouseEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QMouseEvent), param1 *qt6.QMouseEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQMouseEvent(unsafe.Pointer(param1))

	gofunc((&QQuickWidget{h: self}).callVirtualBase_MousePressEvent, slotval1)

}

func (this *QQuickWidget) callVirtualBase_MouseReleaseEvent(param1 *qt6.QMouseEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickWidget_virtualbase_mouseReleaseEvent(unsafe.Pointer(this.h), (*C.QMouseEvent)(param1.UnsafePointer()))

}
func (this *QQuickWidget) OnMouseReleaseEvent(slot func(super func(param1 *qt6.QMouseEvent), param1 *qt6.QMouseEvent)) {
	ok := C.QQuickWidget_override_virtual_mouseReleaseEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_mouseReleaseEvent
func miqt_exec_callback_QQuickWidget_mouseReleaseEvent(self *C.QQuickWidget, cb C.intptr_t, param1 *C.QMouseEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QMouseEvent), param1 *qt6.QMouseEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQMouseEvent(unsafe.Pointer(param1))

	gofunc((&QQuickWidget{h: self}).callVirtualBase_MouseReleaseEvent, slotval1)

}

func (this *QQuickWidget) callVirtualBase_MouseMoveEvent(param1 *qt6.QMouseEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickWidget_virtualbase_mouseMoveEvent(unsafe.Pointer(this.h), (*C.QMouseEvent)(param1.UnsafePointer()))

}
func (this *QQuickWidget) OnMouseMoveEvent(slot func(super func(param1 *qt6.QMouseEvent), param1 *qt6.QMouseEvent)) {
	ok := C.QQuickWidget_override_virtual_mouseMoveEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_mouseMoveEvent
func miqt_exec_callback_QQuickWidget_mouseMoveEvent(self *C.QQuickWidget, cb C.intptr_t, param1 *C.QMouseEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QMouseEvent), param1 *qt6.QMouseEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQMouseEvent(unsafe.Pointer(param1))

	gofunc((&QQuickWidget{h: self}).callVirtualBase_MouseMoveEvent, slotval1)

}

func (this *QQuickWidget) callVirtualBase_MouseDoubleClickEvent(param1 *qt6.QMouseEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickWidget_virtualbase_mouseDoubleClickEvent(unsafe.Pointer(this.h), (*C.QMouseEvent)(param1.UnsafePointer()))

}
func (this *QQuickWidget) OnMouseDoubleClickEvent(slot func(super func(param1 *qt6.QMouseEvent), param1 *qt6.QMouseEvent)) {
	ok := C.QQuickWidget_override_virtual_mouseDoubleClickEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_mouseDoubleClickEvent
func miqt_exec_callback_QQuickWidget_mouseDoubleClickEvent(self *C.QQuickWidget, cb C.intptr_t, param1 *C.QMouseEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QMouseEvent), param1 *qt6.QMouseEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQMouseEvent(unsafe.Pointer(param1))

	gofunc((&QQuickWidget{h: self}).callVirtualBase_MouseDoubleClickEvent, slotval1)

}

func (this *QQuickWidget) callVirtualBase_ShowEvent(param1 *qt6.QShowEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickWidget_virtualbase_showEvent(unsafe.Pointer(this.h), (*C.QShowEvent)(param1.UnsafePointer()))

}
func (this *QQuickWidget) OnShowEvent(slot func(super func(param1 *qt6.QShowEvent), param1 *qt6.QShowEvent)) {
	ok := C.QQuickWidget_override_virtual_showEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_showEvent
func miqt_exec_callback_QQuickWidget_showEvent(self *C.QQuickWidget, cb C.intptr_t, param1 *C.QShowEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QShowEvent), param1 *qt6.QShowEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQShowEvent(unsafe.Pointer(param1))

	gofunc((&QQuickWidget{h: self}).callVirtualBase_ShowEvent, slotval1)

}

func (this *QQuickWidget) callVirtualBase_HideEvent(param1 *qt6.QHideEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickWidget_virtualbase_hideEvent(unsafe.Pointer(this.h), (*C.QHideEvent)(param1.UnsafePointer()))

}
func (this *QQuickWidget) OnHideEvent(slot func(super func(param1 *qt6.QHideEvent), param1 *qt6.QHideEvent)) {
	ok := C.QQuickWidget_override_virtual_hideEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_hideEvent
func miqt_exec_callback_QQuickWidget_hideEvent(self *C.QQuickWidget, cb C.intptr_t, param1 *C.QHideEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QHideEvent), param1 *qt6.QHideEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQHideEvent(unsafe.Pointer(param1))

	gofunc((&QQuickWidget{h: self}).callVirtualBase_HideEvent, slotval1)

}

func (this *QQuickWidget) callVirtualBase_FocusInEvent(event *qt6.QFocusEvent) {
	defer runtime.KeepAlive(event)

	C.QQuickWidget_virtualbase_focusInEvent(unsafe.Pointer(this.h), (*C.QFocusEvent)(event.UnsafePointer()))

}
func (this *QQuickWidget) OnFocusInEvent(slot func(super func(event *qt6.QFocusEvent), event *qt6.QFocusEvent)) {
	ok := C.QQuickWidget_override_virtual_focusInEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_focusInEvent
func miqt_exec_callback_QQuickWidget_focusInEvent(self *C.QQuickWidget, cb C.intptr_t, event *C.QFocusEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(event *qt6.QFocusEvent), event *qt6.QFocusEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQFocusEvent(unsafe.Pointer(event))

	gofunc((&QQuickWidget{h: self}).callVirtualBase_FocusInEvent, slotval1)

}

func (this *QQuickWidget) callVirtualBase_FocusOutEvent(event *qt6.QFocusEvent) {
	defer runtime.KeepAlive(event)

	C.QQuickWidget_virtualbase_focusOutEvent(unsafe.Pointer(this.h), (*C.QFocusEvent)(event.UnsafePointer()))

}
func (this *QQuickWidget) OnFocusOutEvent(slot func(super func(event *qt6.QFocusEvent), event *qt6.QFocusEvent)) {
	ok := C.QQuickWidget_override_virtual_focusOutEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_focusOutEvent
func miqt_exec_callback_QQuickWidget_focusOutEvent(self *C.QQuickWidget, cb C.intptr_t, event *C.QFocusEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(event *qt6.QFocusEvent), event *qt6.QFocusEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQFocusEvent(unsafe.Pointer(event))

	gofunc((&QQuickWidget{h: self}).callVirtualBase_FocusOutEvent, slotval1)

}

func (this *QQuickWidget) callVirtualBase_WheelEvent(param1 *qt6.QWheelEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickWidget_virtualbase_wheelEvent(unsafe.Pointer(this.h), (*C.QWheelEvent)(param1.UnsafePointer()))

}
func (this *QQuickWidget) OnWheelEvent(slot func(super func(param1 *qt6.QWheelEvent), param1 *qt6.QWheelEvent)) {
	ok := C.QQuickWidget_override_virtual_wheelEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_wheelEvent
func miqt_exec_callback_QQuickWidget_wheelEvent(self *C.QQuickWidget, cb C.intptr_t, param1 *C.QWheelEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QWheelEvent), param1 *qt6.QWheelEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQWheelEvent(unsafe.Pointer(param1))

	gofunc((&QQuickWidget{h: self}).callVirtualBase_WheelEvent, slotval1)

}

func (this *QQuickWidget) callVirtualBase_DragEnterEvent(param1 *qt6.QDragEnterEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickWidget_virtualbase_dragEnterEvent(unsafe.Pointer(this.h), (*C.QDragEnterEvent)(param1.UnsafePointer()))

}
func (this *QQuickWidget) OnDragEnterEvent(slot func(super func(param1 *qt6.QDragEnterEvent), param1 *qt6.QDragEnterEvent)) {
	ok := C.QQuickWidget_override_virtual_dragEnterEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_dragEnterEvent
func miqt_exec_callback_QQuickWidget_dragEnterEvent(self *C.QQuickWidget, cb C.intptr_t, param1 *C.QDragEnterEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QDragEnterEvent), param1 *qt6.QDragEnterEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQDragEnterEvent(unsafe.Pointer(param1))

	gofunc((&QQuickWidget{h: self}).callVirtualBase_DragEnterEvent, slotval1)

}

func (this *QQuickWidget) callVirtualBase_DragMoveEvent(param1 *qt6.QDragMoveEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickWidget_virtualbase_dragMoveEvent(unsafe.Pointer(this.h), (*C.QDragMoveEvent)(param1.UnsafePointer()))

}
func (this *QQuickWidget) OnDragMoveEvent(slot func(super func(param1 *qt6.QDragMoveEvent), param1 *qt6.QDragMoveEvent)) {
	ok := C.QQuickWidget_override_virtual_dragMoveEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_dragMoveEvent
func miqt_exec_callback_QQuickWidget_dragMoveEvent(self *C.QQuickWidget, cb C.intptr_t, param1 *C.QDragMoveEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QDragMoveEvent), param1 *qt6.QDragMoveEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQDragMoveEvent(unsafe.Pointer(param1))

	gofunc((&QQuickWidget{h: self}).callVirtualBase_DragMoveEvent, slotval1)

}

func (this *QQuickWidget) callVirtualBase_DragLeaveEvent(param1 *qt6.QDragLeaveEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickWidget_virtualbase_dragLeaveEvent(unsafe.Pointer(this.h), (*C.QDragLeaveEvent)(param1.UnsafePointer()))

}
func (this *QQuickWidget) OnDragLeaveEvent(slot func(super func(param1 *qt6.QDragLeaveEvent), param1 *qt6.QDragLeaveEvent)) {
	ok := C.QQuickWidget_override_virtual_dragLeaveEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_dragLeaveEvent
func miqt_exec_callback_QQuickWidget_dragLeaveEvent(self *C.QQuickWidget, cb C.intptr_t, param1 *C.QDragLeaveEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QDragLeaveEvent), param1 *qt6.QDragLeaveEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQDragLeaveEvent(unsafe.Pointer(param1))

	gofunc((&QQuickWidget{h: self}).callVirtualBase_DragLeaveEvent, slotval1)

}

func (this *QQuickWidget) callVirtualBase_DropEvent(param1 *qt6.QDropEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickWidget_virtualbase_dropEvent(unsafe.Pointer(this.h), (*C.QDropEvent)(param1.UnsafePointer()))

}
func (this *QQuickWidget) OnDropEvent(slot func(super func(param1 *qt6.QDropEvent), param1 *qt6.QDropEvent)) {
	ok := C.QQuickWidget_override_virtual_dropEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_dropEvent
func miqt_exec_callback_QQuickWidget_dropEvent(self *C.QQuickWidget, cb C.intptr_t, param1 *C.QDropEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QDropEvent), param1 *qt6.QDropEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQDropEvent(unsafe.Pointer(param1))

	gofunc((&QQuickWidget{h: self}).callVirtualBase_DropEvent, slotval1)

}

func (this *QQuickWidget) callVirtualBase_Event(param1 *qt6.QEvent) bool {
	defer runtime.KeepAlive(param1)

	return (bool)(C.QQuickWidget_virtualbase_event(unsafe.Pointer(this.h), (*C.QEvent)(param1.UnsafePointer())))

}
func (this *QQuickWidget) OnEvent(slot func(super func(param1 *qt6.QEvent) bool, param1 *qt6.QEvent) bool) {
	ok := C.QQuickWidget_override_virtual_event(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_event
func miqt_exec_callback_QQuickWidget_event(self *C.QQuickWidget, cb C.intptr_t, param1 *C.QEvent) C.bool {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QEvent) bool, param1 *qt6.QEvent) bool)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQEvent(unsafe.Pointer(param1))

	virtualReturn := gofunc((&QQuickWidget{h: self}).callVirtualBase_Event, slotval1)

	return (C.bool)(virtualReturn)

}

func (this *QQuickWidget) callVirtualBase_PaintEvent(event *qt6.QPaintEvent) {
	defer runtime.KeepAlive(event)

	C.QQuickWidget_virtualbase_paintEvent(unsafe.Pointer(this.h), (*C.QPaintEvent)(event.UnsafePointer()))

}
func (this *QQuickWidget) OnPaintEvent(slot func(super func(event *qt6.QPaintEvent), event *qt6.QPaintEvent)) {
	ok := C.QQuickWidget_override_virtual_paintEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_paintEvent
func miqt_exec_callback_QQuickWidget_paintEvent(self *C.QQuickWidget, cb C.intptr_t, event *C.QPaintEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(event *qt6.QPaintEvent), event *qt6.QPaintEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQPaintEvent(unsafe.Pointer(event))

	gofunc((&QQuickWidget{h: self}).callVirtualBase_PaintEvent, slotval1)

}

func (this *QQuickWidget) callVirtualBase_FocusNextPrevChild(next bool) bool {

	return (bool)(C.QQuickWidget_virtualbase_focusNextPrevChild(unsafe.Pointer(this.h), (C.bool)(next)))

}
func (this *QQuickWidget) OnFocusNextPrevChild(slot func(super func(next bool) bool, next bool) bool) {
	ok := C.QQuickWidget_override_virtual_focusNextPrevChild(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_focusNextPrevChild
func miqt_exec_callback_QQuickWidget_focusNextPrevChild(self *C.QQuickWidget, cb C.intptr_t, next C.bool) C.bool {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(next bool) bool, next bool) bool)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := (bool)(next)

	virtualReturn := gofunc((&QQuickWidget{h: self}).callVirtualBase_FocusNextPrevChild, slotval1)

	return (C.bool)(virtualReturn)

}

func (this *QQuickWidget) callVirtualBase_DevType() int {

	return (int)(C.QQuickWidget_virtualbase_devType(unsafe.Pointer(this.h)))

}
func (this *QQuickWidget) OnDevType(slot func(super func() int) int) {
	ok := C.QQuickWidget_override_virtual_devType(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_devType
func miqt_exec_callback_QQuickWidget_devType(self *C.QQuickWidget, cb C.intptr_t) C.int {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func() int) int)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc((&QQuickWidget{h: self}).callVirtualBase_DevType)

	return (C.int)(virtualReturn)

}

func (this *QQuickWidget) callVirtualBase_SetVisible(visible bool) {

	C.QQuickWidget_virtualbase_setVisible(unsafe.Pointer(this.h), (C.bool)(visible))

}
func (this *QQuickWidget) OnSetVisible(slot func(super func(visible bool), visible bool)) {
	ok := C.QQuickWidget_override_virtual_setVisible(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_setVisible
func miqt_exec_callback_QQuickWidget_setVisible(self *C.QQuickWidget, cb C.intptr_t, visible C.bool) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(visible bool), visible bool))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := (bool)(visible)

	gofunc((&QQuickWidget{h: self}).callVirtualBase_SetVisible, slotval1)

}

func (this *QQuickWidget) callVirtualBase_MinimumSizeHint() *qt6.QSize {

	_goptr := qt6.UnsafeNewQSize(unsafe.Pointer(C.QQuickWidget_virtualbase_minimumSizeHint(unsafe.Pointer(this.h))))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr

}
func (this *QQuickWidget) OnMinimumSizeHint(slot func(super func() *qt6.QSize) *qt6.QSize) {
	ok := C.QQuickWidget_override_virtual_minimumSizeHint(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_minimumSizeHint
func miqt_exec_callback_QQuickWidget_minimumSizeHint(self *C.QQuickWidget, cb C.intptr_t) *C.QSize {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func() *qt6.QSize) *qt6.QSize)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc((&QQuickWidget{h: self}).callVirtualBase_MinimumSizeHint)
	defer runtime.KeepAlive(virtualReturn)

	return C.QQuickWidget_virtualreturncopy_QSize((*C.QSize)(virtualReturn.UnsafePointer()))

}

func (this *QQuickWidget) callVirtualBase_HeightForWidth(param1 int) int {

	return (int)(C.QQuickWidget_virtualbase_heightForWidth(unsafe.Pointer(this.h), (C.int)(param1)))

}
func (this *QQuickWidget) OnHeightForWidth(slot func(super func(param1 int) int, param1 int) int) {
	ok := C.QQuickWidget_override_virtual_heightForWidth(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_heightForWidth
func miqt_exec_callback_QQuickWidget_heightForWidth(self *C.QQuickWidget, cb C.intptr_t, param1 C.int) C.int {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 int) int, param1 int) int)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := (int)(param1)

	virtualReturn := gofunc((&QQuickWidget{h: self}).callVirtualBase_HeightForWidth, slotval1)

	return (C.int)(virtualReturn)

}

func (this *QQuickWidget) callVirtualBase_HasHeightForWidth() bool {

	return (bool)(C.QQuickWidget_virtualbase_hasHeightForWidth(unsafe.Pointer(this.h)))

}
func (this *QQuickWidget) OnHasHeightForWidth(slot func(super func() bool) bool) {
	ok := C.QQuickWidget_override_virtual_hasHeightForWidth(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_hasHeightForWidth
func miqt_exec_callback_QQuickWidget_hasHeightForWidth(self *C.QQuickWidget, cb C.intptr_t) C.bool {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func() bool) bool)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc((&QQuickWidget{h: self}).callVirtualBase_HasHeightForWidth)

	return (C.bool)(virtualReturn)

}

func (this *QQuickWidget) callVirtualBase_PaintEngine() *qt6.QPaintEngine {

	return qt6.UnsafeNewQPaintEngine(unsafe.Pointer(C.QQuickWidget_virtualbase_paintEngine(unsafe.Pointer(this.h))))

}
func (this *QQuickWidget) OnPaintEngine(slot func(super func() *qt6.QPaintEngine) *qt6.QPaintEngine) {
	ok := C.QQuickWidget_override_virtual_paintEngine(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_paintEngine
func miqt_exec_callback_QQuickWidget_paintEngine(self *C.QQuickWidget, cb C.intptr_t) *C.QPaintEngine {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func() *qt6.QPaintEngine) *qt6.QPaintEngine)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc((&QQuickWidget{h: self}).callVirtualBase_PaintEngine)
	defer runtime.KeepAlive(virtualReturn)

	return (*C.QPaintEngine)(virtualReturn.UnsafePointer())

}

func (this *QQuickWidget) callVirtualBase_EnterEvent(event *qt6.QEnterEvent) {
	defer runtime.KeepAlive(event)

	C.QQuickWidget_virtualbase_enterEvent(unsafe.Pointer(this.h), (*C.QEnterEvent)(event.UnsafePointer()))

}
func (this *QQuickWidget) OnEnterEvent(slot func(super func(event *qt6.QEnterEvent), event *qt6.QEnterEvent)) {
	ok := C.QQuickWidget_override_virtual_enterEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_enterEvent
func miqt_exec_callback_QQuickWidget_enterEvent(self *C.QQuickWidget, cb C.intptr_t, event *C.QEnterEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(event *qt6.QEnterEvent), event *qt6.QEnterEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQEnterEvent(unsafe.Pointer(event))

	gofunc((&QQuickWidget{h: self}).callVirtualBase_EnterEvent, slotval1)

}

func (this *QQuickWidget) callVirtualBase_LeaveEvent(event *qt6.QEvent) {
	defer runtime.KeepAlive(event)

	C.QQuickWidget_virtualbase_leaveEvent(unsafe.Pointer(this.h), (*C.QEvent)(event.UnsafePointer()))

}
func (this *QQuickWidget) OnLeaveEvent(slot func(super func(event *qt6.QEvent), event *qt6.QEvent)) {
	ok := C.QQuickWidget_override_virtual_leaveEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_leaveEvent
func miqt_exec_callback_QQuickWidget_leaveEvent(self *C.QQuickWidget, cb C.intptr_t, event *C.QEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(event *qt6.QEvent), event *qt6.QEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQEvent(unsafe.Pointer(event))

	gofunc((&QQuickWidget{h: self}).callVirtualBase_LeaveEvent, slotval1)

}

func (this *QQuickWidget) callVirtualBase_MoveEvent(event *qt6.QMoveEvent) {
	defer runtime.KeepAlive(event)

	C.QQuickWidget_virtualbase_moveEvent(unsafe.Pointer(this.h), (*C.QMoveEvent)(event.UnsafePointer()))

}
func (this *QQuickWidget) OnMoveEvent(slot func(super func(event *qt6.QMoveEvent), event *qt6.QMoveEvent)) {
	ok := C.QQuickWidget_override_virtual_moveEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_moveEvent
func miqt_exec_callback_QQuickWidget_moveEvent(self *C.QQuickWidget, cb C.intptr_t, event *C.QMoveEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(event *qt6.QMoveEvent), event *qt6.QMoveEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQMoveEvent(unsafe.Pointer(event))

	gofunc((&QQuickWidget{h: self}).callVirtualBase_MoveEvent, slotval1)

}

func (this *QQuickWidget) callVirtualBase_CloseEvent(event *qt6.QCloseEvent) {
	defer runtime.KeepAlive(event)

	C.QQuickWidget_virtualbase_closeEvent(unsafe.Pointer(this.h), (*C.QCloseEvent)(event.UnsafePointer()))

}
func (this *QQuickWidget) OnCloseEvent(slot func(super func(event *qt6.QCloseEvent), event *qt6.QCloseEvent)) {
	ok := C.QQuickWidget_override_virtual_closeEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_closeEvent
func miqt_exec_callback_QQuickWidget_closeEvent(self *C.QQuickWidget, cb C.intptr_t, event *C.QCloseEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(event *qt6.QCloseEvent), event *qt6.QCloseEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQCloseEvent(unsafe.Pointer(event))

	gofunc((&QQuickWidget{h: self}).callVirtualBase_CloseEvent, slotval1)

}

func (this *QQuickWidget) callVirtualBase_ContextMenuEvent(event *qt6.QContextMenuEvent) {
	defer runtime.KeepAlive(event)

	C.QQuickWidget_virtualbase_contextMenuEvent(unsafe.Pointer(this.h), (*C.QContextMenuEvent)(event.UnsafePointer()))

}
func (this *QQuickWidget) OnContextMenuEvent(slot func(super func(event *qt6.QContextMenuEvent), event *qt6.QContextMenuEvent)) {
	ok := C.QQuickWidget_override_virtual_contextMenuEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_contextMenuEvent
func miqt_exec_callback_QQuickWidget_contextMenuEvent(self *C.QQuickWidget, cb C.intptr_t, event *C.QContextMenuEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(event *qt6.QContextMenuEvent), event *qt6.QContextMenuEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQContextMenuEvent(unsafe.Pointer(event))

	gofunc((&QQuickWidget{h: self}).callVirtualBase_ContextMenuEvent, slotval1)

}

func (this *QQuickWidget) callVirtualBase_TabletEvent(event *qt6.QTabletEvent) {
	defer runtime.KeepAlive(event)

	C.QQuickWidget_virtualbase_tabletEvent(unsafe.Pointer(this.h), (*C.QTabletEvent)(event.UnsafePointer()))

}
func (this *QQuickWidget) OnTabletEvent(slot func(super func(event *qt6.QTabletEvent), event *qt6.QTabletEvent)) {
	ok := C.QQuickWidget_override_virtual_tabletEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_tabletEvent
func miqt_exec_callback_QQuickWidget_tabletEvent(self *C.QQuickWidget, cb C.intptr_t, event *C.QTabletEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(event *qt6.QTabletEvent), event *qt6.QTabletEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQTabletEvent(unsafe.Pointer(event))

	gofunc((&QQuickWidget{h: self}).callVirtualBase_TabletEvent, slotval1)

}

func (this *QQuickWidget) callVirtualBase_ActionEvent(event *qt6.QActionEvent) {
	defer runtime.KeepAlive(event)

	C.QQuickWidget_virtualbase_actionEvent(unsafe.Pointer(this.h), (*C.QActionEvent)(event.UnsafePointer()))

}
func (this *QQuickWidget) OnActionEvent(slot func(super func(event *qt6.QActionEvent), event *qt6.QActionEvent)) {
	ok := C.QQuickWidget_override_virtual_actionEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_actionEvent
func miqt_exec_callback_QQuickWidget_actionEvent(self *C.QQuickWidget, cb C.intptr_t, event *C.QActionEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(event *qt6.QActionEvent), event *qt6.QActionEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQActionEvent(unsafe.Pointer(event))

	gofunc((&QQuickWidget{h: self}).callVirtualBase_ActionEvent, slotval1)

}

func (this *QQuickWidget) callVirtualBase_NativeEvent(eventType []byte, message unsafe.Pointer, result *uintptr) bool {
	defer runtime.KeepAlive(eventType)
	eventType_alias := C.struct_miqt_string{}
	if len(eventType) > 0 {
		eventType_alias.data = (*C.char)(unsafe.Pointer(&eventType[0]))
	} else {
		eventType_alias.data = (*C.char)(unsafe.Pointer(nil))
	}
	eventType_alias.len = C.size_t(len(eventType))

	return (bool)(C.QQuickWidget_virtualbase_nativeEvent(unsafe.Pointer(this.h), eventType_alias, message, (*C.intptr_t)(unsafe.Pointer(result))))

}
func (this *QQuickWidget) OnNativeEvent(slot func(super func(eventType []byte, message unsafe.Pointer, result *uintptr) bool, eventType []byte, message unsafe.Pointer, result *uintptr) bool) {
	ok := C.QQuickWidget_override_virtual_nativeEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_nativeEvent
func miqt_exec_callback_QQuickWidget_nativeEvent(self *C.QQuickWidget, cb C.intptr_t, eventType C.struct_miqt_string, message unsafe.Pointer, result *C.intptr_t) C.bool {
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

	virtualReturn := gofunc((&QQuickWidget{h: self}).callVirtualBase_NativeEvent, slotval1, slotval2, slotval3)

	return (C.bool)(virtualReturn)

}

func (this *QQuickWidget) callVirtualBase_ChangeEvent(param1 *qt6.QEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickWidget_virtualbase_changeEvent(unsafe.Pointer(this.h), (*C.QEvent)(param1.UnsafePointer()))

}
func (this *QQuickWidget) OnChangeEvent(slot func(super func(param1 *qt6.QEvent), param1 *qt6.QEvent)) {
	ok := C.QQuickWidget_override_virtual_changeEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_changeEvent
func miqt_exec_callback_QQuickWidget_changeEvent(self *C.QQuickWidget, cb C.intptr_t, param1 *C.QEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QEvent), param1 *qt6.QEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQEvent(unsafe.Pointer(param1))

	gofunc((&QQuickWidget{h: self}).callVirtualBase_ChangeEvent, slotval1)

}

func (this *QQuickWidget) callVirtualBase_Metric(param1 qt6.QPaintDevice__PaintDeviceMetric) int {

	return (int)(C.QQuickWidget_virtualbase_metric(unsafe.Pointer(this.h), (C.int)(param1)))

}
func (this *QQuickWidget) OnMetric(slot func(super func(param1 qt6.QPaintDevice__PaintDeviceMetric) int, param1 qt6.QPaintDevice__PaintDeviceMetric) int) {
	ok := C.QQuickWidget_override_virtual_metric(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_metric
func miqt_exec_callback_QQuickWidget_metric(self *C.QQuickWidget, cb C.intptr_t, param1 C.int) C.int {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 qt6.QPaintDevice__PaintDeviceMetric) int, param1 qt6.QPaintDevice__PaintDeviceMetric) int)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := (qt6.QPaintDevice__PaintDeviceMetric)(param1)

	virtualReturn := gofunc((&QQuickWidget{h: self}).callVirtualBase_Metric, slotval1)

	return (C.int)(virtualReturn)

}

func (this *QQuickWidget) callVirtualBase_InitPainter(painter *qt6.QPainter) {
	defer runtime.KeepAlive(painter)

	C.QQuickWidget_virtualbase_initPainter(unsafe.Pointer(this.h), (*C.QPainter)(painter.UnsafePointer()))

}
func (this *QQuickWidget) OnInitPainter(slot func(super func(painter *qt6.QPainter), painter *qt6.QPainter)) {
	ok := C.QQuickWidget_override_virtual_initPainter(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_initPainter
func miqt_exec_callback_QQuickWidget_initPainter(self *C.QQuickWidget, cb C.intptr_t, painter *C.QPainter) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(painter *qt6.QPainter), painter *qt6.QPainter))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQPainter(unsafe.Pointer(painter))

	gofunc((&QQuickWidget{h: self}).callVirtualBase_InitPainter, slotval1)

}

func (this *QQuickWidget) callVirtualBase_Redirected(offset *qt6.QPoint) *qt6.QPaintDevice {
	defer runtime.KeepAlive(offset)

	return qt6.UnsafeNewQPaintDevice(unsafe.Pointer(C.QQuickWidget_virtualbase_redirected(unsafe.Pointer(this.h), (*C.QPoint)(offset.UnsafePointer()))))

}
func (this *QQuickWidget) OnRedirected(slot func(super func(offset *qt6.QPoint) *qt6.QPaintDevice, offset *qt6.QPoint) *qt6.QPaintDevice) {
	ok := C.QQuickWidget_override_virtual_redirected(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_redirected
func miqt_exec_callback_QQuickWidget_redirected(self *C.QQuickWidget, cb C.intptr_t, offset *C.QPoint) *C.QPaintDevice {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(offset *qt6.QPoint) *qt6.QPaintDevice, offset *qt6.QPoint) *qt6.QPaintDevice)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQPoint(unsafe.Pointer(offset))

	virtualReturn := gofunc((&QQuickWidget{h: self}).callVirtualBase_Redirected, slotval1)
	defer runtime.KeepAlive(virtualReturn)

	return (*C.QPaintDevice)(virtualReturn.UnsafePointer())

}

func (this *QQuickWidget) callVirtualBase_SharedPainter() *qt6.QPainter {

	return qt6.UnsafeNewQPainter(unsafe.Pointer(C.QQuickWidget_virtualbase_sharedPainter(unsafe.Pointer(this.h))))

}
func (this *QQuickWidget) OnSharedPainter(slot func(super func() *qt6.QPainter) *qt6.QPainter) {
	ok := C.QQuickWidget_override_virtual_sharedPainter(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_sharedPainter
func miqt_exec_callback_QQuickWidget_sharedPainter(self *C.QQuickWidget, cb C.intptr_t) *C.QPainter {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func() *qt6.QPainter) *qt6.QPainter)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc((&QQuickWidget{h: self}).callVirtualBase_SharedPainter)
	defer runtime.KeepAlive(virtualReturn)

	return (*C.QPainter)(virtualReturn.UnsafePointer())

}

func (this *QQuickWidget) callVirtualBase_InputMethodEvent(param1 *qt6.QInputMethodEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickWidget_virtualbase_inputMethodEvent(unsafe.Pointer(this.h), (*C.QInputMethodEvent)(param1.UnsafePointer()))

}
func (this *QQuickWidget) OnInputMethodEvent(slot func(super func(param1 *qt6.QInputMethodEvent), param1 *qt6.QInputMethodEvent)) {
	ok := C.QQuickWidget_override_virtual_inputMethodEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_inputMethodEvent
func miqt_exec_callback_QQuickWidget_inputMethodEvent(self *C.QQuickWidget, cb C.intptr_t, param1 *C.QInputMethodEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QInputMethodEvent), param1 *qt6.QInputMethodEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQInputMethodEvent(unsafe.Pointer(param1))

	gofunc((&QQuickWidget{h: self}).callVirtualBase_InputMethodEvent, slotval1)

}

func (this *QQuickWidget) callVirtualBase_InputMethodQuery(param1 qt6.InputMethodQuery) *qt6.QVariant {

	_goptr := qt6.UnsafeNewQVariant(unsafe.Pointer(C.QQuickWidget_virtualbase_inputMethodQuery(unsafe.Pointer(this.h), (C.int)(param1))))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr

}
func (this *QQuickWidget) OnInputMethodQuery(slot func(super func(param1 qt6.InputMethodQuery) *qt6.QVariant, param1 qt6.InputMethodQuery) *qt6.QVariant) {
	ok := C.QQuickWidget_override_virtual_inputMethodQuery(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_inputMethodQuery
func miqt_exec_callback_QQuickWidget_inputMethodQuery(self *C.QQuickWidget, cb C.intptr_t, param1 C.int) *C.QVariant {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 qt6.InputMethodQuery) *qt6.QVariant, param1 qt6.InputMethodQuery) *qt6.QVariant)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := (qt6.InputMethodQuery)(param1)

	virtualReturn := gofunc((&QQuickWidget{h: self}).callVirtualBase_InputMethodQuery, slotval1)
	defer runtime.KeepAlive(virtualReturn)

	return C.QQuickWidget_virtualreturncopy_QVariant((*C.QVariant)(virtualReturn.UnsafePointer()))

}

func (this *QQuickWidget) callVirtualBase_EventFilter(watched *qt6.QObject, event *qt6.QEvent) bool {
	defer runtime.KeepAlive(event)

	return (bool)(C.QQuickWidget_virtualbase_eventFilter(unsafe.Pointer(this.h), (*C.QObject)(watched.UnsafePointer()), (*C.QEvent)(event.UnsafePointer())))

}
func (this *QQuickWidget) OnEventFilter(slot func(super func(watched *qt6.QObject, event *qt6.QEvent) bool, watched *qt6.QObject, event *qt6.QEvent) bool) {
	ok := C.QQuickWidget_override_virtual_eventFilter(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_eventFilter
func miqt_exec_callback_QQuickWidget_eventFilter(self *C.QQuickWidget, cb C.intptr_t, watched *C.QObject, event *C.QEvent) C.bool {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(watched *qt6.QObject, event *qt6.QEvent) bool, watched *qt6.QObject, event *qt6.QEvent) bool)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQObject(unsafe.Pointer(watched))

	slotval2 := qt6.UnsafeNewQEvent(unsafe.Pointer(event))

	virtualReturn := gofunc((&QQuickWidget{h: self}).callVirtualBase_EventFilter, slotval1, slotval2)

	return (C.bool)(virtualReturn)

}

func (this *QQuickWidget) callVirtualBase_ChildEvent(event *qt6.QChildEvent) {
	defer runtime.KeepAlive(event)

	C.QQuickWidget_virtualbase_childEvent(unsafe.Pointer(this.h), (*C.QChildEvent)(event.UnsafePointer()))

}
func (this *QQuickWidget) OnChildEvent(slot func(super func(event *qt6.QChildEvent), event *qt6.QChildEvent)) {
	ok := C.QQuickWidget_override_virtual_childEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_childEvent
func miqt_exec_callback_QQuickWidget_childEvent(self *C.QQuickWidget, cb C.intptr_t, event *C.QChildEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(event *qt6.QChildEvent), event *qt6.QChildEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQChildEvent(unsafe.Pointer(event))

	gofunc((&QQuickWidget{h: self}).callVirtualBase_ChildEvent, slotval1)

}

func (this *QQuickWidget) callVirtualBase_CustomEvent(event *qt6.QEvent) {
	defer runtime.KeepAlive(event)

	C.QQuickWidget_virtualbase_customEvent(unsafe.Pointer(this.h), (*C.QEvent)(event.UnsafePointer()))

}
func (this *QQuickWidget) OnCustomEvent(slot func(super func(event *qt6.QEvent), event *qt6.QEvent)) {
	ok := C.QQuickWidget_override_virtual_customEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_customEvent
func miqt_exec_callback_QQuickWidget_customEvent(self *C.QQuickWidget, cb C.intptr_t, event *C.QEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(event *qt6.QEvent), event *qt6.QEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQEvent(unsafe.Pointer(event))

	gofunc((&QQuickWidget{h: self}).callVirtualBase_CustomEvent, slotval1)

}

func (this *QQuickWidget) callVirtualBase_ConnectNotify(signal *qt6.QMetaMethod) {
	defer runtime.KeepAlive(signal)

	C.QQuickWidget_virtualbase_connectNotify(unsafe.Pointer(this.h), (*C.QMetaMethod)(signal.UnsafePointer()))

}
func (this *QQuickWidget) OnConnectNotify(slot func(super func(signal *qt6.QMetaMethod), signal *qt6.QMetaMethod)) {
	ok := C.QQuickWidget_override_virtual_connectNotify(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_connectNotify
func miqt_exec_callback_QQuickWidget_connectNotify(self *C.QQuickWidget, cb C.intptr_t, signal *C.QMetaMethod) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(signal *qt6.QMetaMethod), signal *qt6.QMetaMethod))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQMetaMethod(unsafe.Pointer(signal))

	gofunc((&QQuickWidget{h: self}).callVirtualBase_ConnectNotify, slotval1)

}

func (this *QQuickWidget) callVirtualBase_DisconnectNotify(signal *qt6.QMetaMethod) {
	defer runtime.KeepAlive(signal)

	C.QQuickWidget_virtualbase_disconnectNotify(unsafe.Pointer(this.h), (*C.QMetaMethod)(signal.UnsafePointer()))

}
func (this *QQuickWidget) OnDisconnectNotify(slot func(super func(signal *qt6.QMetaMethod), signal *qt6.QMetaMethod)) {
	ok := C.QQuickWidget_override_virtual_disconnectNotify(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWidget_disconnectNotify
func miqt_exec_callback_QQuickWidget_disconnectNotify(self *C.QQuickWidget, cb C.intptr_t, signal *C.QMetaMethod) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(signal *qt6.QMetaMethod), signal *qt6.QMetaMethod))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQMetaMethod(unsafe.Pointer(signal))

	gofunc((&QQuickWidget{h: self}).callVirtualBase_DisconnectNotify, slotval1)

}

// Delete this object from C++ memory.
func (this *QQuickWidget) Delete() {
	C.QQuickWidget_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
// This is a QObject class, so this is unsupported: the bindings do not
// keep it alive during calls into C++, and its parent may delete it.
func (this *QQuickWidget) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QQuickWidget_delete((*C.QQuickWidget)(gc[0]))
	})
	this.miqtSetGC(gc)
}
