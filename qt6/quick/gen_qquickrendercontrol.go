package quick

/*

#include "gen_qquickrendercontrol.h"
#include <stdlib.h>

*/
import "C"

import (
	"github.com/mappu/miqt/qt6"
	"runtime"
	"runtime/cgo"
	"unsafe"
)

type QQuickRenderControl struct {
	h  *C.QQuickRenderControl
	gc *[1]unsafe.Pointer
	*qt6.QObject
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QQuickRenderControl) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
}

func (this *QQuickRenderControl) cPointer() *C.QQuickRenderControl {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QQuickRenderControl) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQQuickRenderControl constructs the type using only CGO pointers.
func newQQuickRenderControl(h *C.QQuickRenderControl) *QQuickRenderControl {
	if h == nil {
		return nil
	}
	var outptr_QObject *C.QObject = nil
	C.QQuickRenderControl_virtbase(h, &outptr_QObject)

	return &QQuickRenderControl{h: h,
		QObject: qt6.UnsafeNewQObject(unsafe.Pointer(outptr_QObject))}
}

// UnsafeNewQQuickRenderControl constructs the type using only unsafe pointers.
func UnsafeNewQQuickRenderControl(h unsafe.Pointer) *QQuickRenderControl {
	return newQQuickRenderControl((*C.QQuickRenderControl)(h))
}

// NewQQuickRenderControl constructs a new QQuickRenderControl object.
func NewQQuickRenderControl() *QQuickRenderControl {

	return newQQuickRenderControl(C.QQuickRenderControl_new())
}

// NewQQuickRenderControl2 constructs a new QQuickRenderControl object.
func NewQQuickRenderControl2(parent *qt6.QObject) *QQuickRenderControl {

	return newQQuickRenderControl(C.QQuickRenderControl_new2((*C.QObject)(parent.UnsafePointer())))
}

func (this *QQuickRenderControl) MetaObject() *qt6.QMetaObject {
	return qt6.UnsafeNewQMetaObject(unsafe.Pointer(C.QQuickRenderControl_metaObject(this.h)))
}

func (this *QQuickRenderControl) Metacast(param1 string) unsafe.Pointer {
	param1_Cstring := C.CString(param1)
	defer C.free(unsafe.Pointer(param1_Cstring))
	return (unsafe.Pointer)(C.QQuickRenderControl_metacast(this.h, param1_Cstring))
}

func QQuickRenderControl_Tr(s string) string {
	s_Cstring := C.CString(s)
	defer C.free(unsafe.Pointer(s_Cstring))
	var _ms C.struct_miqt_string = C.QQuickRenderControl_tr(s_Cstring)
	_ret := C.GoStringN(_ms.data, C.int(int64(_ms.len)))
	C.free(unsafe.Pointer(_ms.data))
	return _ret
}

func (this *QQuickRenderControl) PrepareThread(targetThread *qt6.QThread) {
	C.QQuickRenderControl_prepareThread(this.h, (*C.QThread)(targetThread.UnsafePointer()))
}

func (this *QQuickRenderControl) SetSamples(sampleCount int) {
	C.QQuickRenderControl_setSamples(this.h, (C.int)(sampleCount))
}

func (this *QQuickRenderControl) Samples() int {
	return (int)(C.QQuickRenderControl_samples(this.h))
}

func (this *QQuickRenderControl) Initialize() bool {
	return (bool)(C.QQuickRenderControl_initialize(this.h))
}

func (this *QQuickRenderControl) Invalidate() {
	C.QQuickRenderControl_invalidate(this.h)
}

func (this *QQuickRenderControl) BeginFrame() {
	C.QQuickRenderControl_beginFrame(this.h)
}

func (this *QQuickRenderControl) EndFrame() {
	C.QQuickRenderControl_endFrame(this.h)
}

func (this *QQuickRenderControl) PolishItems() {
	C.QQuickRenderControl_polishItems(this.h)
}

func (this *QQuickRenderControl) Sync() bool {
	return (bool)(C.QQuickRenderControl_sync(this.h))
}

func (this *QQuickRenderControl) Render() {
	C.QQuickRenderControl_render(this.h)
}

func QQuickRenderControl_RenderWindowFor(win *QQuickWindow) *qt6.QWindow {
	return qt6.UnsafeNewQWindow(unsafe.Pointer(C.QQuickRenderControl_renderWindowFor(win.cPointer())))
}

func (this *QQuickRenderControl) RenderWindow(offset *qt6.QPoint) *qt6.QWindow {
	defer runtime.KeepAlive(offset)
	return qt6.UnsafeNewQWindow(unsafe.Pointer(C.QQuickRenderControl_renderWindow(this.h, (*C.QPoint)(offset.UnsafePointer()))))
}

