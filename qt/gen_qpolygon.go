package qt

/*

#include "gen_qpolygon.h"
#include <stdlib.h>

*/
import "C"

import (
	"runtime"
	"unsafe"
)

type QPolygon struct {
	h  *C.QPolygon
	gc *[1]unsafe.Pointer
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QPolygon) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
}

func (this *QPolygon) cPointer() *C.QPolygon {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QPolygon) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQPolygon constructs the type using only CGO pointers.
func newQPolygon(h *C.QPolygon) *QPolygon {
	if h == nil {
		return nil
	}

	return &QPolygon{h: h}
}

// UnsafeNewQPolygon constructs the type using only unsafe pointers.
func UnsafeNewQPolygon(h unsafe.Pointer) *QPolygon {
	return newQPolygon((*C.QPolygon)(h))
}

// NewQPolygon constructs a new QPolygon object.
func NewQPolygon() *QPolygon {

	return newQPolygon(C.QPolygon_new())
}

// NewQPolygon2 constructs a new QPolygon object.
func NewQPolygon2(size int) *QPolygon {

	return newQPolygon(C.QPolygon_new2((C.int)(size)))
}

// NewQPolygon3 constructs a new QPolygon object.
func NewQPolygon3(v []QPoint) *QPolygon {
	defer runtime.KeepAlive(v)
	v_CArray_ptr := (**C.QPoint)(C.malloc(C.size_t(8 * len(v))))
	defer C.free(unsafe.Pointer(v_CArray_ptr))
	v_CArray := unsafe.Slice(v_CArray_ptr, len(v))
	for i := range v {
		v_CArray[i] = v[i].cPointer()
	}
	v_ma := C.struct_miqt_array{len: C.size_t(len(v)), data: unsafe.Pointer(v_CArray_ptr)}

	return newQPolygon(C.QPolygon_new3(v_ma))
}

// NewQPolygon4 constructs a new QPolygon object.
func NewQPolygon4(r *QRect) *QPolygon {
	defer runtime.KeepAlive(r)

	return newQPolygon(C.QPolygon_new4(r.cPointer()))
}

// NewQPolygon5 constructs a new QPolygon object.
func NewQPolygon5(nPoints int, points *int) *QPolygon {

	return newQPolygon(C.QPolygon_new5((C.int)(nPoints), (*C.int)(unsafe.Pointer(points))))
}

// NewQPolygon6 constructs a new QPolygon object.
func NewQPolygon6(other *QPolygon) *QPolygon {
	defer runtime.KeepAlive(other)

	return newQPolygon(C.QPolygon_new6(other.cPointer()))
}

// NewQPolygon7 constructs a new QPolygon object.
func NewQPolygon7(r *QRect, closed bool) *QPolygon {
	defer runtime.KeepAlive(r)

	return newQPolygon(C.QPolygon_new7(r.cPointer(), (C.bool)(closed)))
}

func (this *QPolygon) OperatorAssign(other *QPolygon) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(other)
	C.QPolygon_operatorAssign(this.h, other.cPointer())
}

func (this *QPolygon) Swap(other *QPolygon) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(other)
	C.QPolygon_swap(this.h, other.cPointer())
}

func (this *QPolygon) ToQVariant() *QVariant {
	defer runtime.KeepAlive(this)
	_goptr := newQVariant(C.QPolygon_ToQVariant(this.h))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QPolygon) Translate(dx int, dy int) {
	defer runtime.KeepAlive(this)
	C.QPolygon_translate(this.h, (C.int)(dx), (C.int)(dy))
}

func (this *QPolygon) TranslateWithOffset(offset *QPoint) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(offset)
	C.QPolygon_translateWithOffset(this.h, offset.cPointer())
}

func (this *QPolygon) Translated(dx int, dy int) *QPolygon {
	defer runtime.KeepAlive(this)
	_goptr := newQPolygon(C.QPolygon_translated(this.h, (C.int)(dx), (C.int)(dy)))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QPolygon) TranslatedWithOffset(offset *QPoint) *QPolygon {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(offset)
	_goptr := newQPolygon(C.QPolygon_translatedWithOffset(this.h, offset.cPointer()))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QPolygon) BoundingRect() *QRect {
	defer runtime.KeepAlive(this)
	_goptr := newQRect(C.QPolygon_boundingRect(this.h))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QPolygon) Point(i int, x *int, y *int) {
	defer runtime.KeepAlive(this)
	C.QPolygon_point(this.h, (C.int)(i), (*C.int)(unsafe.Pointer(x)), (*C.int)(unsafe.Pointer(y)))
}

