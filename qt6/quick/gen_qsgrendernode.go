package quick

/*

#include "gen_qsgrendernode.h"
#include <stdlib.h>

*/
import "C"

import (
	"github.com/mappu/miqt/qt6"
	"runtime"
	"runtime/cgo"
	"unsafe"
)

type QSGRenderNode__StateFlag int

const (
	QSGRenderNode__DepthState        QSGRenderNode__StateFlag = 1
	QSGRenderNode__StencilState      QSGRenderNode__StateFlag = 2
	QSGRenderNode__ScissorState      QSGRenderNode__StateFlag = 4
	QSGRenderNode__ColorState        QSGRenderNode__StateFlag = 8
	QSGRenderNode__BlendState        QSGRenderNode__StateFlag = 16
	QSGRenderNode__CullState         QSGRenderNode__StateFlag = 32
	QSGRenderNode__ViewportState     QSGRenderNode__StateFlag = 64
	QSGRenderNode__RenderTargetState QSGRenderNode__StateFlag = 128
)

type QSGRenderNode__RenderingFlag int

const (
	QSGRenderNode__BoundedRectRendering QSGRenderNode__RenderingFlag = 1
	QSGRenderNode__DepthAwareRendering  QSGRenderNode__RenderingFlag = 2
	QSGRenderNode__OpaqueRendering      QSGRenderNode__RenderingFlag = 4
	QSGRenderNode__NoExternalRendering  QSGRenderNode__RenderingFlag = 8
)

type QSGRenderNode struct {
	h  *C.QSGRenderNode
	gc *[1]unsafe.Pointer
	*QSGNode
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QSGRenderNode) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
	this.QSGNode.miqtSetGC(gc)
}

func (this *QSGRenderNode) cPointer() *C.QSGRenderNode {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QSGRenderNode) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQSGRenderNode constructs the type using only CGO pointers.
func newQSGRenderNode(h *C.QSGRenderNode) *QSGRenderNode {
	if h == nil {
		return nil
	}
	var outptr_QSGNode *C.QSGNode = nil
	C.QSGRenderNode_virtbase(h, &outptr_QSGNode)

	return &QSGRenderNode{h: h,
		QSGNode: newQSGNode(outptr_QSGNode)}
}

// UnsafeNewQSGRenderNode constructs the type using only unsafe pointers.
func UnsafeNewQSGRenderNode(h unsafe.Pointer) *QSGRenderNode {
	return newQSGRenderNode((*C.QSGRenderNode)(h))
}

// NewQSGRenderNode constructs a new QSGRenderNode object.
func NewQSGRenderNode() *QSGRenderNode {

	return newQSGRenderNode(C.QSGRenderNode_new())
}

func (this *QSGRenderNode) ChangedStates() QSGRenderNode__StateFlag {
	defer runtime.KeepAlive(this)
	return (QSGRenderNode__StateFlag)(C.QSGRenderNode_changedStates(this.h))
}

func (this *QSGRenderNode) Prepare() {
	defer runtime.KeepAlive(this)
	C.QSGRenderNode_prepare(this.h)
}

func (this *QSGRenderNode) Render(state *QSGRenderNode__RenderState) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(state)
	C.QSGRenderNode_render(this.h, state.cPointer())
}

func (this *QSGRenderNode) ReleaseResources() {
	defer runtime.KeepAlive(this)
	C.QSGRenderNode_releaseResources(this.h)
}

func (this *QSGRenderNode) Flags() QSGRenderNode__RenderingFlag {
	defer runtime.KeepAlive(this)
	return (QSGRenderNode__RenderingFlag)(C.QSGRenderNode_flags(this.h))
}

func (this *QSGRenderNode) Rect() *qt6.QRectF {
	defer runtime.KeepAlive(this)
	_goptr := qt6.UnsafeNewQRectF(unsafe.Pointer(C.QSGRenderNode_rect(this.h)))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QSGRenderNode) Matrix() *qt6.QMatrix4x4 {
	defer runtime.KeepAlive(this)
	return qt6.UnsafeNewQMatrix4x4(unsafe.Pointer(C.QSGRenderNode_matrix(this.h)))
}

func (this *QSGRenderNode) ClipList() *QSGClipNode {
	defer runtime.KeepAlive(this)
	return newQSGClipNode(C.QSGRenderNode_clipList(this.h))
}

func (this *QSGRenderNode) InheritedOpacity() float64 {
	defer runtime.KeepAlive(this)
	return (float64)(C.QSGRenderNode_inheritedOpacity(this.h))
}