func (this *QQuickRenderControl) Window() *QQuickWindow {
	return newQQuickWindow(C.QQuickRenderControl_window(this.h))
}

func (this *QQuickRenderControl) RenderRequested() {
	C.QQuickRenderControl_renderRequested(this.h)
}
func (this *QQuickRenderControl) OnRenderRequested(slot func()) {
	C.QQuickRenderControl_connect_renderRequested(this.h, C.intptr_t(cgo.NewHandle(slot)))
}

//export miqt_exec_callback_QQuickRenderControl_renderRequested
func miqt_exec_callback_QQuickRenderControl_renderRequested(cb C.intptr_t) {
	gofunc, ok := cgo.Handle(cb).Value().(func())
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	gofunc()
}

func (this *QQuickRenderControl) SceneChanged() {
	C.QQuickRenderControl_sceneChanged(this.h)
}
func (this *QQuickRenderControl) OnSceneChanged(slot func()) {
	C.QQuickRenderControl_connect_sceneChanged(this.h, C.intptr_t(cgo.NewHandle(slot)))
}

//export miqt_exec_callback_QQuickRenderControl_sceneChanged
func miqt_exec_callback_QQuickRenderControl_sceneChanged(cb C.intptr_t) {
	gofunc, ok := cgo.Handle(cb).Value().(func())
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	gofunc()
}

func QQuickRenderControl_Tr2(s string, c string) string {
	s_Cstring := C.CString(s)
	defer C.free(unsafe.Pointer(s_Cstring))
	c_Cstring := C.CString(c)
	defer C.free(unsafe.Pointer(c_Cstring))
	var _ms C.struct_miqt_string = C.QQuickRenderControl_tr2(s_Cstring, c_Cstring)
	_ret := C.GoStringN(_ms.data, C.int(int64(_ms.len)))
	C.free(unsafe.Pointer(_ms.data))
	return _ret
}

func QQuickRenderControl_Tr3(s string, c string, n int) string {
	s_Cstring := C.CString(s)
	defer C.free(unsafe.Pointer(s_Cstring))
	c_Cstring := C.CString(c)
	defer C.free(unsafe.Pointer(c_Cstring))
	var _ms C.struct_miqt_string = C.QQuickRenderControl_tr3(s_Cstring, c_Cstring, (C.int)(n))
	_ret := C.GoStringN(_ms.data, C.int(int64(_ms.len)))
	C.free(unsafe.Pointer(_ms.data))
	return _ret
}

func QQuickRenderControl_RenderWindowFor2(win *QQuickWindow, offset *qt6.QPoint) *qt6.QWindow {
	defer runtime.KeepAlive(offset)
	return qt6.UnsafeNewQWindow(unsafe.Pointer(C.QQuickRenderControl_renderWindowFor2(win.cPointer(), (*C.QPoint)(offset.UnsafePointer()))))
}

// Sender can only be called from a QQuickRenderControl that was directly constructed.
func (this *QQuickRenderControl) Sender() *qt6.QObject {

	var _dynamic_cast_ok C.bool = false
	_method_ret := qt6.UnsafeNewQObject(unsafe.Pointer(C.QQuickRenderControl_protectedbase_sender(&_dynamic_cast_ok, unsafe.Pointer(this.h))))

	if !_dynamic_cast_ok {
		panic("miqt: can only call protected methods for directly constructed types")
	}

	return _method_ret

}

// SenderSignalIndex can only be called from a QQuickRenderControl that was directly constructed.
func (this *QQuickRenderControl) SenderSignalIndex() int {

	var _dynamic_cast_ok C.bool = false
	_method_ret := (int)(C.QQuickRenderControl_protectedbase_senderSignalIndex(&_dynamic_cast_ok, unsafe.Pointer(this.h)))

	if !_dynamic_cast_ok {
		panic("miqt: can only call protected methods for directly constructed types")
	}

	return _method_ret

}

// Receivers can only be called from a QQuickRenderControl that was directly constructed.
func (this *QQuickRenderControl) Receivers(signal string) int {
	signal_Cstring := C.CString(signal)
	defer C.free(unsafe.Pointer(signal_Cstring))

	var _dynamic_cast_ok C.bool = false
	_method_ret := (int)(C.QQuickRenderControl_protectedbase_receivers(&_dynamic_cast_ok, unsafe.Pointer(this.h), signal_Cstring))

	if !_dynamic_cast_ok {
		panic("miqt: can only call protected methods for directly constructed types")
	}

	return _method_ret

}

