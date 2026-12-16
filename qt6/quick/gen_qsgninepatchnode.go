package quick

/*

#include "gen_qsgninepatchnode.h"
#include <stdlib.h>

*/
import "C"

import (
	"github.com/mappu/miqt/qt6"
	"runtime"
	"unsafe"
)

type QSGNinePatchNode struct {
	h  *C.QSGNinePatchNode
	gc *[1]unsafe.Pointer
	*QSGGeometryNode
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QSGNinePatchNode) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
	this.QSGGeometryNode.miqtSetGC(gc)
}

func (this *QSGNinePatchNode) cPointer() *C.QSGNinePatchNode {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QSGNinePatchNode) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQSGNinePatchNode constructs the type using only CGO pointers.
func newQSGNinePatchNode(h *C.QSGNinePatchNode) *QSGNinePatchNode {
	if h == nil {
		return nil
	}
	var outptr_QSGGeometryNode *C.QSGGeometryNode = nil
	C.QSGNinePatchNode_virtbase(h, &outptr_QSGGeometryNode)

	return &QSGNinePatchNode{h: h,
		QSGGeometryNode: newQSGGeometryNode(outptr_QSGGeometryNode)}
}

// UnsafeNewQSGNinePatchNode constructs the type using only unsafe pointers.
func UnsafeNewQSGNinePatchNode(h unsafe.Pointer) *QSGNinePatchNode {
	return newQSGNinePatchNode((*C.QSGNinePatchNode)(h))
}

func (this *QSGNinePatchNode) SetTexture(texture *QSGTexture) {
	defer runtime.KeepAlive(this)
	C.QSGNinePatchNode_setTexture(this.h, texture.cPointer())
}

func (this *QSGNinePatchNode) SetBounds(bounds *qt6.QRectF) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(bounds)
	C.QSGNinePatchNode_setBounds(this.h, (*C.QRectF)(bounds.UnsafePointer()))
}

func (this *QSGNinePatchNode) SetDevicePixelRatio(ratio float64) {
	defer runtime.KeepAlive(this)
	C.QSGNinePatchNode_setDevicePixelRatio(this.h, (C.double)(ratio))
}

func (this *QSGNinePatchNode) SetPadding(left float64, top float64, right float64, bottom float64) {
	defer runtime.KeepAlive(this)
	C.QSGNinePatchNode_setPadding(this.h, (C.double)(left), (C.double)(top), (C.double)(right), (C.double)(bottom))
}

func (this *QSGNinePatchNode) Update() {
	defer runtime.KeepAlive(this)
	C.QSGNinePatchNode_update(this.h)
}

func QSGNinePatchNode_RebuildGeometry(texture *QSGTexture, geometry *QSGGeometry, padding *qt6.QVector4D, bounds *qt6.QRectF, dpr float64) {
	defer runtime.KeepAlive(geometry)
	defer runtime.KeepAlive(padding)
	defer runtime.KeepAlive(bounds)
	C.QSGNinePatchNode_rebuildGeometry(texture.cPointer(), geometry.cPointer(), (*C.QVector4D)(padding.UnsafePointer()), (*C.QRectF)(bounds.UnsafePointer()), (C.double)(dpr))
}

// Delete this object from C++ memory.
func (this *QSGNinePatchNode) Delete() {
	C.QSGNinePatchNode_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
func (this *QSGNinePatchNode) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QSGNinePatchNode_delete((*C.QSGNinePatchNode)(gc[0]))
	})
	this.miqtSetGC(gc)
}
