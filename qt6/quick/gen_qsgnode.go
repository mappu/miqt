package quick

/*

#include "gen_qsgnode.h"
#include <stdlib.h>

*/
import "C"

import (
	"github.com/mappu/miqt/qt6"
	"runtime"
	"runtime/cgo"
	"unsafe"
)

type QSGNode__NodeType int

const (
	QSGNode__BasicNodeType     QSGNode__NodeType = 0
	QSGNode__GeometryNodeType  QSGNode__NodeType = 1
	QSGNode__TransformNodeType QSGNode__NodeType = 2
	QSGNode__ClipNodeType      QSGNode__NodeType = 3
	QSGNode__OpacityNodeType   QSGNode__NodeType = 4
	QSGNode__RootNodeType      QSGNode__NodeType = 5
	QSGNode__RenderNodeType    QSGNode__NodeType = 6
)

type QSGNode__Flag int

const (
	QSGNode__OwnedByParent      QSGNode__Flag = 1
	QSGNode__UsePreprocess      QSGNode__Flag = 2
	QSGNode__OwnsGeometry       QSGNode__Flag = 65536
	QSGNode__OwnsMaterial       QSGNode__Flag = 131072
	QSGNode__OwnsOpaqueMaterial QSGNode__Flag = 262144
	QSGNode__IsVisitableNode    QSGNode__Flag = 16777216
)

type QSGNode__DirtyStateBit int

const (
	QSGNode__DirtySubtreeBlocked  QSGNode__DirtyStateBit = 128
	QSGNode__DirtyMatrix          QSGNode__DirtyStateBit = 256
	QSGNode__DirtyNodeAdded       QSGNode__DirtyStateBit = 1024
	QSGNode__DirtyNodeRemoved     QSGNode__DirtyStateBit = 2048
	QSGNode__DirtyGeometry        QSGNode__DirtyStateBit = 4096
	QSGNode__DirtyMaterial        QSGNode__DirtyStateBit = 8192
	QSGNode__DirtyOpacity         QSGNode__DirtyStateBit = 16384
	QSGNode__DirtyForceUpdate     QSGNode__DirtyStateBit = 32768
	QSGNode__DirtyUsePreprocess   QSGNode__DirtyStateBit = 2
	QSGNode__DirtyPropagationMask QSGNode__DirtyStateBit = 50432
)

type QSGNode struct {
	h  *C.QSGNode
	gc *[1]unsafe.Pointer
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QSGNode) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
}

func (this *QSGNode) cPointer() *C.QSGNode {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QSGNode) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQSGNode constructs the type using only CGO pointers.
func newQSGNode(h *C.QSGNode) *QSGNode {
	if h == nil {
		return nil
	}

	return &QSGNode{h: h}
}

// UnsafeNewQSGNode constructs the type using only unsafe pointers.
func UnsafeNewQSGNode(h unsafe.Pointer) *QSGNode {
	return newQSGNode((*C.QSGNode)(h))
}

// NewQSGNode constructs a new QSGNode object.
func NewQSGNode() *QSGNode {

	return newQSGNode(C.QSGNode_new())
}

func (this *QSGNode) Parent() *QSGNode {
	defer runtime.KeepAlive(this)
	return newQSGNode(C.QSGNode_parent(this.h))
}

func (this *QSGNode) RemoveChildNode(node *QSGNode) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(node)
	C.QSGNode_removeChildNode(this.h, node.cPointer())
}

func (this *QSGNode) RemoveAllChildNodes() {
	defer runtime.KeepAlive(this)
	C.QSGNode_removeAllChildNodes(this.h)
}

func (this *QSGNode) PrependChildNode(node *QSGNode) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(node)
	C.QSGNode_prependChildNode(this.h, node.cPointer())
}

func (this *QSGNode) AppendChildNode(node *QSGNode) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(node)
	C.QSGNode_appendChildNode(this.h, node.cPointer())
}

func (this *QSGNode) InsertChildNodeBefore(node *QSGNode, before *QSGNode) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(node)
	defer runtime.KeepAlive(before)
	C.QSGNode_insertChildNodeBefore(this.h, node.cPointer(), before.cPointer())
}

func (this *QSGNode) InsertChildNodeAfter(node *QSGNode, after *QSGNode) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(node)
	defer runtime.KeepAlive(after)
	C.QSGNode_insertChildNodeAfter(this.h, node.cPointer(), after.cPointer())
}

func (this *QSGNode) ReparentChildNodesTo(newParent *QSGNode) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(newParent)
	C.QSGNode_reparentChildNodesTo(this.h, newParent.cPointer())
}

func (this *QSGNode) ChildCount() int {
	defer runtime.KeepAlive(this)
	return (int)(C.QSGNode_childCount(this.h))
}

func (this *QSGNode) ChildAtIndex(i int) *QSGNode {
	defer runtime.KeepAlive(this)
	return newQSGNode(C.QSGNode_childAtIndex(this.h, (C.int)(i)))
}

func (this *QSGNode) FirstChild() *QSGNode {
	defer runtime.KeepAlive(this)
	return newQSGNode(C.QSGNode_firstChild(this.h))
}

func (this *QSGNode) LastChild() *QSGNode {
	defer runtime.KeepAlive(this)
	return newQSGNode(C.QSGNode_lastChild(this.h))
}

