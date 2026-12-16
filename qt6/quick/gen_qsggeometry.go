package quick

/*

#include "gen_qsggeometry.h"
#include <stdlib.h>

*/
import "C"

import (
	"github.com/mappu/miqt/qt6"
	"runtime"
	"unsafe"
)

type QSGGeometry__AttributeType int

const (
	QSGGeometry__UnknownAttribute   QSGGeometry__AttributeType = 0
	QSGGeometry__PositionAttribute  QSGGeometry__AttributeType = 1
	QSGGeometry__ColorAttribute     QSGGeometry__AttributeType = 2
	QSGGeometry__TexCoordAttribute  QSGGeometry__AttributeType = 3
	QSGGeometry__TexCoord1Attribute QSGGeometry__AttributeType = 4
	QSGGeometry__TexCoord2Attribute QSGGeometry__AttributeType = 5
)

type QSGGeometry__DataPattern int

const (
	QSGGeometry__AlwaysUploadPattern QSGGeometry__DataPattern = 0
	QSGGeometry__StreamPattern       QSGGeometry__DataPattern = 1
	QSGGeometry__DynamicPattern      QSGGeometry__DataPattern = 2
	QSGGeometry__StaticPattern       QSGGeometry__DataPattern = 3
)

type QSGGeometry__DrawingMode int

const (
	QSGGeometry__DrawPoints        QSGGeometry__DrawingMode = 0
	QSGGeometry__DrawLines         QSGGeometry__DrawingMode = 1
	QSGGeometry__DrawLineLoop      QSGGeometry__DrawingMode = 2
	QSGGeometry__DrawLineStrip     QSGGeometry__DrawingMode = 3
	QSGGeometry__DrawTriangles     QSGGeometry__DrawingMode = 4
	QSGGeometry__DrawTriangleStrip QSGGeometry__DrawingMode = 5
	QSGGeometry__DrawTriangleFan   QSGGeometry__DrawingMode = 6
)

type QSGGeometry__Type int

const (
	QSGGeometry__ByteType          QSGGeometry__Type = 5120
	QSGGeometry__UnsignedByteType  QSGGeometry__Type = 5121
	QSGGeometry__ShortType         QSGGeometry__Type = 5122
	QSGGeometry__UnsignedShortType QSGGeometry__Type = 5123
	QSGGeometry__IntType           QSGGeometry__Type = 5124
	QSGGeometry__UnsignedIntType   QSGGeometry__Type = 5125
	QSGGeometry__FloatType         QSGGeometry__Type = 5126
	QSGGeometry__Bytes2Type        QSGGeometry__Type = 5127
	QSGGeometry__Bytes3Type        QSGGeometry__Type = 5128
	QSGGeometry__Bytes4Type        QSGGeometry__Type = 5129
	QSGGeometry__DoubleType        QSGGeometry__Type = 5130
)

type QSGGeometry struct {
	h  *C.QSGGeometry
	gc *[1]unsafe.Pointer
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QSGGeometry) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
}

func (this *QSGGeometry) cPointer() *C.QSGGeometry {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QSGGeometry) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQSGGeometry constructs the type using only CGO pointers.
func newQSGGeometry(h *C.QSGGeometry) *QSGGeometry {
	if h == nil {
		return nil
	}

	return &QSGGeometry{h: h}
}

// UnsafeNewQSGGeometry constructs the type using only unsafe pointers.
func UnsafeNewQSGGeometry(h unsafe.Pointer) *QSGGeometry {
	return newQSGGeometry((*C.QSGGeometry)(h))
}

// NewQSGGeometry constructs a new QSGGeometry object.
func NewQSGGeometry(attribs *QSGGeometry__AttributeSet, vertexCount int) *QSGGeometry {
	defer runtime.KeepAlive(attribs)

	return newQSGGeometry(C.QSGGeometry_new(attribs.cPointer(), (C.int)(vertexCount)))
}

