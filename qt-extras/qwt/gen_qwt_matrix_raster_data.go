package qwt

/*

#include "gen_qwt_matrix_raster_data.h"
#include <stdlib.h>

*/
import "C"

import (
	"github.com/mappu/miqt/qt"
	"runtime"
	"runtime/cgo"
	"unsafe"
)

type QwtMatrixRasterData__ResampleMode int

const (
	QwtMatrixRasterData__NearestNeighbour      QwtMatrixRasterData__ResampleMode = 0
	QwtMatrixRasterData__BilinearInterpolation QwtMatrixRasterData__ResampleMode = 1
)

type QwtMatrixRasterData struct {
	h  *C.QwtMatrixRasterData
	gc *[1]unsafe.Pointer
	*QwtRasterData
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QwtMatrixRasterData) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
	this.QwtRasterData.miqtSetGC(gc)
}

func (this *QwtMatrixRasterData) cPointer() *C.QwtMatrixRasterData {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QwtMatrixRasterData) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQwtMatrixRasterData constructs the type using only CGO pointers.
func newQwtMatrixRasterData(h *C.QwtMatrixRasterData) *QwtMatrixRasterData {
	if h == nil {
		return nil
	}
	var outptr_QwtRasterData *C.QwtRasterData = nil
	C.QwtMatrixRasterData_virtbase(h, &outptr_QwtRasterData)

	return &QwtMatrixRasterData{h: h,
		QwtRasterData: newQwtRasterData(outptr_QwtRasterData)}
}

// UnsafeNewQwtMatrixRasterData constructs the type using only unsafe pointers.
func UnsafeNewQwtMatrixRasterData(h unsafe.Pointer) *QwtMatrixRasterData {
	return newQwtMatrixRasterData((*C.QwtMatrixRasterData)(h))
}

// NewQwtMatrixRasterData constructs a new QwtMatrixRasterData object.
func NewQwtMatrixRasterData() *QwtMatrixRasterData {

	return newQwtMatrixRasterData(C.QwtMatrixRasterData_new())
}

func (this *QwtMatrixRasterData) SetResampleMode(mode QwtMatrixRasterData__ResampleMode) {
	defer runtime.KeepAlive(this)
	C.QwtMatrixRasterData_setResampleMode(this.h, (C.int)(mode))
}

func (this *QwtMatrixRasterData) ResampleMode() QwtMatrixRasterData__ResampleMode {
	defer runtime.KeepAlive(this)
	return (QwtMatrixRasterData__ResampleMode)(C.QwtMatrixRasterData_resampleMode(this.h))
}

func (this *QwtMatrixRasterData) SetInterval(param1 qt.Axis, param2 *QwtInterval) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(param2)
	C.QwtMatrixRasterData_setInterval(this.h, (C.int)(param1), param2.cPointer())
}

func (this *QwtMatrixRasterData) SetValueMatrix(values []float64, numColumns int) {
	defer runtime.KeepAlive(this)
	values_CArray_ptr := (*C.double)(C.malloc(C.size_t(8 * len(values))))
	defer C.free(unsafe.Pointer(values_CArray_ptr))
	values_CArray := unsafe.Slice(values_CArray_ptr, len(values))
	for i := range values {
		values_CArray[i] = (C.double)(values[i])
	}
	values_ma := C.struct_miqt_array{len: C.size_t(len(values)), data: unsafe.Pointer(values_CArray_ptr)}
	C.QwtMatrixRasterData_setValueMatrix(this.h, values_ma, (C.int)(numColumns))
}

func (this *QwtMatrixRasterData) ValueMatrix() []float64 {
	defer runtime.KeepAlive(this)
	var _ma C.struct_miqt_array = C.QwtMatrixRasterData_valueMatrix(this.h)
	_ret := make([]float64, int(_ma.len))
	_outCast := unsafe.Slice((*C.double)(unsafe.Pointer(_ma.data)), int(_ma.len))
	for i := 0; i < int(_ma.len); i++ {
		_ret[i] = (float64)(_outCast[i])
	}
	return _ret
}