func (this *QSGNode) NextSibling() *QSGNode {
	defer runtime.KeepAlive(this)
	return newQSGNode(C.QSGNode_nextSibling(this.h))
}

func (this *QSGNode) PreviousSibling() *QSGNode {
	defer runtime.KeepAlive(this)
	return newQSGNode(C.QSGNode_previousSibling(this.h))
}

func (this *QSGNode) Type() QSGNode__NodeType {
	defer runtime.KeepAlive(this)
	return (QSGNode__NodeType)(C.QSGNode_type(this.h))
}

func (this *QSGNode) ClearDirty() {
	defer runtime.KeepAlive(this)
	C.QSGNode_clearDirty(this.h)
}

func (this *QSGNode) MarkDirty(bits QSGNode__DirtyStateBit) {
	defer runtime.KeepAlive(this)
	C.QSGNode_markDirty(this.h, (C.int)(bits))
}

func (this *QSGNode) DirtyState() QSGNode__DirtyStateBit {
	defer runtime.KeepAlive(this)
	return (QSGNode__DirtyStateBit)(C.QSGNode_dirtyState(this.h))
}

func (this *QSGNode) IsSubtreeBlocked() bool {
	defer runtime.KeepAlive(this)
	return (bool)(C.QSGNode_isSubtreeBlocked(this.h))
}

func (this *QSGNode) Flags() QSGNode__Flag {
	defer runtime.KeepAlive(this)
	return (QSGNode__Flag)(C.QSGNode_flags(this.h))
}

func (this *QSGNode) SetFlag(param1 QSGNode__Flag) {
	defer runtime.KeepAlive(this)
	C.QSGNode_setFlag(this.h, (C.int)(param1))
}

func (this *QSGNode) SetFlags(param1 QSGNode__Flag) {
	defer runtime.KeepAlive(this)
	C.QSGNode_setFlags(this.h, (C.int)(param1))
}

func (this *QSGNode) Preprocess() {
	defer runtime.KeepAlive(this)
	C.QSGNode_preprocess(this.h)
}

func (this *QSGNode) SetFlag2(param1 QSGNode__Flag, param2 bool) {
	defer runtime.KeepAlive(this)
	C.QSGNode_setFlag2(this.h, (C.int)(param1), (C.bool)(param2))
}

func (this *QSGNode) SetFlags2(param1 QSGNode__Flag, param2 bool) {
	defer runtime.KeepAlive(this)
	C.QSGNode_setFlags2(this.h, (C.int)(param1), (C.bool)(param2))
}

func (this *QSGNode) callVirtualBase_IsSubtreeBlocked() bool {
	defer runtime.KeepAlive(this)

	return (bool)(C.QSGNode_virtualbase_isSubtreeBlocked(unsafe.Pointer(this.h)))

}
func (this *QSGNode) OnIsSubtreeBlocked(slot func(super func() bool) bool) {
	ok := C.QSGNode_override_virtual_isSubtreeBlocked(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGNode_isSubtreeBlocked
func miqt_exec_callback_QSGNode_isSubtreeBlocked(self *C.QSGNode, cb C.intptr_t) C.bool {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func() bool) bool)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc((&QSGNode{h: self}).callVirtualBase_IsSubtreeBlocked)

	return (C.bool)(virtualReturn)

}

func (this *QSGNode) callVirtualBase_Preprocess() {
	defer runtime.KeepAlive(this)

	C.QSGNode_virtualbase_preprocess(unsafe.Pointer(this.h))

}
func (this *QSGNode) OnPreprocess(slot func(super func())) {
	ok := C.QSGNode_override_virtual_preprocess(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGNode_preprocess
func miqt_exec_callback_QSGNode_preprocess(self *C.QSGNode, cb C.intptr_t) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func()))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	gofunc((&QSGNode{h: self}).callVirtualBase_Preprocess)

}

// Delete this object from C++ memory.
func (this *QSGNode) Delete() {
	C.QSGNode_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
func (this *QSGNode) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QSGNode_delete((*C.QSGNode)(gc[0]))
	})
	this.miqtSetGC(gc)
}

type QSGBasicGeometryNode struct {
	h  *C.QSGBasicGeometryNode
	gc *[1]unsafe.Pointer
	*QSGNode
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QSGBasicGeometryNode) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
	this.QSGNode.miqtSetGC(gc)
}

func (this *QSGBasicGeometryNode) cPointer() *C.QSGBasicGeometryNode {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QSGBasicGeometryNode) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQSGBasicGeometryNode constructs the type using only CGO pointers.
func newQSGBasicGeometryNode(h *C.QSGBasicGeometryNode) *QSGBasicGeometryNode {
	if h == nil {
		return nil
	}
	var outptr_QSGNode *C.QSGNode = nil
	C.QSGBasicGeometryNode_virtbase(h, &outptr_QSGNode)

	return &QSGBasicGeometryNode{h: h,
		QSGNode: newQSGNode(outptr_QSGNode)}
}

// UnsafeNewQSGBasicGeometryNode constructs the type using only unsafe pointers.
func UnsafeNewQSGBasicGeometryNode(h unsafe.Pointer) *QSGBasicGeometryNode {
	return newQSGBasicGeometryNode((*C.QSGBasicGeometryNode)(h))
}

func (this *QSGBasicGeometryNode) SetGeometry(geometry *QSGGeometry) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(geometry)
	C.QSGBasicGeometryNode_setGeometry(this.h, geometry.cPointer())
}