// NewQSGGeometry2 constructs a new QSGGeometry object.
func NewQSGGeometry2(attribs *QSGGeometry__AttributeSet, vertexCount int, indexCount int) *QSGGeometry {
	defer runtime.KeepAlive(attribs)

	return newQSGGeometry(C.QSGGeometry_new2(attribs.cPointer(), (C.int)(vertexCount), (C.int)(indexCount)))
}

// NewQSGGeometry3 constructs a new QSGGeometry object.
func NewQSGGeometry3(attribs *QSGGeometry__AttributeSet, vertexCount int, indexCount int, indexType int) *QSGGeometry {
	defer runtime.KeepAlive(attribs)

	return newQSGGeometry(C.QSGGeometry_new3(attribs.cPointer(), (C.int)(vertexCount), (C.int)(indexCount), (C.int)(indexType)))
}

func QSGGeometry_DefaultAttributes_Point2D() *QSGGeometry__AttributeSet {
	return newQSGGeometry__AttributeSet(C.QSGGeometry_defaultAttributes_Point2D())
}

func QSGGeometry_DefaultAttributes_TexturedPoint2D() *QSGGeometry__AttributeSet {
	return newQSGGeometry__AttributeSet(C.QSGGeometry_defaultAttributes_TexturedPoint2D())
}

func QSGGeometry_DefaultAttributes_ColoredPoint2D() *QSGGeometry__AttributeSet {
	return newQSGGeometry__AttributeSet(C.QSGGeometry_defaultAttributes_ColoredPoint2D())
}

func (this *QSGGeometry) SetDrawingMode(mode uint) {
	defer runtime.KeepAlive(this)
	C.QSGGeometry_setDrawingMode(this.h, (C.uint)(mode))
}

func (this *QSGGeometry) DrawingMode() uint {
	defer runtime.KeepAlive(this)
	return (uint)(C.QSGGeometry_drawingMode(this.h))
}

func (this *QSGGeometry) Allocate(vertexCount int) {
	defer runtime.KeepAlive(this)
	C.QSGGeometry_allocate(this.h, (C.int)(vertexCount))
}

func (this *QSGGeometry) VertexCount() int {
	defer runtime.KeepAlive(this)
	return (int)(C.QSGGeometry_vertexCount(this.h))
}

func (this *QSGGeometry) VertexData() unsafe.Pointer {
	defer runtime.KeepAlive(this)
	return (unsafe.Pointer)(C.QSGGeometry_vertexData(this.h))
}

func (this *QSGGeometry) VertexDataAsPoint2D() *QSGGeometry__Point2D {
	defer runtime.KeepAlive(this)
	return newQSGGeometry__Point2D(C.QSGGeometry_vertexDataAsPoint2D(this.h))
}

func (this *QSGGeometry) VertexDataAsTexturedPoint2D() *QSGGeometry__TexturedPoint2D {
	defer runtime.KeepAlive(this)
	return newQSGGeometry__TexturedPoint2D(C.QSGGeometry_vertexDataAsTexturedPoint2D(this.h))
}

func (this *QSGGeometry) VertexDataAsColoredPoint2D() *QSGGeometry__ColoredPoint2D {
	defer runtime.KeepAlive(this)
	return newQSGGeometry__ColoredPoint2D(C.QSGGeometry_vertexDataAsColoredPoint2D(this.h))
}

func (this *QSGGeometry) VertexData2() unsafe.Pointer {
	defer runtime.KeepAlive(this)
	return (unsafe.Pointer)(C.QSGGeometry_vertexData2(this.h))
}

func (this *QSGGeometry) VertexDataAsPoint2D2() *QSGGeometry__Point2D {
	defer runtime.KeepAlive(this)
	return newQSGGeometry__Point2D(C.QSGGeometry_vertexDataAsPoint2D2(this.h))
}

func (this *QSGGeometry) VertexDataAsTexturedPoint2D2() *QSGGeometry__TexturedPoint2D {
	defer runtime.KeepAlive(this)
	return newQSGGeometry__TexturedPoint2D(C.QSGGeometry_vertexDataAsTexturedPoint2D2(this.h))
}