func (this *QSGRenderNode) callVirtualBase_ChangedStates() QSGRenderNode__StateFlag {
	defer runtime.KeepAlive(this)

	return (QSGRenderNode__StateFlag)(C.QSGRenderNode_virtualbase_changedStates(unsafe.Pointer(this.h)))

}
func (this *QSGRenderNode) OnChangedStates(slot func(super func() QSGRenderNode__StateFlag) QSGRenderNode__StateFlag) {
	ok := C.QSGRenderNode_override_virtual_changedStates(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGRenderNode_changedStates
func miqt_exec_callback_QSGRenderNode_changedStates(self *C.QSGRenderNode, cb C.intptr_t) C.int {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func() QSGRenderNode__StateFlag) QSGRenderNode__StateFlag)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc((&QSGRenderNode{h: self}).callVirtualBase_ChangedStates)

	return (C.int)(virtualReturn)

}

func (this *QSGRenderNode) callVirtualBase_Prepare() {
	defer runtime.KeepAlive(this)

	C.QSGRenderNode_virtualbase_prepare(unsafe.Pointer(this.h))

}
func (this *QSGRenderNode) OnPrepare(slot func(super func())) {
	ok := C.QSGRenderNode_override_virtual_prepare(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGRenderNode_prepare
func miqt_exec_callback_QSGRenderNode_prepare(self *C.QSGRenderNode, cb C.intptr_t) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func()))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	gofunc((&QSGRenderNode{h: self}).callVirtualBase_Prepare)

}
func (this *QSGRenderNode) OnRender(slot func(state *QSGRenderNode__RenderState)) {
	ok := C.QSGRenderNode_override_virtual_render(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGRenderNode_render
func miqt_exec_callback_QSGRenderNode_render(self *C.QSGRenderNode, cb C.intptr_t, state *C.QSGRenderNode__RenderState) {
	gofunc, ok := cgo.Handle(cb).Value().(func(state *QSGRenderNode__RenderState))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := newQSGRenderNode__RenderState(state)

	gofunc(slotval1)

}

func (this *QSGRenderNode) callVirtualBase_ReleaseResources() {
	defer runtime.KeepAlive(this)

	C.QSGRenderNode_virtualbase_releaseResources(unsafe.Pointer(this.h))

}
func (this *QSGRenderNode) OnReleaseResources(slot func(super func())) {
	ok := C.QSGRenderNode_override_virtual_releaseResources(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGRenderNode_releaseResources
func miqt_exec_callback_QSGRenderNode_releaseResources(self *C.QSGRenderNode, cb C.intptr_t) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func()))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	gofunc((&QSGRenderNode{h: self}).callVirtualBase_ReleaseResources)

}

func (this *QSGRenderNode) callVirtualBase_Flags() QSGRenderNode__RenderingFlag {
	defer runtime.KeepAlive(this)

	return (QSGRenderNode__RenderingFlag)(C.QSGRenderNode_virtualbase_flags(unsafe.Pointer(this.h)))

}
func (this *QSGRenderNode) OnFlags(slot func(super func() QSGRenderNode__RenderingFlag) QSGRenderNode__RenderingFlag) {
	ok := C.QSGRenderNode_override_virtual_flags(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGRenderNode_flags
func miqt_exec_callback_QSGRenderNode_flags(self *C.QSGRenderNode, cb C.intptr_t) C.int {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func() QSGRenderNode__RenderingFlag) QSGRenderNode__RenderingFlag)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc((&QSGRenderNode{h: self}).callVirtualBase_Flags)

	return (C.int)(virtualReturn)

}

func (this *QSGRenderNode) callVirtualBase_Rect() *qt6.QRectF {
	defer runtime.KeepAlive(this)

	_goptr := qt6.UnsafeNewQRectF(unsafe.Pointer(C.QSGRenderNode_virtualbase_rect(unsafe.Pointer(this.h))))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr

}
func (this *QSGRenderNode) OnRect(slot func(super func() *qt6.QRectF) *qt6.QRectF) {
	ok := C.QSGRenderNode_override_virtual_rect(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGRenderNode_rect
func miqt_exec_callback_QSGRenderNode_rect(self *C.QSGRenderNode, cb C.intptr_t) *C.QRectF {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func() *qt6.QRectF) *qt6.QRectF)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc((&QSGRenderNode{h: self}).callVirtualBase_Rect)
	defer runtime.KeepAlive(virtualReturn)

	return C.QSGRenderNode_virtualreturncopy_QRectF((*C.QRectF)(virtualReturn.UnsafePointer()))

}

func (this *QSGRenderNode) callVirtualBase_IsSubtreeBlocked() bool {
	defer runtime.KeepAlive(this)

	return (bool)(C.QSGRenderNode_virtualbase_isSubtreeBlocked(unsafe.Pointer(this.h)))

}
func (this *QSGRenderNode) OnIsSubtreeBlocked(slot func(super func() bool) bool) {
	ok := C.QSGRenderNode_override_virtual_isSubtreeBlocked(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGRenderNode_isSubtreeBlocked
func miqt_exec_callback_QSGRenderNode_isSubtreeBlocked(self *C.QSGRenderNode, cb C.intptr_t) C.bool {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func() bool) bool)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc((&QSGRenderNode{h: self}).callVirtualBase_IsSubtreeBlocked)

	return (C.bool)(virtualReturn)

}

func (this *QSGRenderNode) callVirtualBase_Preprocess() {
	defer runtime.KeepAlive(this)

	C.QSGRenderNode_virtualbase_preprocess(unsafe.Pointer(this.h))

}
func (this *QSGRenderNode) OnPreprocess(slot func(super func())) {
	ok := C.QSGRenderNode_override_virtual_preprocess(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGRenderNode_preprocess
func miqt_exec_callback_QSGRenderNode_preprocess(self *C.QSGRenderNode, cb C.intptr_t) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func()))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	gofunc((&QSGRenderNode{h: self}).callVirtualBase_Preprocess)

}