func (this *QSGBasicGeometryNode) Geometry() *QSGGeometry {
	defer runtime.KeepAlive(this)
	return newQSGGeometry(C.QSGBasicGeometryNode_geometry(this.h))
}

func (this *QSGBasicGeometryNode) Geometry2() *QSGGeometry {
	defer runtime.KeepAlive(this)
	return newQSGGeometry(C.QSGBasicGeometryNode_geometry2(this.h))
}

func (this *QSGBasicGeometryNode) Matrix() *qt6.QMatrix4x4 {
	defer runtime.KeepAlive(this)
	return qt6.UnsafeNewQMatrix4x4(unsafe.Pointer(C.QSGBasicGeometryNode_matrix(this.h)))
}

func (this *QSGBasicGeometryNode) ClipList() *QSGClipNode {
	defer runtime.KeepAlive(this)
	return newQSGClipNode(C.QSGBasicGeometryNode_clipList(this.h))
}

func (this *QSGBasicGeometryNode) SetRendererMatrix(m *qt6.QMatrix4x4) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(m)
	C.QSGBasicGeometryNode_setRendererMatrix(this.h, (*C.QMatrix4x4)(m.UnsafePointer()))
}

func (this *QSGBasicGeometryNode) SetRendererClipList(c *QSGClipNode) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(c)
	C.QSGBasicGeometryNode_setRendererClipList(this.h, c.cPointer())
}

// Delete this object from C++ memory.
func (this *QSGBasicGeometryNode) Delete() {
	C.QSGBasicGeometryNode_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
func (this *QSGBasicGeometryNode) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QSGBasicGeometryNode_delete((*C.QSGBasicGeometryNode)(gc[0]))
	})
	this.miqtSetGC(gc)
}

type QSGGeometryNode struct {
	h  *C.QSGGeometryNode
	gc *[1]unsafe.Pointer
	*QSGBasicGeometryNode
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QSGGeometryNode) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
	this.QSGBasicGeometryNode.miqtSetGC(gc)
}

func (this *QSGGeometryNode) cPointer() *C.QSGGeometryNode {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QSGGeometryNode) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQSGGeometryNode constructs the type using only CGO pointers.
func newQSGGeometryNode(h *C.QSGGeometryNode) *QSGGeometryNode {
	if h == nil {
		return nil
	}
	var outptr_QSGBasicGeometryNode *C.QSGBasicGeometryNode = nil
	C.QSGGeometryNode_virtbase(h, &outptr_QSGBasicGeometryNode)

	return &QSGGeometryNode{h: h,
		QSGBasicGeometryNode: newQSGBasicGeometryNode(outptr_QSGBasicGeometryNode)}
}

// UnsafeNewQSGGeometryNode constructs the type using only unsafe pointers.
func UnsafeNewQSGGeometryNode(h unsafe.Pointer) *QSGGeometryNode {
	return newQSGGeometryNode((*C.QSGGeometryNode)(h))
}

// NewQSGGeometryNode constructs a new QSGGeometryNode object.
func NewQSGGeometryNode() *QSGGeometryNode {

	return newQSGGeometryNode(C.QSGGeometryNode_new())
}

func (this *QSGGeometryNode) SetMaterial(material *QSGMaterial) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(material)
	C.QSGGeometryNode_setMaterial(this.h, material.cPointer())
}

func (this *QSGGeometryNode) Material() *QSGMaterial {
	defer runtime.KeepAlive(this)
	return newQSGMaterial(C.QSGGeometryNode_material(this.h))
}

func (this *QSGGeometryNode) SetOpaqueMaterial(material *QSGMaterial) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(material)
	C.QSGGeometryNode_setOpaqueMaterial(this.h, material.cPointer())
}

func (this *QSGGeometryNode) OpaqueMaterial() *QSGMaterial {
	defer runtime.KeepAlive(this)
	return newQSGMaterial(C.QSGGeometryNode_opaqueMaterial(this.h))
}

func (this *QSGGeometryNode) ActiveMaterial() *QSGMaterial {
	defer runtime.KeepAlive(this)
	return newQSGMaterial(C.QSGGeometryNode_activeMaterial(this.h))
}

func (this *QSGGeometryNode) SetRenderOrder(order int) {
	defer runtime.KeepAlive(this)
	C.QSGGeometryNode_setRenderOrder(this.h, (C.int)(order))
}

func (this *QSGGeometryNode) RenderOrder() int {
	defer runtime.KeepAlive(this)
	return (int)(C.QSGGeometryNode_renderOrder(this.h))
}

func (this *QSGGeometryNode) SetInheritedOpacity(opacity float64) {
	defer runtime.KeepAlive(this)
	C.QSGGeometryNode_setInheritedOpacity(this.h, (C.double)(opacity))
}

func (this *QSGGeometryNode) InheritedOpacity() float64 {
	defer runtime.KeepAlive(this)
	return (float64)(C.QSGGeometryNode_inheritedOpacity(this.h))
}