func (this *QSGGeometry) VertexDataAsColoredPoint2D2() *QSGGeometry__ColoredPoint2D {
	defer runtime.KeepAlive(this)
	return newQSGGeometry__ColoredPoint2D(C.QSGGeometry_vertexDataAsColoredPoint2D2(this.h))
}

func (this *QSGGeometry) IndexType() int {
	defer runtime.KeepAlive(this)
	return (int)(C.QSGGeometry_indexType(this.h))
}

func (this *QSGGeometry) IndexCount() int {
	defer runtime.KeepAlive(this)
	return (int)(C.QSGGeometry_indexCount(this.h))
}

func (this *QSGGeometry) IndexData() unsafe.Pointer {
	defer runtime.KeepAlive(this)
	return (unsafe.Pointer)(C.QSGGeometry_indexData(this.h))
}

func (this *QSGGeometry) IndexDataAsUInt() *uint {
	defer runtime.KeepAlive(this)
	return (*uint)(unsafe.Pointer(C.QSGGeometry_indexDataAsUInt(this.h)))
}

func (this *QSGGeometry) IndexDataAsUShort() *uint16 {
	defer runtime.KeepAlive(this)
	return (*uint16)(unsafe.Pointer(C.QSGGeometry_indexDataAsUShort(this.h)))
}

func (this *QSGGeometry) SizeOfIndex() int {
	defer runtime.KeepAlive(this)
	return (int)(C.QSGGeometry_sizeOfIndex(this.h))
}

func (this *QSGGeometry) IndexData2() unsafe.Pointer {
	defer runtime.KeepAlive(this)
	return (unsafe.Pointer)(C.QSGGeometry_indexData2(this.h))
}

func (this *QSGGeometry) IndexDataAsUInt2() *uint {
	defer runtime.KeepAlive(this)
	return (*uint)(unsafe.Pointer(C.QSGGeometry_indexDataAsUInt2(this.h)))
}

func (this *QSGGeometry) IndexDataAsUShort2() *uint16 {
	defer runtime.KeepAlive(this)
	return (*uint16)(unsafe.Pointer(C.QSGGeometry_indexDataAsUShort2(this.h)))
}

func (this *QSGGeometry) AttributeCount() int {
	defer runtime.KeepAlive(this)
	return (int)(C.QSGGeometry_attributeCount(this.h))
}

func (this *QSGGeometry) Attributes() *QSGGeometry__Attribute {
	defer runtime.KeepAlive(this)
	return newQSGGeometry__Attribute(C.QSGGeometry_attributes(this.h))
}

func (this *QSGGeometry) SizeOfVertex() int {
	defer runtime.KeepAlive(this)
	return (int)(C.QSGGeometry_sizeOfVertex(this.h))
}

func QSGGeometry_UpdateRectGeometry(g *QSGGeometry, rect *qt6.QRectF) {
	defer runtime.KeepAlive(g)
	defer runtime.KeepAlive(rect)
	C.QSGGeometry_updateRectGeometry(g.cPointer(), (*C.QRectF)(rect.UnsafePointer()))
}

func QSGGeometry_UpdateTexturedRectGeometry(g *QSGGeometry, rect *qt6.QRectF, sourceRect *qt6.QRectF) {
	defer runtime.KeepAlive(g)
	defer runtime.KeepAlive(rect)
	defer runtime.KeepAlive(sourceRect)
	C.QSGGeometry_updateTexturedRectGeometry(g.cPointer(), (*C.QRectF)(rect.UnsafePointer()), (*C.QRectF)(sourceRect.UnsafePointer()))
}

func QSGGeometry_UpdateColoredRectGeometry(g *QSGGeometry, rect *qt6.QRectF) {
	defer runtime.KeepAlive(g)
	defer runtime.KeepAlive(rect)
	C.QSGGeometry_updateColoredRectGeometry(g.cPointer(), (*C.QRectF)(rect.UnsafePointer()))
}