func (this *QwtMatrixRasterData) SetValue(row int, col int, value float64) {
	defer runtime.KeepAlive(this)
	C.QwtMatrixRasterData_setValue(this.h, (C.int)(row), (C.int)(col), (C.double)(value))
}

func (this *QwtMatrixRasterData) NumColumns() int {
	defer runtime.KeepAlive(this)
	return (int)(C.QwtMatrixRasterData_numColumns(this.h))
}

func (this *QwtMatrixRasterData) NumRows() int {
	defer runtime.KeepAlive(this)
	return (int)(C.QwtMatrixRasterData_numRows(this.h))
}

func (this *QwtMatrixRasterData) PixelHint(param1 *qt.QRectF) *qt.QRectF {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(param1)
	_goptr := qt.UnsafeNewQRectF(unsafe.Pointer(C.QwtMatrixRasterData_pixelHint(this.h, (*C.QRectF)(param1.UnsafePointer()))))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QwtMatrixRasterData) Value(x float64, y float64) float64 {
	defer runtime.KeepAlive(this)
	return (float64)(C.QwtMatrixRasterData_value(this.h, (C.double)(x), (C.double)(y)))
}

func (this *QwtMatrixRasterData) callVirtualBase_SetInterval(param1 qt.Axis, param2 *QwtInterval) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(param2)

	C.QwtMatrixRasterData_virtualbase_setInterval(unsafe.Pointer(this.h), (C.int)(param1), param2.cPointer())

}
func (this *QwtMatrixRasterData) OnSetInterval(slot func(super func(param1 qt.Axis, param2 *QwtInterval), param1 qt.Axis, param2 *QwtInterval)) {
	ok := C.QwtMatrixRasterData_override_virtual_setInterval(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QwtMatrixRasterData_setInterval
func miqt_exec_callback_QwtMatrixRasterData_setInterval(self *C.QwtMatrixRasterData, cb C.intptr_t, param1 C.int, param2 *C.QwtInterval) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 qt.Axis, param2 *QwtInterval), param1 qt.Axis, param2 *QwtInterval))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := (qt.Axis)(param1)

	slotval2 := newQwtInterval(param2)

	gofunc((&QwtMatrixRasterData{h: self}).callVirtualBase_SetInterval, slotval1, slotval2)

}

func (this *QwtMatrixRasterData) callVirtualBase_PixelHint(param1 *qt.QRectF) *qt.QRectF {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(param1)

	_goptr := qt.UnsafeNewQRectF(unsafe.Pointer(C.QwtMatrixRasterData_virtualbase_pixelHint(unsafe.Pointer(this.h), (*C.QRectF)(param1.UnsafePointer()))))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr

}
func (this *QwtMatrixRasterData) OnPixelHint(slot func(super func(param1 *qt.QRectF) *qt.QRectF, param1 *qt.QRectF) *qt.QRectF) {
	ok := C.QwtMatrixRasterData_override_virtual_pixelHint(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QwtMatrixRasterData_pixelHint
func miqt_exec_callback_QwtMatrixRasterData_pixelHint(self *C.QwtMatrixRasterData, cb C.intptr_t, param1 *C.QRectF) *C.QRectF {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt.QRectF) *qt.QRectF, param1 *qt.QRectF) *qt.QRectF)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt.UnsafeNewQRectF(unsafe.Pointer(param1))

	virtualReturn := gofunc((&QwtMatrixRasterData{h: self}).callVirtualBase_PixelHint, slotval1)
	defer runtime.KeepAlive(virtualReturn)

	return C.QwtMatrixRasterData_virtualreturncopy_QRectF((*C.QRectF)(virtualReturn.UnsafePointer()))

}