// IsSignalConnected can only be called from a QQuickRenderControl that was directly constructed.
func (this *QQuickRenderControl) IsSignalConnected(signal *qt6.QMetaMethod) bool {
	defer runtime.KeepAlive(signal)

	var _dynamic_cast_ok C.bool = false
	_method_ret := (bool)(C.QQuickRenderControl_protectedbase_isSignalConnected(&_dynamic_cast_ok, unsafe.Pointer(this.h), (*C.QMetaMethod)(signal.UnsafePointer())))

	if !_dynamic_cast_ok {
		panic("miqt: can only call protected methods for directly constructed types")
	}

	return _method_ret

}

func (this *QQuickRenderControl) callVirtualBase_RenderWindow(offset *qt6.QPoint) *qt6.QWindow {
	defer runtime.KeepAlive(offset)

	return qt6.UnsafeNewQWindow(unsafe.Pointer(C.QQuickRenderControl_virtualbase_renderWindow(unsafe.Pointer(this.h), (*C.QPoint)(offset.UnsafePointer()))))

}
func (this *QQuickRenderControl) OnRenderWindow(slot func(super func(offset *qt6.QPoint) *qt6.QWindow, offset *qt6.QPoint) *qt6.QWindow) {
	ok := C.QQuickRenderControl_override_virtual_renderWindow(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickRenderControl_renderWindow
func miqt_exec_callback_QQuickRenderControl_renderWindow(self *C.QQuickRenderControl, cb C.intptr_t, offset *C.QPoint) *C.QWindow {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(offset *qt6.QPoint) *qt6.QWindow, offset *qt6.QPoint) *qt6.QWindow)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQPoint(unsafe.Pointer(offset))

	virtualReturn := gofunc((&QQuickRenderControl{h: self}).callVirtualBase_RenderWindow, slotval1)

	return (*C.QWindow)(virtualReturn.UnsafePointer())

}

func (this *QQuickRenderControl) callVirtualBase_Event(event *qt6.QEvent) bool {
	defer runtime.KeepAlive(event)

	return (bool)(C.QQuickRenderControl_virtualbase_event(unsafe.Pointer(this.h), (*C.QEvent)(event.UnsafePointer())))

}
func (this *QQuickRenderControl) OnEvent(slot func(super func(event *qt6.QEvent) bool, event *qt6.QEvent) bool) {
	ok := C.QQuickRenderControl_override_virtual_event(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickRenderControl_event
func miqt_exec_callback_QQuickRenderControl_event(self *C.QQuickRenderControl, cb C.intptr_t, event *C.QEvent) C.bool {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(event *qt6.QEvent) bool, event *qt6.QEvent) bool)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQEvent(unsafe.Pointer(event))

	virtualReturn := gofunc((&QQuickRenderControl{h: self}).callVirtualBase_Event, slotval1)

	return (C.bool)(virtualReturn)

}

func (this *QQuickRenderControl) callVirtualBase_EventFilter(watched *qt6.QObject, event *qt6.QEvent) bool {
	defer runtime.KeepAlive(event)

	return (bool)(C.QQuickRenderControl_virtualbase_eventFilter(unsafe.Pointer(this.h), (*C.QObject)(watched.UnsafePointer()), (*C.QEvent)(event.UnsafePointer())))

}
func (this *QQuickRenderControl) OnEventFilter(slot func(super func(watched *qt6.QObject, event *qt6.QEvent) bool, watched *qt6.QObject, event *qt6.QEvent) bool) {
	ok := C.QQuickRenderControl_override_virtual_eventFilter(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickRenderControl_eventFilter
func miqt_exec_callback_QQuickRenderControl_eventFilter(self *C.QQuickRenderControl, cb C.intptr_t, watched *C.QObject, event *C.QEvent) C.bool {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(watched *qt6.QObject, event *qt6.QEvent) bool, watched *qt6.QObject, event *qt6.QEvent) bool)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQObject(unsafe.Pointer(watched))

	slotval2 := qt6.UnsafeNewQEvent(unsafe.Pointer(event))

	virtualReturn := gofunc((&QQuickRenderControl{h: self}).callVirtualBase_EventFilter, slotval1, slotval2)

	return (C.bool)(virtualReturn)

}