func (this *QSGGeometry) SetIndexDataPattern(p QSGGeometry__DataPattern) {
	defer runtime.KeepAlive(this)
	C.QSGGeometry_setIndexDataPattern(this.h, (C.int)(p))
}

func (this *QSGGeometry) IndexDataPattern() QSGGeometry__DataPattern {
	defer runtime.KeepAlive(this)
	return (QSGGeometry__DataPattern)(C.QSGGeometry_indexDataPattern(this.h))
}

func (this *QSGGeometry) SetVertexDataPattern(p QSGGeometry__DataPattern) {
	defer runtime.KeepAlive(this)
	C.QSGGeometry_setVertexDataPattern(this.h, (C.int)(p))
}

func (this *QSGGeometry) VertexDataPattern() QSGGeometry__DataPattern {
	defer runtime.KeepAlive(this)
	return (QSGGeometry__DataPattern)(C.QSGGeometry_vertexDataPattern(this.h))
}

func (this *QSGGeometry) MarkIndexDataDirty() {
	defer runtime.KeepAlive(this)
	C.QSGGeometry_markIndexDataDirty(this.h)
}

func (this *QSGGeometry) MarkVertexDataDirty() {
	defer runtime.KeepAlive(this)
	C.QSGGeometry_markVertexDataDirty(this.h)
}

func (this *QSGGeometry) LineWidth() float32 {
	defer runtime.KeepAlive(this)
	return (float32)(C.QSGGeometry_lineWidth(this.h))
}

func (this *QSGGeometry) SetLineWidth(w float32) {
	defer runtime.KeepAlive(this)
	C.QSGGeometry_setLineWidth(this.h, (C.float)(w))
}

func (this *QSGGeometry) Allocate2(vertexCount int, indexCount int) {
	defer runtime.KeepAlive(this)
	C.QSGGeometry_allocate2(this.h, (C.int)(vertexCount), (C.int)(indexCount))
}

// Delete this object from C++ memory.
func (this *QSGGeometry) Delete() {
	C.QSGGeometry_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
func (this *QSGGeometry) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QSGGeometry_delete((*C.QSGGeometry)(gc[0]))
	})
	this.miqtSetGC(gc)
}

type QSGGeometry__Attribute struct {
	h  *C.QSGGeometry__Attribute
	gc *[1]unsafe.Pointer
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QSGGeometry__Attribute) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
}

func (this *QSGGeometry__Attribute) cPointer() *C.QSGGeometry__Attribute {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QSGGeometry__Attribute) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQSGGeometry__Attribute constructs the type using only CGO pointers.
func newQSGGeometry__Attribute(h *C.QSGGeometry__Attribute) *QSGGeometry__Attribute {
	if h == nil {
		return nil
	}

	return &QSGGeometry__Attribute{h: h}
}

// UnsafeNewQSGGeometry__Attribute constructs the type using only unsafe pointers.
func UnsafeNewQSGGeometry__Attribute(h unsafe.Pointer) *QSGGeometry__Attribute {
	return newQSGGeometry__Attribute((*C.QSGGeometry__Attribute)(h))
}

func (this *QSGGeometry__Attribute) Position() int {
	defer runtime.KeepAlive(this)
	return (int)(C.QSGGeometry__Attribute_position(this.h))
}

func (this *QSGGeometry__Attribute) SetPosition(position int) {
	defer runtime.KeepAlive(this)
	C.QSGGeometry__Attribute_setPosition(this.h, (C.int)(position))
}

func (this *QSGGeometry__Attribute) TupleSize() int {
	defer runtime.KeepAlive(this)
	return (int)(C.QSGGeometry__Attribute_tupleSize(this.h))
}

func (this *QSGGeometry__Attribute) SetTupleSize(tupleSize int) {
	defer runtime.KeepAlive(this)
	C.QSGGeometry__Attribute_setTupleSize(this.h, (C.int)(tupleSize))
}

func (this *QSGGeometry__Attribute) Type() int {
	defer runtime.KeepAlive(this)
	return (int)(C.QSGGeometry__Attribute_type(this.h))
}