func (this *QwtMatrixRasterData) callVirtualBase_Value(x float64, y float64) float64 {
	defer runtime.KeepAlive(this)

	return (float64)(C.QwtMatrixRasterData_virtualbase_value(unsafe.Pointer(this.h), (C.double)(x), (C.double)(y)))

}
func (this *QwtMatrixRasterData) OnValue(slot func(super func(x float64, y float64) float64, x float64, y float64) float64) {
	ok := C.QwtMatrixRasterData_override_virtual_value(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QwtMatrixRasterData_value
func miqt_exec_callback_QwtMatrixRasterData_value(self *C.QwtMatrixRasterData, cb C.intptr_t, x C.double, y C.double) C.double {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(x float64, y float64) float64, x float64, y float64) float64)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := (float64)(x)

	slotval2 := (float64)(y)

	virtualReturn := gofunc((&QwtMatrixRasterData{h: self}).callVirtualBase_Value, slotval1, slotval2)

	return (C.double)(virtualReturn)

}

func (this *QwtMatrixRasterData) callVirtualBase_InitRaster(param1 *qt.QRectF, raster *qt.QSize) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(param1)
	defer runtime.KeepAlive(raster)

	C.QwtMatrixRasterData_virtualbase_initRaster(unsafe.Pointer(this.h), (*C.QRectF)(param1.UnsafePointer()), (*C.QSize)(raster.UnsafePointer()))

}
func (this *QwtMatrixRasterData) OnInitRaster(slot func(super func(param1 *qt.QRectF, raster *qt.QSize), param1 *qt.QRectF, raster *qt.QSize)) {
	ok := C.QwtMatrixRasterData_override_virtual_initRaster(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QwtMatrixRasterData_initRaster
func miqt_exec_callback_QwtMatrixRasterData_initRaster(self *C.QwtMatrixRasterData, cb C.intptr_t, param1 *C.QRectF, raster *C.QSize) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt.QRectF, raster *qt.QSize), param1 *qt.QRectF, raster *qt.QSize))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt.UnsafeNewQRectF(unsafe.Pointer(param1))

	slotval2 := qt.UnsafeNewQSize(unsafe.Pointer(raster))

	gofunc((&QwtMatrixRasterData{h: self}).callVirtualBase_InitRaster, slotval1, slotval2)

}

func (this *QwtMatrixRasterData) callVirtualBase_DiscardRaster() {
	defer runtime.KeepAlive(this)

	C.QwtMatrixRasterData_virtualbase_discardRaster(unsafe.Pointer(this.h))

}
func (this *QwtMatrixRasterData) OnDiscardRaster(slot func(super func())) {
	ok := C.QwtMatrixRasterData_override_virtual_discardRaster(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QwtMatrixRasterData_discardRaster
func miqt_exec_callback_QwtMatrixRasterData_discardRaster(self *C.QwtMatrixRasterData, cb C.intptr_t) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func()))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	gofunc((&QwtMatrixRasterData{h: self}).callVirtualBase_DiscardRaster)

}