func (this *QSGGeometryNode) callVirtualBase_IsSubtreeBlocked() bool {
	defer runtime.KeepAlive(this)

	return (bool)(C.QSGGeometryNode_virtualbase_isSubtreeBlocked(unsafe.Pointer(this.h)))

}
func (this *QSGGeometryNode) OnIsSubtreeBlocked(slot func(super func() bool) bool) {
	ok := C.QSGGeometryNode_override_virtual_isSubtreeBlocked(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGGeometryNode_isSubtreeBlocked
func miqt_exec_callback_QSGGeometryNode_isSubtreeBlocked(self *C.QSGGeometryNode, cb C.intptr_t) C.bool {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func() bool) bool)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc((&QSGGeometryNode{h: self}).callVirtualBase_IsSubtreeBlocked)

	return (C.bool)(virtualReturn)

}

func (this *QSGGeometryNode) callVirtualBase_Preprocess() {
	defer runtime.KeepAlive(this)

	C.QSGGeometryNode_virtualbase_preprocess(unsafe.Pointer(this.h))

}
func (this *QSGGeometryNode) OnPreprocess(slot func(super func())) {
	ok := C.QSGGeometryNode_override_virtual_preprocess(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGGeometryNode_preprocess
func miqt_exec_callback_QSGGeometryNode_preprocess(self *C.QSGGeometryNode, cb C.intptr_t) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func()))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	gofunc((&QSGGeometryNode{h: self}).callVirtualBase_Preprocess)

}

// Delete this object from C++ memory.
func (this *QSGGeometryNode) Delete() {
	C.QSGGeometryNode_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
func (this *QSGGeometryNode) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QSGGeometryNode_delete((*C.QSGGeometryNode)(gc[0]))
	})
	this.miqtSetGC(gc)
}

type QSGClipNode struct {
	h  *C.QSGClipNode
	gc *[1]unsafe.Pointer
	*QSGBasicGeometryNode
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QSGClipNode) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
	this.QSGBasicGeometryNode.miqtSetGC(gc)
}

func (this *QSGClipNode) cPointer() *C.QSGClipNode {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QSGClipNode) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQSGClipNode constructs the type using only CGO pointers.
func newQSGClipNode(h *C.QSGClipNode) *QSGClipNode {
	if h == nil {
		return nil
	}
	var outptr_QSGBasicGeometryNode *C.QSGBasicGeometryNode = nil
	C.QSGClipNode_virtbase(h, &outptr_QSGBasicGeometryNode)

	return &QSGClipNode{h: h,
		QSGBasicGeometryNode: newQSGBasicGeometryNode(outptr_QSGBasicGeometryNode)}
}

// UnsafeNewQSGClipNode constructs the type using only unsafe pointers.
func UnsafeNewQSGClipNode(h unsafe.Pointer) *QSGClipNode {
	return newQSGClipNode((*C.QSGClipNode)(h))
}

// NewQSGClipNode constructs a new QSGClipNode object.
func NewQSGClipNode() *QSGClipNode {

	return newQSGClipNode(C.QSGClipNode_new())
}

func (this *QSGClipNode) SetIsRectangular(rectHint bool) {
	defer runtime.KeepAlive(this)
	C.QSGClipNode_setIsRectangular(this.h, (C.bool)(rectHint))
}

func (this *QSGClipNode) IsRectangular() bool {
	defer runtime.KeepAlive(this)
	return (bool)(C.QSGClipNode_isRectangular(this.h))
}

func (this *QSGClipNode) SetClipRect(clipRect *qt6.QRectF) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(clipRect)
	C.QSGClipNode_setClipRect(this.h, (*C.QRectF)(clipRect.UnsafePointer()))
}

func (this *QSGClipNode) ClipRect() *qt6.QRectF {
	defer runtime.KeepAlive(this)
	_goptr := qt6.UnsafeNewQRectF(unsafe.Pointer(C.QSGClipNode_clipRect(this.h)))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QSGClipNode) callVirtualBase_IsSubtreeBlocked() bool {
	defer runtime.KeepAlive(this)

	return (bool)(C.QSGClipNode_virtualbase_isSubtreeBlocked(unsafe.Pointer(this.h)))

}
func (this *QSGClipNode) OnIsSubtreeBlocked(slot func(super func() bool) bool) {
	ok := C.QSGClipNode_override_virtual_isSubtreeBlocked(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGClipNode_isSubtreeBlocked
func miqt_exec_callback_QSGClipNode_isSubtreeBlocked(self *C.QSGClipNode, cb C.intptr_t) C.bool {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func() bool) bool)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc((&QSGClipNode{h: self}).callVirtualBase_IsSubtreeBlocked)

	return (C.bool)(virtualReturn)

}

func (this *QSGClipNode) callVirtualBase_Preprocess() {
	defer runtime.KeepAlive(this)

	C.QSGClipNode_virtualbase_preprocess(unsafe.Pointer(this.h))

}
func (this *QSGClipNode) OnPreprocess(slot func(super func())) {
	ok := C.QSGClipNode_override_virtual_preprocess(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGClipNode_preprocess
func miqt_exec_callback_QSGClipNode_preprocess(self *C.QSGClipNode, cb C.intptr_t) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func()))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	gofunc((&QSGClipNode{h: self}).callVirtualBase_Preprocess)

}

// Delete this object from C++ memory.
func (this *QSGClipNode) Delete() {
	C.QSGClipNode_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
func (this *QSGClipNode) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QSGClipNode_delete((*C.QSGClipNode)(gc[0]))
	})
	this.miqtSetGC(gc)
}

type QSGTransformNode struct {
	h  *C.QSGTransformNode
	gc *[1]unsafe.Pointer
	*QSGNode
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QSGTransformNode) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
	this.QSGNode.miqtSetGC(gc)
}