func (this *QPolygon) PointWithInt(i int) *QPoint {
	defer runtime.KeepAlive(this)
	_goptr := newQPoint(C.QPolygon_pointWithInt(this.h, (C.int)(i)))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QPolygon) SetPoint(index int, x int, y int) {
	defer runtime.KeepAlive(this)
	C.QPolygon_setPoint(this.h, (C.int)(index), (C.int)(x), (C.int)(y))
}

func (this *QPolygon) SetPoint2(index int, p *QPoint) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(p)
	C.QPolygon_setPoint2(this.h, (C.int)(index), p.cPointer())
}

func (this *QPolygon) SetPoints(nPoints int, points *int) {
	defer runtime.KeepAlive(this)
	C.QPolygon_setPoints(this.h, (C.int)(nPoints), (*C.int)(unsafe.Pointer(points)))
}

func (this *QPolygon) PutPoints(index int, nPoints int, points *int) {
	defer runtime.KeepAlive(this)
	C.QPolygon_putPoints(this.h, (C.int)(index), (C.int)(nPoints), (*C.int)(unsafe.Pointer(points)))
}

func (this *QPolygon) PutPoints2(index int, nPoints int, from *QPolygon) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(from)
	C.QPolygon_putPoints2(this.h, (C.int)(index), (C.int)(nPoints), from.cPointer())
}

func (this *QPolygon) ContainsPoint(pt *QPoint, fillRule FillRule) bool {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(pt)
	return (bool)(C.QPolygon_containsPoint(this.h, pt.cPointer(), (C.int)(fillRule)))
}

func (this *QPolygon) United(r *QPolygon) *QPolygon {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(r)
	_goptr := newQPolygon(C.QPolygon_united(this.h, r.cPointer()))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QPolygon) Intersected(r *QPolygon) *QPolygon {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(r)
	_goptr := newQPolygon(C.QPolygon_intersected(this.h, r.cPointer()))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QPolygon) Subtracted(r *QPolygon) *QPolygon {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(r)
	_goptr := newQPolygon(C.QPolygon_subtracted(this.h, r.cPointer()))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QPolygon) Intersects(r *QPolygon) bool {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(r)
	return (bool)(C.QPolygon_intersects(this.h, r.cPointer()))
}

func (this *QPolygon) PutPoints3(index int, nPoints int, from *QPolygon, fromIndex int) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(from)
	C.QPolygon_putPoints3(this.h, (C.int)(index), (C.int)(nPoints), from.cPointer(), (C.int)(fromIndex))
}

// Delete this object from C++ memory.
func (this *QPolygon) Delete() {
	C.QPolygon_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
func (this *QPolygon) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QPolygon_delete((*C.QPolygon)(gc[0]))
	})
	this.miqtSetGC(gc)
}

type QPolygonF struct {
	h  *C.QPolygonF
	gc *[1]unsafe.Pointer
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QPolygonF) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
}

func (this *QPolygonF) cPointer() *C.QPolygonF {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QPolygonF) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQPolygonF constructs the type using only CGO pointers.
func newQPolygonF(h *C.QPolygonF) *QPolygonF {
	if h == nil {
		return nil
	}

	return &QPolygonF{h: h}
}

// UnsafeNewQPolygonF constructs the type using only unsafe pointers.
func UnsafeNewQPolygonF(h unsafe.Pointer) *QPolygonF {
	return newQPolygonF((*C.QPolygonF)(h))
}

// NewQPolygonF constructs a new QPolygonF object.
func NewQPolygonF() *QPolygonF {

	return newQPolygonF(C.QPolygonF_new())
}

// NewQPolygonF2 constructs a new QPolygonF object.
func NewQPolygonF2(size int) *QPolygonF {

	return newQPolygonF(C.QPolygonF_new2((C.int)(size)))
}

