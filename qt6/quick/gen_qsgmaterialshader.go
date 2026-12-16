package quick

/*

#include "gen_qsgmaterialshader.h"
#include <stdlib.h>

*/
import "C"

import (
	"github.com/mappu/miqt/qt6"
	"runtime"
	"runtime/cgo"
	"unsafe"
)

type QSGMaterialShader__Flag int

const (
	QSGMaterialShader__UpdatesGraphicsPipelineState QSGMaterialShader__Flag = 1
)

type QSGMaterialShader__Stage int

const (
	QSGMaterialShader__VertexStage   QSGMaterialShader__Stage = 0
	QSGMaterialShader__FragmentStage QSGMaterialShader__Stage = 1
)

type QSGMaterialShader__RenderState__DirtyState int

const (
	QSGMaterialShader__RenderState__DirtyMatrix             QSGMaterialShader__RenderState__DirtyState = 1
	QSGMaterialShader__RenderState__DirtyOpacity            QSGMaterialShader__RenderState__DirtyState = 2
	QSGMaterialShader__RenderState__DirtyCachedMaterialData QSGMaterialShader__RenderState__DirtyState = 4
	QSGMaterialShader__RenderState__DirtyAll                QSGMaterialShader__RenderState__DirtyState = 65535
)

type QSGMaterialShader__GraphicsPipelineState__BlendFactor int

const (
	QSGMaterialShader__GraphicsPipelineState__Zero                  QSGMaterialShader__GraphicsPipelineState__BlendFactor = 0
	QSGMaterialShader__GraphicsPipelineState__One                   QSGMaterialShader__GraphicsPipelineState__BlendFactor = 1
	QSGMaterialShader__GraphicsPipelineState__SrcColor              QSGMaterialShader__GraphicsPipelineState__BlendFactor = 2
	QSGMaterialShader__GraphicsPipelineState__OneMinusSrcColor      QSGMaterialShader__GraphicsPipelineState__BlendFactor = 3
	QSGMaterialShader__GraphicsPipelineState__DstColor              QSGMaterialShader__GraphicsPipelineState__BlendFactor = 4
	QSGMaterialShader__GraphicsPipelineState__OneMinusDstColor      QSGMaterialShader__GraphicsPipelineState__BlendFactor = 5
	QSGMaterialShader__GraphicsPipelineState__SrcAlpha              QSGMaterialShader__GraphicsPipelineState__BlendFactor = 6
	QSGMaterialShader__GraphicsPipelineState__OneMinusSrcAlpha      QSGMaterialShader__GraphicsPipelineState__BlendFactor = 7
	QSGMaterialShader__GraphicsPipelineState__DstAlpha              QSGMaterialShader__GraphicsPipelineState__BlendFactor = 8
	QSGMaterialShader__GraphicsPipelineState__OneMinusDstAlpha      QSGMaterialShader__GraphicsPipelineState__BlendFactor = 9
	QSGMaterialShader__GraphicsPipelineState__ConstantColor         QSGMaterialShader__GraphicsPipelineState__BlendFactor = 10
	QSGMaterialShader__GraphicsPipelineState__OneMinusConstantColor QSGMaterialShader__GraphicsPipelineState__BlendFactor = 11
	QSGMaterialShader__GraphicsPipelineState__ConstantAlpha         QSGMaterialShader__GraphicsPipelineState__BlendFactor = 12
	QSGMaterialShader__GraphicsPipelineState__OneMinusConstantAlpha QSGMaterialShader__GraphicsPipelineState__BlendFactor = 13
	QSGMaterialShader__GraphicsPipelineState__SrcAlphaSaturate      QSGMaterialShader__GraphicsPipelineState__BlendFactor = 14
	QSGMaterialShader__GraphicsPipelineState__Src1Color             QSGMaterialShader__GraphicsPipelineState__BlendFactor = 15
	QSGMaterialShader__GraphicsPipelineState__OneMinusSrc1Color     QSGMaterialShader__GraphicsPipelineState__BlendFactor = 16
	QSGMaterialShader__GraphicsPipelineState__Src1Alpha             QSGMaterialShader__GraphicsPipelineState__BlendFactor = 17
	QSGMaterialShader__GraphicsPipelineState__OneMinusSrc1Alpha     QSGMaterialShader__GraphicsPipelineState__BlendFactor = 18
)

type QSGMaterialShader__GraphicsPipelineState__ColorMaskComponent int