func (this *QSGTransformNode) cPointer() *C.QSGTransformNode {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QSGTransformNode) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQSGTransformNode constructs the type using only CGO pointers.
func newQSGTransformNode(h *C.QSGTransformNode) *QSGTransformNode {
	if h == nil {
		return nil
	}
	var outptr_QSGNode *C.QSGNode = nil
	C.QSGTransformNode_virtbase(h, &outptr_QSGNode)

	return &QSGTransformNode{h: h,
		QSGNode: newQSGNode(outptr_QSGNode)}
}

// UnsafeNewQSGTransformNode constructs the type using only unsafe pointers.
func UnsafeNewQSGTransformNode(h unsafe.Pointer) *QSGTransformNode {
	return newQSGTransformNode((*C.QSGTransformNode)(h))
}

// NewQSGTransformNode constructs a new QSGTransformNode object.
func NewQSGTransformNode() *QSGTransformNode {

	return newQSGTransformNode(C.QSGTransformNode_new())
}

func (this *QSGTransformNode) SetMatrix(matrix *qt6.QMatrix4x4) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(matrix)
	C.QSGTransformNode_setMatrix(this.h, (*C.QMatrix4x4)(matrix.UnsafePointer()))
}

func (this *QSGTransformNode) Matrix() *qt6.QMatrix4x4 {
	defer runtime.KeepAlive(this)
	return qt6.UnsafeNewQMatrix4x4(unsafe.Pointer(C.QSGTransformNode_matrix(this.h)))
}

func (this *QSGTransformNode) SetCombinedMatrix(matrix *qt6.QMatrix4x4) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(matrix)
	C.QSGTransformNode_setCombinedMatrix(this.h, (*C.QMatrix4x4)(matrix.UnsafePointer()))
}

func (this *QSGTransformNode) CombinedMatrix() *qt6.QMatrix4x4 {
	defer runtime.KeepAlive(this)
	return qt6.UnsafeNewQMatrix4x4(unsafe.Pointer(C.QSGTransformNode_combinedMatrix(this.h)))
}

func (this *QSGTransformNode) callVirtualBase_IsSubtreeBlocked() bool {
	defer runtime.KeepAlive(this)

	return (bool)(C.QSGTransformNode_virtualbase_isSubtreeBlocked(unsafe.Pointer(this.h)))

}
func (this *QSGTransformNode) OnIsSubtreeBlocked(slot func(super func() bool) bool) {
	ok := C.QSGTransformNode_override_virtual_isSubtreeBlocked(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGTransformNode_isSubtreeBlocked
func miqt_exec_callback_QSGTransformNode_isSubtreeBlocked(self *C.QSGTransformNode, cb C.intptr_t) C.bool {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func() bool) bool)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc((&QSGTransformNode{h: self}).callVirtualBase_IsSubtreeBlocked)

	return (C.bool)(virtualReturn)

}

func (this *QSGTransformNode) callVirtualBase_Preprocess() {
	defer runtime.KeepAlive(this)

	C.QSGTransformNode_virtualbase_preprocess(unsafe.Pointer(this.h))

}
func (this *QSGTransformNode) OnPreprocess(slot func(super func())) {
	ok := C.QSGTransformNode_override_virtual_preprocess(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGTransformNode_preprocess
func miqt_exec_callback_QSGTransformNode_preprocess(self *C.QSGTransformNode, cb C.intptr_t) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func()))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	gofunc((&QSGTransformNode{h: self}).callVirtualBase_Preprocess)

}

// Delete this object from C++ memory.
func (this *QSGTransformNode) Delete() {
	C.QSGTransformNode_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
func (this *QSGTransformNode) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QSGTransformNode_delete((*C.QSGTransformNode)(gc[0]))
	})
	this.miqtSetGC(gc)
}

type QSGRootNode struct {
	h  *C.QSGRootNode
	gc *[1]unsafe.Pointer
	*QSGNode
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QSGRootNode) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
	this.QSGNode.miqtSetGC(gc)
}

func (this *QSGRootNode) cPointer() *C.QSGRootNode {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QSGRootNode) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQSGRootNode constructs the type using only CGO pointers.
func newQSGRootNode(h *C.QSGRootNode) *QSGRootNode {
	if h == nil {
		return nil
	}
	var outptr_QSGNode *C.QSGNode = nil
	C.QSGRootNode_virtbase(h, &outptr_QSGNode)

	return &QSGRootNode{h: h,
		QSGNode: newQSGNode(outptr_QSGNode)}
}

// UnsafeNewQSGRootNode constructs the type using only unsafe pointers.
func UnsafeNewQSGRootNode(h unsafe.Pointer) *QSGRootNode {
	return newQSGRootNode((*C.QSGRootNode)(h))
}

// NewQSGRootNode constructs a new QSGRootNode object.
func NewQSGRootNode() *QSGRootNode {

	return newQSGRootNode(C.QSGRootNode_new())
}

func (this *QSGRootNode) callVirtualBase_IsSubtreeBlocked() bool {
	defer runtime.KeepAlive(this)

	return (bool)(C.QSGRootNode_virtualbase_isSubtreeBlocked(unsafe.Pointer(this.h)))

}
func (this *QSGRootNode) OnIsSubtreeBlocked(slot func(super func() bool) bool) {
	ok := C.QSGRootNode_override_virtual_isSubtreeBlocked(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGRootNode_isSubtreeBlocked
func miqt_exec_callback_QSGRootNode_isSubtreeBlocked(self *C.QSGRootNode, cb C.intptr_t) C.bool {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func() bool) bool)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc((&QSGRootNode{h: self}).callVirtualBase_IsSubtreeBlocked)

	return (C.bool)(virtualReturn)

}