func (this *QQuickRenderControl) callVirtualBase_TimerEvent(event *qt6.QTimerEvent) {
	defer runtime.KeepAlive(event)

	C.QQuickRenderControl_virtualbase_timerEvent(unsafe.Pointer(this.h), (*C.QTimerEvent)(event.UnsafePointer()))

}
func (this *QQuickRenderControl) OnTimerEvent(slot func(super func(event *qt6.QTimerEvent), event *qt6.QTimerEvent)) {
	ok := C.QQuickRenderControl_override_virtual_timerEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickRenderControl_timerEvent
func miqt_exec_callback_QQuickRenderControl_timerEvent(self *C.QQuickRenderControl, cb C.intptr_t, event *C.QTimerEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(event *qt6.QTimerEvent), event *qt6.QTimerEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQTimerEvent(unsafe.Pointer(event))

	gofunc((&QQuickRenderControl{h: self}).callVirtualBase_TimerEvent, slotval1)

}

func (this *QQuickRenderControl) callVirtualBase_ChildEvent(event *qt6.QChildEvent) {
	defer runtime.KeepAlive(event)

	C.QQuickRenderControl_virtualbase_childEvent(unsafe.Pointer(this.h), (*C.QChildEvent)(event.UnsafePointer()))

}
func (this *QQuickRenderControl) OnChildEvent(slot func(super func(event *qt6.QChildEvent), event *qt6.QChildEvent)) {
	ok := C.QQuickRenderControl_override_virtual_childEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickRenderControl_childEvent
func miqt_exec_callback_QQuickRenderControl_childEvent(self *C.QQuickRenderControl, cb C.intptr_t, event *C.QChildEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(event *qt6.QChildEvent), event *qt6.QChildEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQChildEvent(unsafe.Pointer(event))

	gofunc((&QQuickRenderControl{h: self}).callVirtualBase_ChildEvent, slotval1)

}

func (this *QQuickRenderControl) callVirtualBase_CustomEvent(event *qt6.QEvent) {
	defer runtime.KeepAlive(event)

	C.QQuickRenderControl_virtualbase_customEvent(unsafe.Pointer(this.h), (*C.QEvent)(event.UnsafePointer()))

}
func (this *QQuickRenderControl) OnCustomEvent(slot func(super func(event *qt6.QEvent), event *qt6.QEvent)) {
	ok := C.QQuickRenderControl_override_virtual_customEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickRenderControl_customEvent
func miqt_exec_callback_QQuickRenderControl_customEvent(self *C.QQuickRenderControl, cb C.intptr_t, event *C.QEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(event *qt6.QEvent), event *qt6.QEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQEvent(unsafe.Pointer(event))

	gofunc((&QQuickRenderControl{h: self}).callVirtualBase_CustomEvent, slotval1)

}

func (this *QQuickRenderControl) callVirtualBase_ConnectNotify(signal *qt6.QMetaMethod) {
	defer runtime.KeepAlive(signal)

	C.QQuickRenderControl_virtualbase_connectNotify(unsafe.Pointer(this.h), (*C.QMetaMethod)(signal.UnsafePointer()))

}
func (this *QQuickRenderControl) OnConnectNotify(slot func(super func(signal *qt6.QMetaMethod), signal *qt6.QMetaMethod)) {
	ok := C.QQuickRenderControl_override_virtual_connectNotify(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickRenderControl_connectNotify
func miqt_exec_callback_QQuickRenderControl_connectNotify(self *C.QQuickRenderControl, cb C.intptr_t, signal *C.QMetaMethod) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(signal *qt6.QMetaMethod), signal *qt6.QMetaMethod))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQMetaMethod(unsafe.Pointer(signal))

	gofunc((&QQuickRenderControl{h: self}).callVirtualBase_ConnectNotify, slotval1)

}

func (this *QQuickRenderControl) callVirtualBase_DisconnectNotify(signal *qt6.QMetaMethod) {
	defer runtime.KeepAlive(signal)

	C.QQuickRenderControl_virtualbase_disconnectNotify(unsafe.Pointer(this.h), (*C.QMetaMethod)(signal.UnsafePointer()))

}
func (this *QQuickRenderControl) OnDisconnectNotify(slot func(super func(signal *qt6.QMetaMethod), signal *qt6.QMetaMethod)) {
	ok := C.QQuickRenderControl_override_virtual_disconnectNotify(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickRenderControl_disconnectNotify
func miqt_exec_callback_QQuickRenderControl_disconnectNotify(self *C.QQuickRenderControl, cb C.intptr_t, signal *C.QMetaMethod) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(signal *qt6.QMetaMethod), signal *qt6.QMetaMethod))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQMetaMethod(unsafe.Pointer(signal))

	gofunc((&QQuickRenderControl{h: self}).callVirtualBase_DisconnectNotify, slotval1)

}

// Delete this object from C++ memory.
func (this *QQuickRenderControl) Delete() {
	C.QQuickRenderControl_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
// This is a QObject class, so this is unsupported: the bindings do not
// keep it alive during calls into C++, and its parent may delete it.
func (this *QQuickRenderControl) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QQuickRenderControl_delete((*C.QQuickRenderControl)(gc[0]))
	})
	this.miqtSetGC(gc)
}