const (
	QSGMaterialShader__GraphicsPipelineState__R QSGMaterialShader__GraphicsPipelineState__ColorMaskComponent = 1
	QSGMaterialShader__GraphicsPipelineState__G QSGMaterialShader__GraphicsPipelineState__ColorMaskComponent = 2
	QSGMaterialShader__GraphicsPipelineState__B QSGMaterialShader__GraphicsPipelineState__ColorMaskComponent = 4
	QSGMaterialShader__GraphicsPipelineState__A QSGMaterialShader__GraphicsPipelineState__ColorMaskComponent = 8
)

type QSGMaterialShader__GraphicsPipelineState__CullMode int

const (
	QSGMaterialShader__GraphicsPipelineState__CullNone  QSGMaterialShader__GraphicsPipelineState__CullMode = 0
	QSGMaterialShader__GraphicsPipelineState__CullFront QSGMaterialShader__GraphicsPipelineState__CullMode = 1
	QSGMaterialShader__GraphicsPipelineState__CullBack  QSGMaterialShader__GraphicsPipelineState__CullMode = 2
)

type QSGMaterialShader__GraphicsPipelineState__PolygonMode int

const (
	QSGMaterialShader__GraphicsPipelineState__Fill QSGMaterialShader__GraphicsPipelineState__PolygonMode = 0
	QSGMaterialShader__GraphicsPipelineState__Line QSGMaterialShader__GraphicsPipelineState__PolygonMode = 1
)

type QSGMaterialShader struct {
	h  *C.QSGMaterialShader
	gc *[1]unsafe.Pointer
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QSGMaterialShader) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
}

func (this *QSGMaterialShader) cPointer() *C.QSGMaterialShader {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QSGMaterialShader) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQSGMaterialShader constructs the type using only CGO pointers.
func newQSGMaterialShader(h *C.QSGMaterialShader) *QSGMaterialShader {
	if h == nil {
		return nil
	}

	return &QSGMaterialShader{h: h}
}

// UnsafeNewQSGMaterialShader constructs the type using only unsafe pointers.
func UnsafeNewQSGMaterialShader(h unsafe.Pointer) *QSGMaterialShader {
	return newQSGMaterialShader((*C.QSGMaterialShader)(h))
}

// NewQSGMaterialShader constructs a new QSGMaterialShader object.
func NewQSGMaterialShader() *QSGMaterialShader {

	return newQSGMaterialShader(C.QSGMaterialShader_new())
}

func (this *QSGMaterialShader) UpdateUniformData(state *QSGMaterialShader__RenderState, newMaterial *QSGMaterial, oldMaterial *QSGMaterial) bool {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(state)
	defer runtime.KeepAlive(newMaterial)
	defer runtime.KeepAlive(oldMaterial)
	return (bool)(C.QSGMaterialShader_updateUniformData(this.h, state.cPointer(), newMaterial.cPointer(), oldMaterial.cPointer()))
}

func (this *QSGMaterialShader) UpdateGraphicsPipelineState(state *QSGMaterialShader__RenderState, ps *QSGMaterialShader__GraphicsPipelineState, newMaterial *QSGMaterial, oldMaterial *QSGMaterial) bool {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(state)
	defer runtime.KeepAlive(ps)
	defer runtime.KeepAlive(newMaterial)
	defer runtime.KeepAlive(oldMaterial)
	return (bool)(C.QSGMaterialShader_updateGraphicsPipelineState(this.h, state.cPointer(), ps.cPointer(), newMaterial.cPointer(), oldMaterial.cPointer()))
}

func (this *QSGMaterialShader) Flags() QSGMaterialShader__Flag {
	defer runtime.KeepAlive(this)
	return (QSGMaterialShader__Flag)(C.QSGMaterialShader_flags(this.h))
}

func (this *QSGMaterialShader) SetFlag(flags QSGMaterialShader__Flag) {
	defer runtime.KeepAlive(this)
	C.QSGMaterialShader_setFlag(this.h, (C.int)(flags))
}

func (this *QSGMaterialShader) SetFlags(flags QSGMaterialShader__Flag) {
	defer runtime.KeepAlive(this)
	C.QSGMaterialShader_setFlags(this.h, (C.int)(flags))
}

func (this *QSGMaterialShader) CombinedImageSamplerCount(binding int) int {
	defer runtime.KeepAlive(this)
	return (int)(C.QSGMaterialShader_combinedImageSamplerCount(this.h, (C.int)(binding)))
}