// NewQPolygonF3 constructs a new QPolygonF object.
func NewQPolygonF3(v []QPointF) *QPolygonF {
	defer runtime.KeepAlive(v)
	v_CArray_ptr := (**C.QPointF)(C.malloc(C.size_t(8 * len(v))))
	defer C.free(unsafe.Pointer(v_CArray_ptr))
	v_CArray := unsafe.Slice(v_CArray_ptr, len(v))
	for i := range v {
		v_CArray[i] = v[i].cPointer()
	}
	v_ma := C.struct_miqt_array{len: C.size_t(len(v)), data: unsafe.Pointer(v_CArray_ptr)}

	return newQPolygonF(C.QPolygonF_new3(v_ma))
}

// NewQPolygonF4 constructs a new QPolygonF object.
func NewQPolygonF4(r *QRectF) *QPolygonF {
	defer runtime.KeepAlive(r)

	return newQPolygonF(C.QPolygonF_new4(r.cPointer()))
}

// NewQPolygonF5 constructs a new QPolygonF object.
func NewQPolygonF5(a *QPolygon) *QPolygonF {
	defer runtime.KeepAlive(a)

	return newQPolygonF(C.QPolygonF_new5(a.cPointer()))
}

// NewQPolygonF6 constructs a new QPolygonF object.
func NewQPolygonF6(a *QPolygonF) *QPolygonF {
	defer runtime.KeepAlive(a)

	return newQPolygonF(C.QPolygonF_new6(a.cPointer()))
}

func (this *QPolygonF) OperatorAssign(other *QPolygonF) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(other)
	C.QPolygonF_operatorAssign(this.h, other.cPointer())
}

func (this *QPolygonF) Swap(other *QPolygonF) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(other)
	C.QPolygonF_swap(this.h, other.cPointer())
}

func (this *QPolygonF) ToQVariant() *QVariant {
	defer runtime.KeepAlive(this)
	_goptr := newQVariant(C.QPolygonF_ToQVariant(this.h))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QPolygonF) Translate(dx float64, dy float64) {
	defer runtime.KeepAlive(this)
	C.QPolygonF_translate(this.h, (C.double)(dx), (C.double)(dy))
}

func (this *QPolygonF) TranslateWithOffset(offset *QPointF) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(offset)
	C.QPolygonF_translateWithOffset(this.h, offset.cPointer())
}

func (this *QPolygonF) Translated(dx float64, dy float64) *QPolygonF {
	defer runtime.KeepAlive(this)
	_goptr := newQPolygonF(C.QPolygonF_translated(this.h, (C.double)(dx), (C.double)(dy)))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QPolygonF) TranslatedWithOffset(offset *QPointF) *QPolygonF {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(offset)
	_goptr := newQPolygonF(C.QPolygonF_translatedWithOffset(this.h, offset.cPointer()))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QPolygonF) ToPolygon() *QPolygon {
	defer runtime.KeepAlive(this)
	_goptr := newQPolygon(C.QPolygonF_toPolygon(this.h))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QPolygonF) IsClosed() bool {
	defer runtime.KeepAlive(this)
	return (bool)(C.QPolygonF_isClosed(this.h))
}

func (this *QPolygonF) BoundingRect() *QRectF {
	defer runtime.KeepAlive(this)
	_goptr := newQRectF(C.QPolygonF_boundingRect(this.h))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QPolygonF) ContainsPoint(pt *QPointF, fillRule FillRule) bool {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(pt)
	return (bool)(C.QPolygonF_containsPoint(this.h, pt.cPointer(), (C.int)(fillRule)))
}

func (this *QPolygonF) United(r *QPolygonF) *QPolygonF {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(r)
	_goptr := newQPolygonF(C.QPolygonF_united(this.h, r.cPointer()))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QPolygonF) Intersected(r *QPolygonF) *QPolygonF {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(r)
	_goptr := newQPolygonF(C.QPolygonF_intersected(this.h, r.cPointer()))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QPolygonF) Subtracted(r *QPolygonF) *QPolygonF {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(r)
	_goptr := newQPolygonF(C.QPolygonF_subtracted(this.h, r.cPointer()))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QPolygonF) Intersects(r *QPolygonF) bool {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(r)
	return (bool)(C.QPolygonF_intersects(this.h, r.cPointer()))
}

// Delete this object from C++ memory.
func (this *QPolygonF) Delete() {
	C.QPolygonF_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
func (this *QPolygonF) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QPolygonF_delete((*C.QPolygonF)(gc[0]))
	})
	this.miqtSetGC(gc)
}
