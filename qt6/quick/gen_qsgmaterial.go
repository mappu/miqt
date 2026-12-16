package quick

/*

#include "gen_qsgmaterial.h"
#include <stdlib.h>

*/
import "C"

import (
	"runtime"
	"runtime/cgo"
	"unsafe"
)

type QSGMaterial__Flag int

const (
	QSGMaterial__Blending                          QSGMaterial__Flag = 1
	QSGMaterial__RequiresDeterminant               QSGMaterial__Flag = 2
	QSGMaterial__RequiresFullMatrixExceptTranslate QSGMaterial__Flag = 6
	QSGMaterial__RequiresFullMatrix                QSGMaterial__Flag = 14
	QSGMaterial__NoBatching                        QSGMaterial__Flag = 16
	QSGMaterial__CustomCompileStep                 QSGMaterial__Flag = 16
)

type QSGMaterial struct {
	h  *C.QSGMaterial
	gc *[1]unsafe.Pointer
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QSGMaterial) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
}

func (this *QSGMaterial) cPointer() *C.QSGMaterial {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QSGMaterial) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQSGMaterial constructs the type using only CGO pointers.
func newQSGMaterial(h *C.QSGMaterial) *QSGMaterial {
	if h == nil {
		return nil
	}

	return &QSGMaterial{h: h}
}

// UnsafeNewQSGMaterial constructs the type using only unsafe pointers.
func UnsafeNewQSGMaterial(h unsafe.Pointer) *QSGMaterial {
	return newQSGMaterial((*C.QSGMaterial)(h))
}

// NewQSGMaterial constructs a new QSGMaterial object.
func NewQSGMaterial() *QSGMaterial {

	return newQSGMaterial(C.QSGMaterial_new())
}

func (this *QSGMaterial) Type() *QSGMaterialType {
	defer runtime.KeepAlive(this)
	return newQSGMaterialType(C.QSGMaterial_type(this.h))
}

func (this *QSGMaterial) CreateShader(renderMode QSGRendererInterface__RenderMode) *QSGMaterialShader {
	defer runtime.KeepAlive(this)
	return newQSGMaterialShader(C.QSGMaterial_createShader(this.h, (C.int)(renderMode)))
}

func (this *QSGMaterial) Compare(other *QSGMaterial) int {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(other)
	return (int)(C.QSGMaterial_compare(this.h, other.cPointer()))
}

func (this *QSGMaterial) Flags() QSGMaterial__Flag {
	defer runtime.KeepAlive(this)
	return (QSGMaterial__Flag)(C.QSGMaterial_flags(this.h))
}

func (this *QSGMaterial) SetFlag(flags QSGMaterial__Flag) {
	defer runtime.KeepAlive(this)
	C.QSGMaterial_setFlag(this.h, (C.int)(flags))
}

func (this *QSGMaterial) SetFlag2(flags QSGMaterial__Flag, on bool) {
	defer runtime.KeepAlive(this)
	C.QSGMaterial_setFlag2(this.h, (C.int)(flags), (C.bool)(on))
}
func (this *QSGMaterial) OnType(slot func() *QSGMaterialType) {
	ok := C.QSGMaterial_override_virtual_type(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGMaterial_type
func miqt_exec_callback_QSGMaterial_type(self *C.QSGMaterial, cb C.intptr_t) *C.QSGMaterialType {
	gofunc, ok := cgo.Handle(cb).Value().(func() *QSGMaterialType)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc()
	defer runtime.KeepAlive(virtualReturn)

	return virtualReturn.cPointer()

}
func (this *QSGMaterial) OnCreateShader(slot func(renderMode QSGRendererInterface__RenderMode) *QSGMaterialShader) {
	ok := C.QSGMaterial_override_virtual_createShader(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGMaterial_createShader
func miqt_exec_callback_QSGMaterial_createShader(self *C.QSGMaterial, cb C.intptr_t, renderMode C.int) *C.QSGMaterialShader {
	gofunc, ok := cgo.Handle(cb).Value().(func(renderMode QSGRendererInterface__RenderMode) *QSGMaterialShader)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := (QSGRendererInterface__RenderMode)(renderMode)

	virtualReturn := gofunc(slotval1)
	defer runtime.KeepAlive(virtualReturn)

	return virtualReturn.cPointer()

}

func (this *QSGMaterial) callVirtualBase_Compare(other *QSGMaterial) int {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(other)

	return (int)(C.QSGMaterial_virtualbase_compare(unsafe.Pointer(this.h), other.cPointer()))

}
func (this *QSGMaterial) OnCompare(slot func(super func(other *QSGMaterial) int, other *QSGMaterial) int) {
	ok := C.QSGMaterial_override_virtual_compare(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGMaterial_compare
func miqt_exec_callback_QSGMaterial_compare(self *C.QSGMaterial, cb C.intptr_t, other *C.QSGMaterial) C.int {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(other *QSGMaterial) int, other *QSGMaterial) int)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := newQSGMaterial(other)

	virtualReturn := gofunc((&QSGMaterial{h: self}).callVirtualBase_Compare, slotval1)

	return (C.int)(virtualReturn)

}

// Delete this object from C++ memory.
func (this *QSGMaterial) Delete() {
	C.QSGMaterial_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
func (this *QSGMaterial) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QSGMaterial_delete((*C.QSGMaterial)(gc[0]))
	})
	this.miqtSetGC(gc)
}