func (this *QSGMaterialShader) SetFlag2(flags QSGMaterialShader__Flag, on bool) {
	defer runtime.KeepAlive(this)
	C.QSGMaterialShader_setFlag2(this.h, (C.int)(flags), (C.bool)(on))
}

// SetShaderFileName can only be called from a QSGMaterialShader that was directly constructed.
func (this *QSGMaterialShader) SetShaderFileName(stage QSGMaterialShader__Stage, filename string) {
	defer runtime.KeepAlive(this)
	filename_ms := C.struct_miqt_string{}
	filename_ms.data = C.CString(filename)
	filename_ms.len = C.size_t(len(filename))
	defer C.free(unsafe.Pointer(filename_ms.data))

	var _dynamic_cast_ok C.bool = false
	C.QSGMaterialShader_protectedbase_setShaderFileName(&_dynamic_cast_ok, unsafe.Pointer(this.h), (C.int)(stage), filename_ms)

	if !_dynamic_cast_ok {
		panic("miqt: can only call protected methods for directly constructed types")
	}

}

func (this *QSGMaterialShader) callVirtualBase_UpdateUniformData(state *QSGMaterialShader__RenderState, newMaterial *QSGMaterial, oldMaterial *QSGMaterial) bool {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(state)
	defer runtime.KeepAlive(newMaterial)
	defer runtime.KeepAlive(oldMaterial)

	return (bool)(C.QSGMaterialShader_virtualbase_updateUniformData(unsafe.Pointer(this.h), state.cPointer(), newMaterial.cPointer(), oldMaterial.cPointer()))

}
func (this *QSGMaterialShader) OnUpdateUniformData(slot func(super func(state *QSGMaterialShader__RenderState, newMaterial *QSGMaterial, oldMaterial *QSGMaterial) bool, state *QSGMaterialShader__RenderState, newMaterial *QSGMaterial, oldMaterial *QSGMaterial) bool) {
	ok := C.QSGMaterialShader_override_virtual_updateUniformData(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGMaterialShader_updateUniformData
func miqt_exec_callback_QSGMaterialShader_updateUniformData(self *C.QSGMaterialShader, cb C.intptr_t, state *C.QSGMaterialShader__RenderState, newMaterial *C.QSGMaterial, oldMaterial *C.QSGMaterial) C.bool {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(state *QSGMaterialShader__RenderState, newMaterial *QSGMaterial, oldMaterial *QSGMaterial) bool, state *QSGMaterialShader__RenderState, newMaterial *QSGMaterial, oldMaterial *QSGMaterial) bool)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := newQSGMaterialShader__RenderState(state)

	slotval2 := newQSGMaterial(newMaterial)

	slotval3 := newQSGMaterial(oldMaterial)

	virtualReturn := gofunc((&QSGMaterialShader{h: self}).callVirtualBase_UpdateUniformData, slotval1, slotval2, slotval3)

	return (C.bool)(virtualReturn)

}

func (this *QSGMaterialShader) callVirtualBase_UpdateGraphicsPipelineState(state *QSGMaterialShader__RenderState, ps *QSGMaterialShader__GraphicsPipelineState, newMaterial *QSGMaterial, oldMaterial *QSGMaterial) bool {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(state)
	defer runtime.KeepAlive(ps)
	defer runtime.KeepAlive(newMaterial)
	defer runtime.KeepAlive(oldMaterial)

	return (bool)(C.QSGMaterialShader_virtualbase_updateGraphicsPipelineState(unsafe.Pointer(this.h), state.cPointer(), ps.cPointer(), newMaterial.cPointer(), oldMaterial.cPointer()))

}
func (this *QSGMaterialShader) OnUpdateGraphicsPipelineState(slot func(super func(state *QSGMaterialShader__RenderState, ps *QSGMaterialShader__GraphicsPipelineState, newMaterial *QSGMaterial, oldMaterial *QSGMaterial) bool, state *QSGMaterialShader__RenderState, ps *QSGMaterialShader__GraphicsPipelineState, newMaterial *QSGMaterial, oldMaterial *QSGMaterial) bool) {
	ok := C.QSGMaterialShader_override_virtual_updateGraphicsPipelineState(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QSGMaterialShader_updateGraphicsPipelineState
func miqt_exec_callback_QSGMaterialShader_updateGraphicsPipelineState(self *C.QSGMaterialShader, cb C.intptr_t, state *C.QSGMaterialShader__RenderState, ps *C.QSGMaterialShader__GraphicsPipelineState, newMaterial *C.QSGMaterial, oldMaterial *C.QSGMaterial) C.bool {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(state *QSGMaterialShader__RenderState, ps *QSGMaterialShader__GraphicsPipelineState, newMaterial *QSGMaterial, oldMaterial *QSGMaterial) bool, state *QSGMaterialShader__RenderState, ps *QSGMaterialShader__GraphicsPipelineState, newMaterial *QSGMaterial, oldMaterial *QSGMaterial) bool)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := newQSGMaterialShader__RenderState(state)

	slotval2 := newQSGMaterialShader__GraphicsPipelineState(ps)

	slotval3 := newQSGMaterial(newMaterial)

	slotval4 := newQSGMaterial(oldMaterial)

	virtualReturn := gofunc((&QSGMaterialShader{h: self}).callVirtualBase_UpdateGraphicsPipelineState, slotval1, slotval2, slotval3, slotval4)

	return (C.bool)(virtualReturn)

}

