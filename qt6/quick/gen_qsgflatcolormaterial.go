package quick

/*

#include "gen_qsgflatcolormaterial.h"
#include <stdlib.h>

*/
import "C"

import (
	"github.com/mappu/miqt/qt6"
	"runtime"
	"runtime/cgo"
	"unsafe"
)

type QSGFlatColorMaterial struct {
	h  *C.QSGFlatColorMaterial
	gc *[1]unsafe.Pointer
	*QSGMaterial
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QSGFlatColorMaterial) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
	this.QSGMaterial.miqtSetGC(gc)
}

func (this *QSGFlatColorMaterial) cPointer() *C.QSGFlatColorMaterial {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QSGFlatColorMaterial) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQSGFlatColorMaterial constructs the type using only CGO pointers.
func newQSGFlatColorMaterial(h *C.QSGFlatColorMaterial) *QSGFlatColorMaterial {
	if h == nil {
		return nil
	}
	var outptr_QSGMaterial *C.QSGMaterial = nil
	C.QSGFlatColorMaterial_virtbase(h, &outptr_QSGMaterial)

	return &QSGFlatColorMaterial{h: h,
		QSGMaterial: newQSGMaterial(outptr_QSGMaterial)}
}

// UnsafeNewQSGFlatColorMaterial constructs the type using only unsafe pointers.
func UnsafeNewQSGFlatColorMaterial(h unsafe.Pointer) *QSGFlatColorMaterial {
	return newQSGFlatColorMaterial((*C.QSGFlatColorMaterial)(h))
}

// NewQSGFlatColorMaterial constructs a new QSGFlatColorMaterial object.
func NewQSGFlatColorMaterial() *QSGFlatColorMaterial {

	return newQSGFlatColorMaterial(C.QSGFlatColorMaterial_new())
}

func (this *QSGFlatColorMaterial) Type() *QSGMaterialType {
	defer runtime.KeepAlive(this)
	return newQSGMaterialType(C.QSGFlatColorMaterial_type(this.h))
}

func (this *QSGFlatColorMaterial) CreateShader(renderMode QSGRendererInterface__RenderMode) *QSGMaterialShader {
	defer runtime.KeepAlive(this)
	return newQSGMaterialShader(C.QSGFlatColorMaterial_createShader(this.h, (C.int)(renderMode)))
}

func (this *QSGFlatColorMaterial) SetColor(color *qt6.QColor) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(color)
	C.QSGFlatColorMaterial_setColor(this.h, (*C.QColor)(color.UnsafePointer()))
}

func (this *QSGFlatColorMaterial) Color() *qt6.QColor {
	defer runtime.KeepAlive(this)
	return qt6.UnsafeNewQColor(unsafe.Pointer(C.QSGFlatColorMaterial_color(this.h)))
}

func (this *QSGFlatColorMaterial) Compare(other *QSGMaterial) int {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(other)
	return (int)(C.QSGFlatColorMaterial_compare(this.h, other.cPointer()))
}

func (this *QSGFlatColorMaterial) callVirtualBase_Type() *QSGMaterialType {
	defer runtime.KeepAlive(this)

	return newQSGMaterialType(C.QSGFlatColorMaterial_virtualbase_type(unsafe.Pointer(this.h)))

}
func (this *QSGFlatColorMaterial) OnType(slot func(super func() *QSGMaterialType) *QSGMaterialType) {
	ok := C.QSGFlatColorMaterial_override_virtual_type(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGFlatColorMaterial_type
func miqt_exec_callback_QSGFlatColorMaterial_type(self *C.QSGFlatColorMaterial, cb C.intptr_t) *C.QSGMaterialType {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func() *QSGMaterialType) *QSGMaterialType)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc((&QSGFlatColorMaterial{h: self}).callVirtualBase_Type)
	defer runtime.KeepAlive(virtualReturn)

	return virtualReturn.cPointer()

}

func (this *QSGFlatColorMaterial) callVirtualBase_CreateShader(renderMode QSGRendererInterface__RenderMode) *QSGMaterialShader {
	defer runtime.KeepAlive(this)

	return newQSGMaterialShader(C.QSGFlatColorMaterial_virtualbase_createShader(unsafe.Pointer(this.h), (C.int)(renderMode)))

}
func (this *QSGFlatColorMaterial) OnCreateShader(slot func(super func(renderMode QSGRendererInterface__RenderMode) *QSGMaterialShader, renderMode QSGRendererInterface__RenderMode) *QSGMaterialShader) {
	ok := C.QSGFlatColorMaterial_override_virtual_createShader(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGFlatColorMaterial_createShader
func miqt_exec_callback_QSGFlatColorMaterial_createShader(self *C.QSGFlatColorMaterial, cb C.intptr_t, renderMode C.int) *C.QSGMaterialShader {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(renderMode QSGRendererInterface__RenderMode) *QSGMaterialShader, renderMode QSGRendererInterface__RenderMode) *QSGMaterialShader)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := (QSGRendererInterface__RenderMode)(renderMode)

	virtualReturn := gofunc((&QSGFlatColorMaterial{h: self}).callVirtualBase_CreateShader, slotval1)
	defer runtime.KeepAlive(virtualReturn)

	return virtualReturn.cPointer()

}

func (this *QSGFlatColorMaterial) callVirtualBase_Compare(other *QSGMaterial) int {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(other)

	return (int)(C.QSGFlatColorMaterial_virtualbase_compare(unsafe.Pointer(this.h), other.cPointer()))

}
func (this *QSGFlatColorMaterial) OnCompare(slot func(super func(other *QSGMaterial) int, other *QSGMaterial) int) {
	ok := C.QSGFlatColorMaterial_override_virtual_compare(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGFlatColorMaterial_compare
func miqt_exec_callback_QSGFlatColorMaterial_compare(self *C.QSGFlatColorMaterial, cb C.intptr_t, other *C.QSGMaterial) C.int {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(other *QSGMaterial) int, other *QSGMaterial) int)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := newQSGMaterial(other)

	virtualReturn := gofunc((&QSGFlatColorMaterial{h: self}).callVirtualBase_Compare, slotval1)

	return (C.int)(virtualReturn)

}

// Delete this object from C++ memory.
func (this *QSGFlatColorMaterial) Delete() {
	C.QSGFlatColorMaterial_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
func (this *QSGFlatColorMaterial) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QSGFlatColorMaterial_delete((*C.QSGFlatColorMaterial)(gc[0]))
	})
	this.miqtSetGC(gc)
}