func (this *QSGGeometry__Attribute) SetType(typeVal int) {
	defer runtime.KeepAlive(this)
	C.QSGGeometry__Attribute_setType(this.h, (C.int)(typeVal))
}

func (this *QSGGeometry__Attribute) IsVertexCoordinate() uint {
	defer runtime.KeepAlive(this)
	return (uint)(C.QSGGeometry__Attribute_isVertexCoordinate(this.h))
}

func (this *QSGGeometry__Attribute) SetIsVertexCoordinate(isVertexCoordinate uint) {
	defer runtime.KeepAlive(this)
	C.QSGGeometry__Attribute_setIsVertexCoordinate(this.h, (C.uint)(isVertexCoordinate))
}

func (this *QSGGeometry__Attribute) AttributeType() QSGGeometry__AttributeType {
	defer runtime.KeepAlive(this)
	return (QSGGeometry__AttributeType)(C.QSGGeometry__Attribute_attributeType(this.h))
}

func (this *QSGGeometry__Attribute) SetAttributeType(attributeType QSGGeometry__AttributeType) {
	defer runtime.KeepAlive(this)
	C.QSGGeometry__Attribute_setAttributeType(this.h, (C.int)(attributeType))
}

func (this *QSGGeometry__Attribute) Reserved() uint {
	defer runtime.KeepAlive(this)
	return (uint)(C.QSGGeometry__Attribute_reserved(this.h))
}

func (this *QSGGeometry__Attribute) SetReserved(reserved uint) {
	defer runtime.KeepAlive(this)
	C.QSGGeometry__Attribute_setReserved(this.h, (C.uint)(reserved))
}

func QSGGeometry__Attribute_Create(pos int, tupleSize int, primitiveType int) *QSGGeometry__Attribute {
	_goptr := newQSGGeometry__Attribute(C.QSGGeometry__Attribute_create((C.int)(pos), (C.int)(tupleSize), (C.int)(primitiveType)))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func QSGGeometry__Attribute_CreateWithAttributeType(pos int, tupleSize int, primitiveType int, attributeType QSGGeometry__AttributeType) *QSGGeometry__Attribute {
	_goptr := newQSGGeometry__Attribute(C.QSGGeometry__Attribute_createWithAttributeType((C.int)(pos), (C.int)(tupleSize), (C.int)(primitiveType), (C.int)(attributeType)))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func QSGGeometry__Attribute_Create2(pos int, tupleSize int, primitiveType int, isPosition bool) *QSGGeometry__Attribute {
	_goptr := newQSGGeometry__Attribute(C.QSGGeometry__Attribute_create2((C.int)(pos), (C.int)(tupleSize), (C.int)(primitiveType), (C.bool)(isPosition)))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

// Delete this object from C++ memory.
func (this *QSGGeometry__Attribute) Delete() {
	C.QSGGeometry__Attribute_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
func (this *QSGGeometry__Attribute) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QSGGeometry__Attribute_delete((*C.QSGGeometry__Attribute)(gc[0]))
	})
	this.miqtSetGC(gc)
}

type QSGGeometry__AttributeSet struct {
	h  *C.QSGGeometry__AttributeSet
	gc *[1]unsafe.Pointer
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QSGGeometry__AttributeSet) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
}

func (this *QSGGeometry__AttributeSet) cPointer() *C.QSGGeometry__AttributeSet {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QSGGeometry__AttributeSet) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQSGGeometry__AttributeSet constructs the type using only CGO pointers.
func newQSGGeometry__AttributeSet(h *C.QSGGeometry__AttributeSet) *QSGGeometry__AttributeSet {
	if h == nil {
		return nil
	}

	return &QSGGeometry__AttributeSet{h: h}
}

// UnsafeNewQSGGeometry__AttributeSet constructs the type using only unsafe pointers.
func UnsafeNewQSGGeometry__AttributeSet(h unsafe.Pointer) *QSGGeometry__AttributeSet {
	return newQSGGeometry__AttributeSet((*C.QSGGeometry__AttributeSet)(h))
}