// Delete this object from C++ memory.
func (this *QSGMaterialShader) Delete() {
	C.QSGMaterialShader_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
func (this *QSGMaterialShader) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QSGMaterialShader_delete((*C.QSGMaterialShader)(gc[0]))
	})
	this.miqtSetGC(gc)
}

type QSGMaterialShader__RenderState struct {
	h  *C.QSGMaterialShader__RenderState
	gc *[1]unsafe.Pointer
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QSGMaterialShader__RenderState) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
}

func (this *QSGMaterialShader__RenderState) cPointer() *C.QSGMaterialShader__RenderState {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QSGMaterialShader__RenderState) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQSGMaterialShader__RenderState constructs the type using only CGO pointers.
func newQSGMaterialShader__RenderState(h *C.QSGMaterialShader__RenderState) *QSGMaterialShader__RenderState {
	if h == nil {
		return nil
	}

	return &QSGMaterialShader__RenderState{h: h}
}

// UnsafeNewQSGMaterialShader__RenderState constructs the type using only unsafe pointers.
func UnsafeNewQSGMaterialShader__RenderState(h unsafe.Pointer) *QSGMaterialShader__RenderState {
	return newQSGMaterialShader__RenderState((*C.QSGMaterialShader__RenderState)(h))
}

// NewQSGMaterialShader__RenderState constructs a new QSGMaterialShader::RenderState object.
func NewQSGMaterialShader__RenderState() *QSGMaterialShader__RenderState {

	return newQSGMaterialShader__RenderState(C.QSGMaterialShader__RenderState_new())
}

func (this *QSGMaterialShader__RenderState) DirtyStates() QSGMaterialShader__RenderState__DirtyState {
	defer runtime.KeepAlive(this)
	return (QSGMaterialShader__RenderState__DirtyState)(C.QSGMaterialShader__RenderState_dirtyStates(this.h))
}

func (this *QSGMaterialShader__RenderState) IsMatrixDirty() bool {
	defer runtime.KeepAlive(this)
	return (bool)(C.QSGMaterialShader__RenderState_isMatrixDirty(this.h))
}

func (this *QSGMaterialShader__RenderState) IsOpacityDirty() bool {
	defer runtime.KeepAlive(this)
	return (bool)(C.QSGMaterialShader__RenderState_isOpacityDirty(this.h))
}

func (this *QSGMaterialShader__RenderState) Opacity() float32 {
	defer runtime.KeepAlive(this)
	return (float32)(C.QSGMaterialShader__RenderState_opacity(this.h))
}