func (this *QSGRootNode) callVirtualBase_Preprocess() {
	defer runtime.KeepAlive(this)

	C.QSGRootNode_virtualbase_preprocess(unsafe.Pointer(this.h))

}
func (this *QSGRootNode) OnPreprocess(slot func(super func())) {
	ok := C.QSGRootNode_override_virtual_preprocess(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGRootNode_preprocess
func miqt_exec_callback_QSGRootNode_preprocess(self *C.QSGRootNode, cb C.intptr_t) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func()))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	gofunc((&QSGRootNode{h: self}).callVirtualBase_Preprocess)

}

// Delete this object from C++ memory.
func (this *QSGRootNode) Delete() {
	C.QSGRootNode_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
func (this *QSGRootNode) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QSGRootNode_delete((*C.QSGRootNode)(gc[0]))
	})
	this.miqtSetGC(gc)
}

type QSGOpacityNode struct {
	h  *C.QSGOpacityNode
	gc *[1]unsafe.Pointer
	*QSGNode
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QSGOpacityNode) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
	this.QSGNode.miqtSetGC(gc)
}

func (this *QSGOpacityNode) cPointer() *C.QSGOpacityNode {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QSGOpacityNode) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQSGOpacityNode constructs the type using only CGO pointers.
func newQSGOpacityNode(h *C.QSGOpacityNode) *QSGOpacityNode {
	if h == nil {
		return nil
	}
	var outptr_QSGNode *C.QSGNode = nil
	C.QSGOpacityNode_virtbase(h, &outptr_QSGNode)

	return &QSGOpacityNode{h: h,
		QSGNode: newQSGNode(outptr_QSGNode)}
}

// UnsafeNewQSGOpacityNode constructs the type using only unsafe pointers.
func UnsafeNewQSGOpacityNode(h unsafe.Pointer) *QSGOpacityNode {
	return newQSGOpacityNode((*C.QSGOpacityNode)(h))
}

// NewQSGOpacityNode constructs a new QSGOpacityNode object.
func NewQSGOpacityNode() *QSGOpacityNode {

	return newQSGOpacityNode(C.QSGOpacityNode_new())
}

func (this *QSGOpacityNode) SetOpacity(opacity float64) {
	defer runtime.KeepAlive(this)
	C.QSGOpacityNode_setOpacity(this.h, (C.double)(opacity))
}

func (this *QSGOpacityNode) Opacity() float64 {
	defer runtime.KeepAlive(this)
	return (float64)(C.QSGOpacityNode_opacity(this.h))
}

func (this *QSGOpacityNode) SetCombinedOpacity(opacity float64) {
	defer runtime.KeepAlive(this)
	C.QSGOpacityNode_setCombinedOpacity(this.h, (C.double)(opacity))
}

func (this *QSGOpacityNode) CombinedOpacity() float64 {
	defer runtime.KeepAlive(this)
	return (float64)(C.QSGOpacityNode_combinedOpacity(this.h))
}

func (this *QSGOpacityNode) IsSubtreeBlocked() bool {
	defer runtime.KeepAlive(this)
	return (bool)(C.QSGOpacityNode_isSubtreeBlocked(this.h))
}

func (this *QSGOpacityNode) callVirtualBase_IsSubtreeBlocked() bool {
	defer runtime.KeepAlive(this)

	return (bool)(C.QSGOpacityNode_virtualbase_isSubtreeBlocked(unsafe.Pointer(this.h)))

}
func (this *QSGOpacityNode) OnIsSubtreeBlocked(slot func(super func() bool) bool) {
	ok := C.QSGOpacityNode_override_virtual_isSubtreeBlocked(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGOpacityNode_isSubtreeBlocked
func miqt_exec_callback_QSGOpacityNode_isSubtreeBlocked(self *C.QSGOpacityNode, cb C.intptr_t) C.bool {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func() bool) bool)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc((&QSGOpacityNode{h: self}).callVirtualBase_IsSubtreeBlocked)

	return (C.bool)(virtualReturn)

}

func (this *QSGOpacityNode) callVirtualBase_Preprocess() {
	defer runtime.KeepAlive(this)

	C.QSGOpacityNode_virtualbase_preprocess(unsafe.Pointer(this.h))

}
func (this *QSGOpacityNode) OnPreprocess(slot func(super func())) {
	ok := C.QSGOpacityNode_override_virtual_preprocess(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGOpacityNode_preprocess
func miqt_exec_callback_QSGOpacityNode_preprocess(self *C.QSGOpacityNode, cb C.intptr_t) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func()))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	gofunc((&QSGOpacityNode{h: self}).callVirtualBase_Preprocess)

}

// Delete this object from C++ memory.
func (this *QSGOpacityNode) Delete() {
	C.QSGOpacityNode_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
func (this *QSGOpacityNode) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QSGOpacityNode_delete((*C.QSGOpacityNode)(gc[0]))
	})
	this.miqtSetGC(gc)
}

type QSGNodeVisitor struct {
	h  *C.QSGNodeVisitor
	gc *[1]unsafe.Pointer
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QSGNodeVisitor) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
}