func (this *QwtMatrixRasterData) callVirtualBase_ContourLines(rect *qt.QRectF, raster *qt.QSize, levels []float64, param4 QwtRasterData__ConrecFlag) map[float64]qt.QPolygonF {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(rect)
	defer runtime.KeepAlive(raster)
	levels_CArray_ptr := (*C.double)(C.malloc(C.size_t(8 * len(levels))))
	defer C.free(unsafe.Pointer(levels_CArray_ptr))
	levels_CArray := unsafe.Slice(levels_CArray_ptr, len(levels))
	for i := range levels {
		levels_CArray[i] = (C.double)(levels[i])
	}
	levels_ma := C.struct_miqt_array{len: C.size_t(len(levels)), data: unsafe.Pointer(levels_CArray_ptr)}

	var _mm C.struct_miqt_map = C.QwtMatrixRasterData_virtualbase_contourLines(unsafe.Pointer(this.h), (*C.QRectF)(rect.UnsafePointer()), (*C.QSize)(raster.UnsafePointer()), levels_ma, (C.int)(param4))
	_ret := make(map[float64]qt.QPolygonF, int(_mm.len))
	_Keys := unsafe.Slice((*C.double)(unsafe.Pointer(_mm.keys)), int(_mm.len))
	_Values := unsafe.Slice((**C.QPolygonF)(unsafe.Pointer(_mm.values)), int(_mm.len))
	for i := 0; i < int(_mm.len); i++ {
		_entry_Key := (float64)(_Keys[i])

		_mapval_goptr := qt.UnsafeNewQPolygonF(unsafe.Pointer(_Values[i]))
		_mapval_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
		_entry_Value := *_mapval_goptr

		_ret[_entry_Key] = _entry_Value
	}
	return _ret

}
func (this *QwtMatrixRasterData) OnContourLines(slot func(super func(rect *qt.QRectF, raster *qt.QSize, levels []float64, param4 QwtRasterData__ConrecFlag) map[float64]qt.QPolygonF, rect *qt.QRectF, raster *qt.QSize, levels []float64, param4 QwtRasterData__ConrecFlag) map[float64]qt.QPolygonF) {
	ok := C.QwtMatrixRasterData_override_virtual_contourLines(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QwtMatrixRasterData_contourLines
func miqt_exec_callback_QwtMatrixRasterData_contourLines(self *C.QwtMatrixRasterData, cb C.intptr_t, rect *C.QRectF, raster *C.QSize, levels C.struct_miqt_array, param4 C.int) C.struct_miqt_map {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(rect *qt.QRectF, raster *qt.QSize, levels []float64, param4 QwtRasterData__ConrecFlag) map[float64]qt.QPolygonF, rect *qt.QRectF, raster *qt.QSize, levels []float64, param4 QwtRasterData__ConrecFlag) map[float64]qt.QPolygonF)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt.UnsafeNewQRectF(unsafe.Pointer(rect))

	slotval2 := qt.UnsafeNewQSize(unsafe.Pointer(raster))

	var levels_ma C.struct_miqt_array = levels
	levels_ret := make([]float64, int(levels_ma.len))
	levels_outCast := unsafe.Slice((*C.double)(unsafe.Pointer(levels_ma.data)), int(levels_ma.len))
	for i := 0; i < int(levels_ma.len); i++ {
		levels_ret[i] = (float64)(levels_outCast[i])
	}
	slotval3 := levels_ret

	slotval4 := (QwtRasterData__ConrecFlag)(param4)

	virtualReturn := gofunc((&QwtMatrixRasterData{h: self}).callVirtualBase_ContourLines, slotval1, slotval2, slotval3, slotval4)
	defer runtime.KeepAlive(virtualReturn)
	virtualReturn_Keys_CArray_ptr := (*C.double)(C.malloc(C.size_t(8 * len(virtualReturn))))
	virtualReturn_Keys_CArray := unsafe.Slice(virtualReturn_Keys_CArray_ptr, len(virtualReturn))
	virtualReturn_Values_CArray_ptr := (**C.QPolygonF)(C.malloc(C.size_t(8 * len(virtualReturn))))
	virtualReturn_Values_CArray := unsafe.Slice(virtualReturn_Values_CArray_ptr, len(virtualReturn))
	virtualReturn_ctr := 0
	for virtualReturn_k, virtualReturn_v := range virtualReturn {
		virtualReturn_Keys_CArray[virtualReturn_ctr] = (C.double)(virtualReturn_k)
		virtualReturn_Values_CArray[virtualReturn_ctr] = C.QwtMatrixRasterData_virtualreturncopy_QPolygonF((*C.QPolygonF)(virtualReturn_v.UnsafePointer()))
		virtualReturn_ctr++
	}
	virtualReturn_mm := C.struct_miqt_map{
		len:    C.size_t(len(virtualReturn)),
		keys:   unsafe.Pointer(virtualReturn_Keys_CArray_ptr),
		values: unsafe.Pointer(virtualReturn_Values_CArray_ptr),
	}

	return virtualReturn_mm

}

// Delete this object from C++ memory.
func (this *QwtMatrixRasterData) Delete() {
	C.QwtMatrixRasterData_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
func (this *QwtMatrixRasterData) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QwtMatrixRasterData_delete((*C.QwtMatrixRasterData)(gc[0]))
	})
	this.miqtSetGC(gc)
}