func (this *QSGGeometry__AttributeSet) Count() int {
	defer runtime.KeepAlive(this)
	return (int)(C.QSGGeometry__AttributeSet_count(this.h))
}

func (this *QSGGeometry__AttributeSet) SetCount(count int) {
	defer runtime.KeepAlive(this)
	C.QSGGeometry__AttributeSet_setCount(this.h, (C.int)(count))
}

func (this *QSGGeometry__AttributeSet) Stride() int {
	defer runtime.KeepAlive(this)
	return (int)(C.QSGGeometry__AttributeSet_stride(this.h))
}

func (this *QSGGeometry__AttributeSet) SetStride(stride int) {
	defer runtime.KeepAlive(this)
	C.QSGGeometry__AttributeSet_setStride(this.h, (C.int)(stride))
}

func (this *QSGGeometry__AttributeSet) Attributes() *QSGGeometry__Attribute {
	defer runtime.KeepAlive(this)
	return newQSGGeometry__Attribute(C.QSGGeometry__AttributeSet_attributes(this.h))
}

func (this *QSGGeometry__AttributeSet) SetAttributes(attributes *QSGGeometry__Attribute) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(attributes)
	C.QSGGeometry__AttributeSet_setAttributes(this.h, attributes.cPointer())
}

// Delete this object from C++ memory.
func (this *QSGGeometry__AttributeSet) Delete() {
	C.QSGGeometry__AttributeSet_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
func (this *QSGGeometry__AttributeSet) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QSGGeometry__AttributeSet_delete((*C.QSGGeometry__AttributeSet)(gc[0]))
	})
	this.miqtSetGC(gc)
}

type QSGGeometry__Point2D struct {
	h  *C.QSGGeometry__Point2D
	gc *[1]unsafe.Pointer
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QSGGeometry__Point2D) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
}

func (this *QSGGeometry__Point2D) cPointer() *C.QSGGeometry__Point2D {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QSGGeometry__Point2D) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQSGGeometry__Point2D constructs the type using only CGO pointers.
func newQSGGeometry__Point2D(h *C.QSGGeometry__Point2D) *QSGGeometry__Point2D {
	if h == nil {
		return nil
	}

	return &QSGGeometry__Point2D{h: h}
}

// UnsafeNewQSGGeometry__Point2D constructs the type using only unsafe pointers.
func UnsafeNewQSGGeometry__Point2D(h unsafe.Pointer) *QSGGeometry__Point2D {
	return newQSGGeometry__Point2D((*C.QSGGeometry__Point2D)(h))
}

func (this *QSGGeometry__Point2D) X() float32 {
	defer runtime.KeepAlive(this)
	return (float32)(C.QSGGeometry__Point2D_x(this.h))
}

func (this *QSGGeometry__Point2D) SetX(x float32) {
	defer runtime.KeepAlive(this)
	C.QSGGeometry__Point2D_setX(this.h, (C.float)(x))
}

func (this *QSGGeometry__Point2D) Y() float32 {
	defer runtime.KeepAlive(this)
	return (float32)(C.QSGGeometry__Point2D_y(this.h))
}

func (this *QSGGeometry__Point2D) SetY(y float32) {
	defer runtime.KeepAlive(this)
	C.QSGGeometry__Point2D_setY(this.h, (C.float)(y))
}

func (this *QSGGeometry__Point2D) Set(nx float32, ny float32) {
	defer runtime.KeepAlive(this)
	C.QSGGeometry__Point2D_set(this.h, (C.float)(nx), (C.float)(ny))
}

// Delete this object from C++ memory.
func (this *QSGGeometry__Point2D) Delete() {
	C.QSGGeometry__Point2D_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
func (this *QSGGeometry__Point2D) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QSGGeometry__Point2D_delete((*C.QSGGeometry__Point2D)(gc[0]))
	})
	this.miqtSetGC(gc)
}