func (this *QSGNodeVisitor) cPointer() *C.QSGNodeVisitor {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QSGNodeVisitor) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQSGNodeVisitor constructs the type using only CGO pointers.
func newQSGNodeVisitor(h *C.QSGNodeVisitor) *QSGNodeVisitor {
	if h == nil {
		return nil
	}

	return &QSGNodeVisitor{h: h}
}

// UnsafeNewQSGNodeVisitor constructs the type using only unsafe pointers.
func UnsafeNewQSGNodeVisitor(h unsafe.Pointer) *QSGNodeVisitor {
	return newQSGNodeVisitor((*C.QSGNodeVisitor)(h))
}

// NewQSGNodeVisitor constructs a new QSGNodeVisitor object.
func NewQSGNodeVisitor() *QSGNodeVisitor {

	return newQSGNodeVisitor(C.QSGNodeVisitor_new())
}

func (this *QSGNodeVisitor) OperatorAssign(param1 *QSGNodeVisitor) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(param1)
	C.QSGNodeVisitor_operatorAssign(this.h, param1.cPointer())
}

func (this *QSGNodeVisitor) callVirtualBase_EnterTransformNode(param1 *QSGTransformNode) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(param1)

	C.QSGNodeVisitor_virtualbase_enterTransformNode(unsafe.Pointer(this.h), param1.cPointer())

}
func (this *QSGNodeVisitor) OnEnterTransformNode(slot func(super func(param1 *QSGTransformNode), param1 *QSGTransformNode)) {
	ok := C.QSGNodeVisitor_override_virtual_enterTransformNode(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGNodeVisitor_enterTransformNode
func miqt_exec_callback_QSGNodeVisitor_enterTransformNode(self *C.QSGNodeVisitor, cb C.intptr_t, param1 *C.QSGTransformNode) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *QSGTransformNode), param1 *QSGTransformNode))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := newQSGTransformNode(param1)

	gofunc((&QSGNodeVisitor{h: self}).callVirtualBase_EnterTransformNode, slotval1)

}

func (this *QSGNodeVisitor) callVirtualBase_LeaveTransformNode(param1 *QSGTransformNode) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(param1)

	C.QSGNodeVisitor_virtualbase_leaveTransformNode(unsafe.Pointer(this.h), param1.cPointer())

}
func (this *QSGNodeVisitor) OnLeaveTransformNode(slot func(super func(param1 *QSGTransformNode), param1 *QSGTransformNode)) {
	ok := C.QSGNodeVisitor_override_virtual_leaveTransformNode(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGNodeVisitor_leaveTransformNode
func miqt_exec_callback_QSGNodeVisitor_leaveTransformNode(self *C.QSGNodeVisitor, cb C.intptr_t, param1 *C.QSGTransformNode) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *QSGTransformNode), param1 *QSGTransformNode))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := newQSGTransformNode(param1)

	gofunc((&QSGNodeVisitor{h: self}).callVirtualBase_LeaveTransformNode, slotval1)

}

func (this *QSGNodeVisitor) callVirtualBase_EnterClipNode(param1 *QSGClipNode) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(param1)

	C.QSGNodeVisitor_virtualbase_enterClipNode(unsafe.Pointer(this.h), param1.cPointer())

}
func (this *QSGNodeVisitor) OnEnterClipNode(slot func(super func(param1 *QSGClipNode), param1 *QSGClipNode)) {
	ok := C.QSGNodeVisitor_override_virtual_enterClipNode(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGNodeVisitor_enterClipNode
func miqt_exec_callback_QSGNodeVisitor_enterClipNode(self *C.QSGNodeVisitor, cb C.intptr_t, param1 *C.QSGClipNode) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *QSGClipNode), param1 *QSGClipNode))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := newQSGClipNode(param1)

	gofunc((&QSGNodeVisitor{h: self}).callVirtualBase_EnterClipNode, slotval1)

}

func (this *QSGNodeVisitor) callVirtualBase_LeaveClipNode(param1 *QSGClipNode) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(param1)

	C.QSGNodeVisitor_virtualbase_leaveClipNode(unsafe.Pointer(this.h), param1.cPointer())

}
func (this *QSGNodeVisitor) OnLeaveClipNode(slot func(super func(param1 *QSGClipNode), param1 *QSGClipNode)) {
	ok := C.QSGNodeVisitor_override_virtual_leaveClipNode(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGNodeVisitor_leaveClipNode
func miqt_exec_callback_QSGNodeVisitor_leaveClipNode(self *C.QSGNodeVisitor, cb C.intptr_t, param1 *C.QSGClipNode) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *QSGClipNode), param1 *QSGClipNode))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := newQSGClipNode(param1)

	gofunc((&QSGNodeVisitor{h: self}).callVirtualBase_LeaveClipNode, slotval1)

}

func (this *QSGNodeVisitor) callVirtualBase_EnterGeometryNode(param1 *QSGGeometryNode) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(param1)

	C.QSGNodeVisitor_virtualbase_enterGeometryNode(unsafe.Pointer(this.h), param1.cPointer())

}
func (this *QSGNodeVisitor) OnEnterGeometryNode(slot func(super func(param1 *QSGGeometryNode), param1 *QSGGeometryNode)) {
	ok := C.QSGNodeVisitor_override_virtual_enterGeometryNode(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGNodeVisitor_enterGeometryNode
func miqt_exec_callback_QSGNodeVisitor_enterGeometryNode(self *C.QSGNodeVisitor, cb C.intptr_t, param1 *C.QSGGeometryNode) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *QSGGeometryNode), param1 *QSGGeometryNode))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := newQSGGeometryNode(param1)

	gofunc((&QSGNodeVisitor{h: self}).callVirtualBase_EnterGeometryNode, slotval1)

}