// Delete this object from C++ memory.
func (this *QSGRenderNode) Delete() {
	C.QSGRenderNode_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
func (this *QSGRenderNode) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QSGRenderNode_delete((*C.QSGRenderNode)(gc[0]))
	})
	this.miqtSetGC(gc)
}

type QSGRenderNode__RenderState struct {
	h  *C.QSGRenderNode__RenderState
	gc *[1]unsafe.Pointer
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QSGRenderNode__RenderState) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
}

func (this *QSGRenderNode__RenderState) cPointer() *C.QSGRenderNode__RenderState {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QSGRenderNode__RenderState) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQSGRenderNode__RenderState constructs the type using only CGO pointers.
func newQSGRenderNode__RenderState(h *C.QSGRenderNode__RenderState) *QSGRenderNode__RenderState {
	if h == nil {
		return nil
	}

	return &QSGRenderNode__RenderState{h: h}
}

// UnsafeNewQSGRenderNode__RenderState constructs the type using only unsafe pointers.
func UnsafeNewQSGRenderNode__RenderState(h unsafe.Pointer) *QSGRenderNode__RenderState {
	return newQSGRenderNode__RenderState((*C.QSGRenderNode__RenderState)(h))
}

func (this *QSGRenderNode__RenderState) ProjectionMatrix() *qt6.QMatrix4x4 {
	defer runtime.KeepAlive(this)
	return qt6.UnsafeNewQMatrix4x4(unsafe.Pointer(C.QSGRenderNode__RenderState_projectionMatrix(this.h)))
}

func (this *QSGRenderNode__RenderState) ScissorRect() *qt6.QRect {
	defer runtime.KeepAlive(this)
	_goptr := qt6.UnsafeNewQRect(unsafe.Pointer(C.QSGRenderNode__RenderState_scissorRect(this.h)))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QSGRenderNode__RenderState) ScissorEnabled() bool {
	defer runtime.KeepAlive(this)
	return (bool)(C.QSGRenderNode__RenderState_scissorEnabled(this.h))
}

func (this *QSGRenderNode__RenderState) StencilValue() int {
	defer runtime.KeepAlive(this)
	return (int)(C.QSGRenderNode__RenderState_stencilValue(this.h))
}

func (this *QSGRenderNode__RenderState) StencilEnabled() bool {
	defer runtime.KeepAlive(this)
	return (bool)(C.QSGRenderNode__RenderState_stencilEnabled(this.h))
}

func (this *QSGRenderNode__RenderState) ClipRegion() *qt6.QRegion {
	defer runtime.KeepAlive(this)
	return qt6.UnsafeNewQRegion(unsafe.Pointer(C.QSGRenderNode__RenderState_clipRegion(this.h)))
}

func (this *QSGRenderNode__RenderState) Get(state string) unsafe.Pointer {
	defer runtime.KeepAlive(this)
	state_Cstring := C.CString(state)
	defer C.free(unsafe.Pointer(state_Cstring))
	return (unsafe.Pointer)(C.QSGRenderNode__RenderState_get(this.h, state_Cstring))
}

func (this *QSGRenderNode__RenderState) OperatorAssign(param1 *QSGRenderNode__RenderState) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(param1)
	C.QSGRenderNode__RenderState_operatorAssign(this.h, param1.cPointer())
}

// Delete this object from C++ memory.
func (this *QSGRenderNode__RenderState) Delete() {
	C.QSGRenderNode__RenderState_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
func (this *QSGRenderNode__RenderState) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QSGRenderNode__RenderState_delete((*C.QSGRenderNode__RenderState)(gc[0]))
	})
	this.miqtSetGC(gc)
}