type QSGGeometry__TexturedPoint2D struct {
	h  *C.QSGGeometry__TexturedPoint2D
	gc *[1]unsafe.Pointer
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QSGGeometry__TexturedPoint2D) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
}

func (this *QSGGeometry__TexturedPoint2D) cPointer() *C.QSGGeometry__TexturedPoint2D {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QSGGeometry__TexturedPoint2D) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQSGGeometry__TexturedPoint2D constructs the type using only CGO pointers.
func newQSGGeometry__TexturedPoint2D(h *C.QSGGeometry__TexturedPoint2D) *QSGGeometry__TexturedPoint2D {
	if h == nil {
		return nil
	}

	return &QSGGeometry__TexturedPoint2D{h: h}
}

// UnsafeNewQSGGeometry__TexturedPoint2D constructs the type using only unsafe pointers.
func UnsafeNewQSGGeometry__TexturedPoint2D(h unsafe.Pointer) *QSGGeometry__TexturedPoint2D {
	return newQSGGeometry__TexturedPoint2D((*C.QSGGeometry__TexturedPoint2D)(h))
}

func (this *QSGGeometry__TexturedPoint2D) X() float32 {
	defer runtime.KeepAlive(this)
	return (float32)(C.QSGGeometry__TexturedPoint2D_x(this.h))
}

func (this *QSGGeometry__TexturedPoint2D) SetX(x float32) {
	defer runtime.KeepAlive(this)
	C.QSGGeometry__TexturedPoint2D_setX(this.h, (C.float)(x))
}

func (this *QSGGeometry__TexturedPoint2D) Y() float32 {
	defer runtime.KeepAlive(this)
	return (float32)(C.QSGGeometry__TexturedPoint2D_y(this.h))
}

func (this *QSGGeometry__TexturedPoint2D) SetY(y float32) {
	defer runtime.KeepAlive(this)
	C.QSGGeometry__TexturedPoint2D_setY(this.h, (C.float)(y))
}

func (this *QSGGeometry__TexturedPoint2D) Tx() float32 {
	defer runtime.KeepAlive(this)
	return (float32)(C.QSGGeometry__TexturedPoint2D_tx(this.h))
}

func (this *QSGGeometry__TexturedPoint2D) SetTx(tx float32) {
	defer runtime.KeepAlive(this)
	C.QSGGeometry__TexturedPoint2D_setTx(this.h, (C.float)(tx))
}

func (this *QSGGeometry__TexturedPoint2D) Ty() float32 {
	defer runtime.KeepAlive(this)
	return (float32)(C.QSGGeometry__TexturedPoint2D_ty(this.h))
}

func (this *QSGGeometry__TexturedPoint2D) SetTy(ty float32) {
	defer runtime.KeepAlive(this)
	C.QSGGeometry__TexturedPoint2D_setTy(this.h, (C.float)(ty))
}

func (this *QSGGeometry__TexturedPoint2D) Set(nx float32, ny float32, ntx float32, nty float32) {
	defer runtime.KeepAlive(this)
	C.QSGGeometry__TexturedPoint2D_set(this.h, (C.float)(nx), (C.float)(ny), (C.float)(ntx), (C.float)(nty))
}

// Delete this object from C++ memory.
func (this *QSGGeometry__TexturedPoint2D) Delete() {
	C.QSGGeometry__TexturedPoint2D_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
func (this *QSGGeometry__TexturedPoint2D) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QSGGeometry__TexturedPoint2D_delete((*C.QSGGeometry__TexturedPoint2D)(gc[0]))
	})
	this.miqtSetGC(gc)
}

type QSGGeometry__ColoredPoint2D struct {
	h  *C.QSGGeometry__ColoredPoint2D
	gc *[1]unsafe.Pointer
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QSGGeometry__ColoredPoint2D) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
}

func (this *QSGGeometry__ColoredPoint2D) cPointer() *C.QSGGeometry__ColoredPoint2D {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QSGGeometry__ColoredPoint2D) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQSGGeometry__ColoredPoint2D constructs the type using only CGO pointers.
func newQSGGeometry__ColoredPoint2D(h *C.QSGGeometry__ColoredPoint2D) *QSGGeometry__ColoredPoint2D {
	if h == nil {
		return nil
	}

	return &QSGGeometry__ColoredPoint2D{h: h}
}