func (this *QSGNodeVisitor) callVirtualBase_LeaveGeometryNode(param1 *QSGGeometryNode) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(param1)

	C.QSGNodeVisitor_virtualbase_leaveGeometryNode(unsafe.Pointer(this.h), param1.cPointer())

}
func (this *QSGNodeVisitor) OnLeaveGeometryNode(slot func(super func(param1 *QSGGeometryNode), param1 *QSGGeometryNode)) {
	ok := C.QSGNodeVisitor_override_virtual_leaveGeometryNode(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGNodeVisitor_leaveGeometryNode
func miqt_exec_callback_QSGNodeVisitor_leaveGeometryNode(self *C.QSGNodeVisitor, cb C.intptr_t, param1 *C.QSGGeometryNode) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *QSGGeometryNode), param1 *QSGGeometryNode))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := newQSGGeometryNode(param1)

	gofunc((&QSGNodeVisitor{h: self}).callVirtualBase_LeaveGeometryNode, slotval1)

}

func (this *QSGNodeVisitor) callVirtualBase_EnterOpacityNode(param1 *QSGOpacityNode) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(param1)

	C.QSGNodeVisitor_virtualbase_enterOpacityNode(unsafe.Pointer(this.h), param1.cPointer())

}
func (this *QSGNodeVisitor) OnEnterOpacityNode(slot func(super func(param1 *QSGOpacityNode), param1 *QSGOpacityNode)) {
	ok := C.QSGNodeVisitor_override_virtual_enterOpacityNode(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGNodeVisitor_enterOpacityNode
func miqt_exec_callback_QSGNodeVisitor_enterOpacityNode(self *C.QSGNodeVisitor, cb C.intptr_t, param1 *C.QSGOpacityNode) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *QSGOpacityNode), param1 *QSGOpacityNode))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := newQSGOpacityNode(param1)

	gofunc((&QSGNodeVisitor{h: self}).callVirtualBase_EnterOpacityNode, slotval1)

}

func (this *QSGNodeVisitor) callVirtualBase_LeaveOpacityNode(param1 *QSGOpacityNode) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(param1)

	C.QSGNodeVisitor_virtualbase_leaveOpacityNode(unsafe.Pointer(this.h), param1.cPointer())

}
func (this *QSGNodeVisitor) OnLeaveOpacityNode(slot func(super func(param1 *QSGOpacityNode), param1 *QSGOpacityNode)) {
	ok := C.QSGNodeVisitor_override_virtual_leaveOpacityNode(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGNodeVisitor_leaveOpacityNode
func miqt_exec_callback_QSGNodeVisitor_leaveOpacityNode(self *C.QSGNodeVisitor, cb C.intptr_t, param1 *C.QSGOpacityNode) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *QSGOpacityNode), param1 *QSGOpacityNode))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := newQSGOpacityNode(param1)

	gofunc((&QSGNodeVisitor{h: self}).callVirtualBase_LeaveOpacityNode, slotval1)

}

func (this *QSGNodeVisitor) callVirtualBase_VisitNode(n *QSGNode) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(n)

	C.QSGNodeVisitor_virtualbase_visitNode(unsafe.Pointer(this.h), n.cPointer())

}
func (this *QSGNodeVisitor) OnVisitNode(slot func(super func(n *QSGNode), n *QSGNode)) {
	ok := C.QSGNodeVisitor_override_virtual_visitNode(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGNodeVisitor_visitNode
func miqt_exec_callback_QSGNodeVisitor_visitNode(self *C.QSGNodeVisitor, cb C.intptr_t, n *C.QSGNode) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(n *QSGNode), n *QSGNode))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := newQSGNode(n)

	gofunc((&QSGNodeVisitor{h: self}).callVirtualBase_VisitNode, slotval1)

}

func (this *QSGNodeVisitor) callVirtualBase_VisitChildren(n *QSGNode) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(n)

	C.QSGNodeVisitor_virtualbase_visitChildren(unsafe.Pointer(this.h), n.cPointer())

}
func (this *QSGNodeVisitor) OnVisitChildren(slot func(super func(n *QSGNode), n *QSGNode)) {
	ok := C.QSGNodeVisitor_override_virtual_visitChildren(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGNodeVisitor_visitChildren
func miqt_exec_callback_QSGNodeVisitor_visitChildren(self *C.QSGNodeVisitor, cb C.intptr_t, n *C.QSGNode) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(n *QSGNode), n *QSGNode))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := newQSGNode(n)

	gofunc((&QSGNodeVisitor{h: self}).callVirtualBase_VisitChildren, slotval1)

}

// Delete this object from C++ memory.
func (this *QSGNodeVisitor) Delete() {
	C.QSGNodeVisitor_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
func (this *QSGNodeVisitor) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QSGNodeVisitor_delete((*C.QSGNodeVisitor)(gc[0]))
	})
	this.miqtSetGC(gc)
}