func (this *QSGMaterialShader__RenderState) CombinedMatrix() *qt6.QMatrix4x4 {
	defer runtime.KeepAlive(this)
	_goptr := qt6.UnsafeNewQMatrix4x4(unsafe.Pointer(C.QSGMaterialShader__RenderState_combinedMatrix(this.h)))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QSGMaterialShader__RenderState) ModelViewMatrix() *qt6.QMatrix4x4 {
	defer runtime.KeepAlive(this)
	_goptr := qt6.UnsafeNewQMatrix4x4(unsafe.Pointer(C.QSGMaterialShader__RenderState_modelViewMatrix(this.h)))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QSGMaterialShader__RenderState) ProjectionMatrix() *qt6.QMatrix4x4 {
	defer runtime.KeepAlive(this)
	_goptr := qt6.UnsafeNewQMatrix4x4(unsafe.Pointer(C.QSGMaterialShader__RenderState_projectionMatrix(this.h)))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QSGMaterialShader__RenderState) ViewportRect() *qt6.QRect {
	defer runtime.KeepAlive(this)
	_goptr := qt6.UnsafeNewQRect(unsafe.Pointer(C.QSGMaterialShader__RenderState_viewportRect(this.h)))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QSGMaterialShader__RenderState) DeviceRect() *qt6.QRect {
	defer runtime.KeepAlive(this)
	_goptr := qt6.UnsafeNewQRect(unsafe.Pointer(C.QSGMaterialShader__RenderState_deviceRect(this.h)))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QSGMaterialShader__RenderState) Determinant() float32 {
	defer runtime.KeepAlive(this)
	return (float32)(C.QSGMaterialShader__RenderState_determinant(this.h))
}

func (this *QSGMaterialShader__RenderState) DevicePixelRatio() float32 {
	defer runtime.KeepAlive(this)
	return (float32)(C.QSGMaterialShader__RenderState_devicePixelRatio(this.h))
}

func (this *QSGMaterialShader__RenderState) UniformData() []byte {
	defer runtime.KeepAlive(this)
	var _bytearray C.struct_miqt_string = C.QSGMaterialShader__RenderState_uniformData(this.h)
	_ret := C.GoBytes(unsafe.Pointer(_bytearray.data), C.int(int64(_bytearray.len)))
	C.free(unsafe.Pointer(_bytearray.data))
	return _ret
}

// Delete this object from C++ memory.
func (this *QSGMaterialShader__RenderState) Delete() {
	C.QSGMaterialShader__RenderState_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
func (this *QSGMaterialShader__RenderState) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QSGMaterialShader__RenderState_delete((*C.QSGMaterialShader__RenderState)(gc[0]))
	})
	this.miqtSetGC(gc)
}

type QSGMaterialShader__GraphicsPipelineState struct {
	h  *C.QSGMaterialShader__GraphicsPipelineState
	gc *[1]unsafe.Pointer
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QSGMaterialShader__GraphicsPipelineState) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
}

func (this *QSGMaterialShader__GraphicsPipelineState) cPointer() *C.QSGMaterialShader__GraphicsPipelineState {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QSGMaterialShader__GraphicsPipelineState) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQSGMaterialShader__GraphicsPipelineState constructs the type using only CGO pointers.
func newQSGMaterialShader__GraphicsPipelineState(h *C.QSGMaterialShader__GraphicsPipelineState) *QSGMaterialShader__GraphicsPipelineState {
	if h == nil {
		return nil
	}

	return &QSGMaterialShader__GraphicsPipelineState{h: h}
}

// UnsafeNewQSGMaterialShader__GraphicsPipelineState constructs the type using only unsafe pointers.
func UnsafeNewQSGMaterialShader__GraphicsPipelineState(h unsafe.Pointer) *QSGMaterialShader__GraphicsPipelineState {
	return newQSGMaterialShader__GraphicsPipelineState((*C.QSGMaterialShader__GraphicsPipelineState)(h))
}

// NewQSGMaterialShader__GraphicsPipelineState constructs a new QSGMaterialShader::GraphicsPipelineState object.
func NewQSGMaterialShader__GraphicsPipelineState() *QSGMaterialShader__GraphicsPipelineState {

	return newQSGMaterialShader__GraphicsPipelineState(C.QSGMaterialShader__GraphicsPipelineState_new())
}

func (this *QSGMaterialShader__GraphicsPipelineState) BlendEnable() bool {
	defer runtime.KeepAlive(this)
	return (bool)(C.QSGMaterialShader__GraphicsPipelineState_blendEnable(this.h))
}

func (this *QSGMaterialShader__GraphicsPipelineState) SetBlendEnable(blendEnable bool) {
	defer runtime.KeepAlive(this)
	C.QSGMaterialShader__GraphicsPipelineState_setBlendEnable(this.h, (C.bool)(blendEnable))
}

func (this *QSGMaterialShader__GraphicsPipelineState) SrcColor() QSGMaterialShader__GraphicsPipelineState__BlendFactor {
	defer runtime.KeepAlive(this)
	return (QSGMaterialShader__GraphicsPipelineState__BlendFactor)(C.QSGMaterialShader__GraphicsPipelineState_srcColor(this.h))
}