// UnsafeNewQSGGeometry__ColoredPoint2D constructs the type using only unsafe pointers.
func UnsafeNewQSGGeometry__ColoredPoint2D(h unsafe.Pointer) *QSGGeometry__ColoredPoint2D {
	return newQSGGeometry__ColoredPoint2D((*C.QSGGeometry__ColoredPoint2D)(h))
}

func (this *QSGGeometry__ColoredPoint2D) X() float32 {
	defer runtime.KeepAlive(this)
	return (float32)(C.QSGGeometry__ColoredPoint2D_x(this.h))
}

func (this *QSGGeometry__ColoredPoint2D) SetX(x float32) {
	defer runtime.KeepAlive(this)
	C.QSGGeometry__ColoredPoint2D_setX(this.h, (C.float)(x))
}

func (this *QSGGeometry__ColoredPoint2D) Y() float32 {
	defer runtime.KeepAlive(this)
	return (float32)(C.QSGGeometry__ColoredPoint2D_y(this.h))
}

func (this *QSGGeometry__ColoredPoint2D) SetY(y float32) {
	defer runtime.KeepAlive(this)
	C.QSGGeometry__ColoredPoint2D_setY(this.h, (C.float)(y))
}

func (this *QSGGeometry__ColoredPoint2D) R() byte {
	defer runtime.KeepAlive(this)
	return (byte)(C.QSGGeometry__ColoredPoint2D_r(this.h))
}

func (this *QSGGeometry__ColoredPoint2D) SetR(r byte) {
	defer runtime.KeepAlive(this)
	C.QSGGeometry__ColoredPoint2D_setR(this.h, (C.uchar)(r))
}

func (this *QSGGeometry__ColoredPoint2D) G() byte {
	defer runtime.KeepAlive(this)
	return (byte)(C.QSGGeometry__ColoredPoint2D_g(this.h))
}

func (this *QSGGeometry__ColoredPoint2D) SetG(g byte) {
	defer runtime.KeepAlive(this)
	C.QSGGeometry__ColoredPoint2D_setG(this.h, (C.uchar)(g))
}

func (this *QSGGeometry__ColoredPoint2D) B() byte {
	defer runtime.KeepAlive(this)
	return (byte)(C.QSGGeometry__ColoredPoint2D_b(this.h))
}

func (this *QSGGeometry__ColoredPoint2D) SetB(b byte) {
	defer runtime.KeepAlive(this)
	C.QSGGeometry__ColoredPoint2D_setB(this.h, (C.uchar)(b))
}

func (this *QSGGeometry__ColoredPoint2D) A() byte {
	defer runtime.KeepAlive(this)
	return (byte)(C.QSGGeometry__ColoredPoint2D_a(this.h))
}

func (this *QSGGeometry__ColoredPoint2D) SetA(a byte) {
	defer runtime.KeepAlive(this)
	C.QSGGeometry__ColoredPoint2D_setA(this.h, (C.uchar)(a))
}

func (this *QSGGeometry__ColoredPoint2D) Set(nx float32, ny float32, nr byte, ng byte, nb byte, na byte) {
	defer runtime.KeepAlive(this)
	C.QSGGeometry__ColoredPoint2D_set(this.h, (C.float)(nx), (C.float)(ny), (C.uchar)(nr), (C.uchar)(ng), (C.uchar)(nb), (C.uchar)(na))
}

// Delete this object from C++ memory.
func (this *QSGGeometry__ColoredPoint2D) Delete() {
	C.QSGGeometry__ColoredPoint2D_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
func (this *QSGGeometry__ColoredPoint2D) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QSGGeometry__ColoredPoint2D_delete((*C.QSGGeometry__ColoredPoint2D)(gc[0]))
	})
	this.miqtSetGC(gc)
}
