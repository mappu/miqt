package quick

/*

#include "gen_qsgmaterialtype.h"
#include <stdlib.h>

*/
import "C"

import (
	"runtime"
	"unsafe"
)

type QSGMaterialType struct {
	h  *C.QSGMaterialType
	gc *[1]unsafe.Pointer
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QSGMaterialType) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
}

func (this *QSGMaterialType) cPointer() *C.QSGMaterialType {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QSGMaterialType) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQSGMaterialType constructs the type using only CGO pointers.
func newQSGMaterialType(h *C.QSGMaterialType) *QSGMaterialType {
	if h == nil {
		return nil
	}

	return &QSGMaterialType{h: h}
}

// UnsafeNewQSGMaterialType constructs the type using only unsafe pointers.
func UnsafeNewQSGMaterialType(h unsafe.Pointer) *QSGMaterialType {
	return newQSGMaterialType((*C.QSGMaterialType)(h))
}

// Delete this object from C++ memory.
func (this *QSGMaterialType) Delete() {
	C.QSGMaterialType_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
func (this *QSGMaterialType) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QSGMaterialType_delete((*C.QSGMaterialType)(gc[0]))
	})
	this.miqtSetGC(gc)
}