func (this *QSGMaterialShader__GraphicsPipelineState) SetSrcColor(srcColor QSGMaterialShader__GraphicsPipelineState__BlendFactor) {
	defer runtime.KeepAlive(this)
	C.QSGMaterialShader__GraphicsPipelineState_setSrcColor(this.h, (C.int)(srcColor))
}

func (this *QSGMaterialShader__GraphicsPipelineState) DstColor() QSGMaterialShader__GraphicsPipelineState__BlendFactor {
	defer runtime.KeepAlive(this)
	return (QSGMaterialShader__GraphicsPipelineState__BlendFactor)(C.QSGMaterialShader__GraphicsPipelineState_dstColor(this.h))
}

func (this *QSGMaterialShader__GraphicsPipelineState) SetDstColor(dstColor QSGMaterialShader__GraphicsPipelineState__BlendFactor) {
	defer runtime.KeepAlive(this)
	C.QSGMaterialShader__GraphicsPipelineState_setDstColor(this.h, (C.int)(dstColor))
}

func (this *QSGMaterialShader__GraphicsPipelineState) ColorWrite() QSGMaterialShader__GraphicsPipelineState__ColorMaskComponent {
	defer runtime.KeepAlive(this)
	return (QSGMaterialShader__GraphicsPipelineState__ColorMaskComponent)(C.QSGMaterialShader__GraphicsPipelineState_colorWrite(this.h))
}

func (this *QSGMaterialShader__GraphicsPipelineState) SetColorWrite(colorWrite QSGMaterialShader__GraphicsPipelineState__ColorMaskComponent) {
	defer runtime.KeepAlive(this)
	C.QSGMaterialShader__GraphicsPipelineState_setColorWrite(this.h, (C.int)(colorWrite))
}

func (this *QSGMaterialShader__GraphicsPipelineState) BlendConstant() *qt6.QColor {
	defer runtime.KeepAlive(this)
	blendConstant_goptr := qt6.UnsafeNewQColor(unsafe.Pointer(C.QSGMaterialShader__GraphicsPipelineState_blendConstant(this.h)))
	blendConstant_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return blendConstant_goptr
}

func (this *QSGMaterialShader__GraphicsPipelineState) SetBlendConstant(blendConstant qt6.QColor) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(blendConstant)
	C.QSGMaterialShader__GraphicsPipelineState_setBlendConstant(this.h, (*C.QColor)(blendConstant.UnsafePointer()))
}

func (this *QSGMaterialShader__GraphicsPipelineState) CullMode() QSGMaterialShader__GraphicsPipelineState__CullMode {
	defer runtime.KeepAlive(this)
	return (QSGMaterialShader__GraphicsPipelineState__CullMode)(C.QSGMaterialShader__GraphicsPipelineState_cullMode(this.h))
}

func (this *QSGMaterialShader__GraphicsPipelineState) SetCullMode(cullMode QSGMaterialShader__GraphicsPipelineState__CullMode) {
	defer runtime.KeepAlive(this)
	C.QSGMaterialShader__GraphicsPipelineState_setCullMode(this.h, (C.int)(cullMode))
}

func (this *QSGMaterialShader__GraphicsPipelineState) PolygonMode() QSGMaterialShader__GraphicsPipelineState__PolygonMode {
	defer runtime.KeepAlive(this)
	return (QSGMaterialShader__GraphicsPipelineState__PolygonMode)(C.QSGMaterialShader__GraphicsPipelineState_polygonMode(this.h))
}

func (this *QSGMaterialShader__GraphicsPipelineState) SetPolygonMode(polygonMode QSGMaterialShader__GraphicsPipelineState__PolygonMode) {
	defer runtime.KeepAlive(this)
	C.QSGMaterialShader__GraphicsPipelineState_setPolygonMode(this.h, (C.int)(polygonMode))
}

// Delete this object from C++ memory.
func (this *QSGMaterialShader__GraphicsPipelineState) Delete() {
	C.QSGMaterialShader__GraphicsPipelineState_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
func (this *QSGMaterialShader__GraphicsPipelineState) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QSGMaterialShader__GraphicsPipelineState_delete((*C.QSGMaterialShader__GraphicsPipelineState)(gc[0]))
	})
	this.miqtSetGC(gc)
}
