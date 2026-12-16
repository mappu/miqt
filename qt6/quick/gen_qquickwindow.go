package quick

/*

#include "gen_qquickwindow.h"
#include <stdlib.h>

*/
import "C"

import (
	"github.com/mappu/miqt/qt6"
	"github.com/mappu/miqt/qt6/qml"
	"runtime"
	"runtime/cgo"
	"unsafe"
)

type QQuickWindow__CreateTextureOption int

const (
	QQuickWindow__TextureHasAlphaChannel QQuickWindow__CreateTextureOption = 1
	QQuickWindow__TextureHasMipmaps      QQuickWindow__CreateTextureOption = 2
	QQuickWindow__TextureOwnsGLTexture   QQuickWindow__CreateTextureOption = 4
	QQuickWindow__TextureCanUseAtlas     QQuickWindow__CreateTextureOption = 8
	QQuickWindow__TextureIsOpaque        QQuickWindow__CreateTextureOption = 16
)

type QQuickWindow__RenderStage int

const (
	QQuickWindow__BeforeSynchronizingStage QQuickWindow__RenderStage = 0
	QQuickWindow__AfterSynchronizingStage  QQuickWindow__RenderStage = 1
	QQuickWindow__BeforeRenderingStage     QQuickWindow__RenderStage = 2
	QQuickWindow__AfterRenderingStage      QQuickWindow__RenderStage = 3
	QQuickWindow__AfterSwapStage           QQuickWindow__RenderStage = 4
	QQuickWindow__NoStage                  QQuickWindow__RenderStage = 5
)

type QQuickWindow__SceneGraphError int

const (
	QQuickWindow__ContextNotAvailable QQuickWindow__SceneGraphError = 1
)

type QQuickWindow__TextRenderType int

const (
	QQuickWindow__QtTextRendering     QQuickWindow__TextRenderType = 0
	QQuickWindow__NativeTextRendering QQuickWindow__TextRenderType = 1
)

type QQuickWindow struct {
	h  *C.QQuickWindow
	gc *[1]unsafe.Pointer
	*qt6.QWindow
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QQuickWindow) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
}

func (this *QQuickWindow) cPointer() *C.QQuickWindow {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QQuickWindow) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQQuickWindow constructs the type using only CGO pointers.
func newQQuickWindow(h *C.QQuickWindow) *QQuickWindow {
	if h == nil {
		return nil
	}
	var outptr_QWindow *C.QWindow = nil
	C.QQuickWindow_virtbase(h, &outptr_QWindow)

	return &QQuickWindow{h: h,
		QWindow: qt6.UnsafeNewQWindow(unsafe.Pointer(outptr_QWindow))}
}

// UnsafeNewQQuickWindow constructs the type using only unsafe pointers.
func UnsafeNewQQuickWindow(h unsafe.Pointer) *QQuickWindow {
	return newQQuickWindow((*C.QQuickWindow)(h))
}

// NewQQuickWindow constructs a new QQuickWindow object.
func NewQQuickWindow() *QQuickWindow {

	return newQQuickWindow(C.QQuickWindow_new())
}

// NewQQuickWindow2 constructs a new QQuickWindow object.
func NewQQuickWindow2(renderControl *QQuickRenderControl) *QQuickWindow {

	return newQQuickWindow(C.QQuickWindow_new2(renderControl.cPointer()))
}

// NewQQuickWindow3 constructs a new QQuickWindow object.
func NewQQuickWindow3(parent *qt6.QWindow) *QQuickWindow {

	return newQQuickWindow(C.QQuickWindow_new3((*C.QWindow)(parent.UnsafePointer())))
}

func (this *QQuickWindow) MetaObject() *qt6.QMetaObject {
	return qt6.UnsafeNewQMetaObject(unsafe.Pointer(C.QQuickWindow_metaObject(this.h)))
}

func (this *QQuickWindow) Metacast(param1 string) unsafe.Pointer {
	param1_Cstring := C.CString(param1)
	defer C.free(unsafe.Pointer(param1_Cstring))
	return (unsafe.Pointer)(C.QQuickWindow_metacast(this.h, param1_Cstring))
}

func QQuickWindow_Tr(s string) string {
	s_Cstring := C.CString(s)
	defer C.free(unsafe.Pointer(s_Cstring))
	var _ms C.struct_miqt_string = C.QQuickWindow_tr(s_Cstring)
	_ret := C.GoStringN(_ms.data, C.int(int64(_ms.len)))
	C.free(unsafe.Pointer(_ms.data))
	return _ret
}

func (this *QQuickWindow) ContentItem() *QQuickItem {
	return newQQuickItem(C.QQuickWindow_contentItem(this.h))
}

func (this *QQuickWindow) ActiveFocusItem() *QQuickItem {
	return newQQuickItem(C.QQuickWindow_activeFocusItem(this.h))
}

func (this *QQuickWindow) FocusObject() *qt6.QObject {
	return qt6.UnsafeNewQObject(unsafe.Pointer(C.QQuickWindow_focusObject(this.h)))
}

func (this *QQuickWindow) MouseGrabberItem() *QQuickItem {
	return newQQuickItem(C.QQuickWindow_mouseGrabberItem(this.h))
}

func (this *QQuickWindow) GrabWindow() *qt6.QImage {
	_goptr := qt6.UnsafeNewQImage(unsafe.Pointer(C.QQuickWindow_grabWindow(this.h)))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QQuickWindow) SetRenderTarget(target *QQuickRenderTarget) {
	defer runtime.KeepAlive(target)
	C.QQuickWindow_setRenderTarget(this.h, target.cPointer())
}

func (this *QQuickWindow) RenderTarget() *QQuickRenderTarget {
	_goptr := newQQuickRenderTarget(C.QQuickWindow_renderTarget(this.h))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QQuickWindow) GraphicsStateInfo() *QQuickWindow__GraphicsStateInfo {
	return newQQuickWindow__GraphicsStateInfo(C.QQuickWindow_graphicsStateInfo(this.h))
}

func (this *QQuickWindow) BeginExternalCommands() {
	C.QQuickWindow_beginExternalCommands(this.h)
}

func (this *QQuickWindow) EndExternalCommands() {
	C.QQuickWindow_endExternalCommands(this.h)
}

func (this *QQuickWindow) IncubationController() *qml.QQmlIncubationController {
	return qml.UnsafeNewQQmlIncubationController(unsafe.Pointer(C.QQuickWindow_incubationController(this.h)))
}

func (this *QQuickWindow) AccessibleRoot() *qt6.QAccessibleInterface {
	return qt6.UnsafeNewQAccessibleInterface(unsafe.Pointer(C.QQuickWindow_accessibleRoot(this.h)))
}

func (this *QQuickWindow) CreateTextureFromImage(image *qt6.QImage) *QSGTexture {
	defer runtime.KeepAlive(image)
	return newQSGTexture(C.QQuickWindow_createTextureFromImage(this.h, (*C.QImage)(image.UnsafePointer())))
}

func (this *QQuickWindow) CreateTextureFromImage2(image *qt6.QImage, options QQuickWindow__CreateTextureOption) *QSGTexture {
	defer runtime.KeepAlive(image)
	return newQSGTexture(C.QQuickWindow_createTextureFromImage2(this.h, (*C.QImage)(image.UnsafePointer()), (C.int)(options)))
}

func (this *QQuickWindow) SetColor(color *qt6.QColor) {
	defer runtime.KeepAlive(color)
	C.QQuickWindow_setColor(this.h, (*C.QColor)(color.UnsafePointer()))
}

func (this *QQuickWindow) Color() *qt6.QColor {
	_goptr := qt6.UnsafeNewQColor(unsafe.Pointer(C.QQuickWindow_color(this.h)))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func QQuickWindow_HasDefaultAlphaBuffer() bool {
	return (bool)(C.QQuickWindow_hasDefaultAlphaBuffer())
}

func QQuickWindow_SetDefaultAlphaBuffer(useAlpha bool) {
	C.QQuickWindow_setDefaultAlphaBuffer((C.bool)(useAlpha))
}

func (this *QQuickWindow) SetPersistentGraphics(persistent bool) {
	C.QQuickWindow_setPersistentGraphics(this.h, (C.bool)(persistent))
}

func (this *QQuickWindow) IsPersistentGraphics() bool {
	return (bool)(C.QQuickWindow_isPersistentGraphics(this.h))
}

func (this *QQuickWindow) SetPersistentSceneGraph(persistent bool) {
	C.QQuickWindow_setPersistentSceneGraph(this.h, (C.bool)(persistent))
}

func (this *QQuickWindow) IsPersistentSceneGraph() bool {
	return (bool)(C.QQuickWindow_isPersistentSceneGraph(this.h))
}

func (this *QQuickWindow) IsSceneGraphInitialized() bool {
	return (bool)(C.QQuickWindow_isSceneGraphInitialized(this.h))
}

func (this *QQuickWindow) ScheduleRenderJob(job *qt6.QRunnable, schedule QQuickWindow__RenderStage) {
	defer runtime.KeepAlive(job)
	C.QQuickWindow_scheduleRenderJob(this.h, (*C.QRunnable)(job.UnsafePointer()), (C.int)(schedule))
}

func (this *QQuickWindow) EffectiveDevicePixelRatio() float64 {
	return (float64)(C.QQuickWindow_effectiveDevicePixelRatio(this.h))
}

func (this *QQuickWindow) RendererInterface() *QSGRendererInterface {
	return newQSGRendererInterface(C.QQuickWindow_rendererInterface(this.h))
}

func QQuickWindow_SetGraphicsApi(api QSGRendererInterface__GraphicsApi) {
	C.QQuickWindow_setGraphicsApi((C.int)(api))
}

func QQuickWindow_GraphicsApi() QSGRendererInterface__GraphicsApi {
	return (QSGRendererInterface__GraphicsApi)(C.QQuickWindow_graphicsApi())
}

func QQuickWindow_SetSceneGraphBackend(backend string) {
	backend_ms := C.struct_miqt_string{}
	backend_ms.data = C.CString(backend)
	backend_ms.len = C.size_t(len(backend))
	defer C.free(unsafe.Pointer(backend_ms.data))
	C.QQuickWindow_setSceneGraphBackend(backend_ms)
}

func QQuickWindow_SceneGraphBackend() string {
	var _ms C.struct_miqt_string = C.QQuickWindow_sceneGraphBackend()
	_ret := C.GoStringN(_ms.data, C.int(int64(_ms.len)))
	C.free(unsafe.Pointer(_ms.data))
	return _ret
}

func (this *QQuickWindow) SetGraphicsDevice(device *QQuickGraphicsDevice) {
	defer runtime.KeepAlive(device)
	C.QQuickWindow_setGraphicsDevice(this.h, device.cPointer())
}

func (this *QQuickWindow) GraphicsDevice() *QQuickGraphicsDevice {
	_goptr := newQQuickGraphicsDevice(C.QQuickWindow_graphicsDevice(this.h))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QQuickWindow) SetGraphicsConfiguration(config *QQuickGraphicsConfiguration) {
	defer runtime.KeepAlive(config)
	C.QQuickWindow_setGraphicsConfiguration(this.h, config.cPointer())
}

func (this *QQuickWindow) GraphicsConfiguration() *QQuickGraphicsConfiguration {
	_goptr := newQQuickGraphicsConfiguration(C.QQuickWindow_graphicsConfiguration(this.h))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QQuickWindow) CreateRectangleNode() *QSGRectangleNode {
	return newQSGRectangleNode(C.QQuickWindow_createRectangleNode(this.h))
}

func (this *QQuickWindow) CreateImageNode() *QSGImageNode {
	return newQSGImageNode(C.QQuickWindow_createImageNode(this.h))
}

func (this *QQuickWindow) CreateNinePatchNode() *QSGNinePatchNode {
	return newQSGNinePatchNode(C.QQuickWindow_createNinePatchNode(this.h))
}

func QQuickWindow_TextRenderType() QQuickWindow__TextRenderType {
	return (QQuickWindow__TextRenderType)(C.QQuickWindow_textRenderType())
}

func QQuickWindow_SetTextRenderType(renderType QQuickWindow__TextRenderType) {
	C.QQuickWindow_setTextRenderType((C.int)(renderType))
}

func (this *QQuickWindow) FrameSwapped() {
	C.QQuickWindow_frameSwapped(this.h)
}
func (this *QQuickWindow) OnFrameSwapped(slot func()) {
	C.QQuickWindow_connect_frameSwapped(this.h, C.intptr_t(cgo.NewHandle(slot)))
}

//export miqt_exec_callback_QQuickWindow_frameSwapped
func miqt_exec_callback_QQuickWindow_frameSwapped(cb C.intptr_t) {
	gofunc, ok := cgo.Handle(cb).Value().(func())
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	gofunc()
}

func (this *QQuickWindow) SceneGraphInitialized() {
	C.QQuickWindow_sceneGraphInitialized(this.h)
}
func (this *QQuickWindow) OnSceneGraphInitialized(slot func()) {
	C.QQuickWindow_connect_sceneGraphInitialized(this.h, C.intptr_t(cgo.NewHandle(slot)))
}

//export miqt_exec_callback_QQuickWindow_sceneGraphInitialized
func miqt_exec_callback_QQuickWindow_sceneGraphInitialized(cb C.intptr_t) {
	gofunc, ok := cgo.Handle(cb).Value().(func())
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	gofunc()
}

func (this *QQuickWindow) SceneGraphInvalidated() {
	C.QQuickWindow_sceneGraphInvalidated(this.h)
}
func (this *QQuickWindow) OnSceneGraphInvalidated(slot func()) {
	C.QQuickWindow_connect_sceneGraphInvalidated(this.h, C.intptr_t(cgo.NewHandle(slot)))
}

//export miqt_exec_callback_QQuickWindow_sceneGraphInvalidated
func miqt_exec_callback_QQuickWindow_sceneGraphInvalidated(cb C.intptr_t) {
	gofunc, ok := cgo.Handle(cb).Value().(func())
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	gofunc()
}

func (this *QQuickWindow) BeforeSynchronizing() {
	C.QQuickWindow_beforeSynchronizing(this.h)
}
func (this *QQuickWindow) OnBeforeSynchronizing(slot func()) {
	C.QQuickWindow_connect_beforeSynchronizing(this.h, C.intptr_t(cgo.NewHandle(slot)))
}

//export miqt_exec_callback_QQuickWindow_beforeSynchronizing
func miqt_exec_callback_QQuickWindow_beforeSynchronizing(cb C.intptr_t) {
	gofunc, ok := cgo.Handle(cb).Value().(func())
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	gofunc()
}

func (this *QQuickWindow) AfterSynchronizing() {
	C.QQuickWindow_afterSynchronizing(this.h)
}
func (this *QQuickWindow) OnAfterSynchronizing(slot func()) {
	C.QQuickWindow_connect_afterSynchronizing(this.h, C.intptr_t(cgo.NewHandle(slot)))
}

//export miqt_exec_callback_QQuickWindow_afterSynchronizing
func miqt_exec_callback_QQuickWindow_afterSynchronizing(cb C.intptr_t) {
	gofunc, ok := cgo.Handle(cb).Value().(func())
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	gofunc()
}

func (this *QQuickWindow) BeforeRendering() {
	C.QQuickWindow_beforeRendering(this.h)
}
func (this *QQuickWindow) OnBeforeRendering(slot func()) {
	C.QQuickWindow_connect_beforeRendering(this.h, C.intptr_t(cgo.NewHandle(slot)))
}

//export miqt_exec_callback_QQuickWindow_beforeRendering
func miqt_exec_callback_QQuickWindow_beforeRendering(cb C.intptr_t) {
	gofunc, ok := cgo.Handle(cb).Value().(func())
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	gofunc()
}

func (this *QQuickWindow) AfterRendering() {
	C.QQuickWindow_afterRendering(this.h)
}
func (this *QQuickWindow) OnAfterRendering(slot func()) {
	C.QQuickWindow_connect_afterRendering(this.h, C.intptr_t(cgo.NewHandle(slot)))
}

//export miqt_exec_callback_QQuickWindow_afterRendering
func miqt_exec_callback_QQuickWindow_afterRendering(cb C.intptr_t) {
	gofunc, ok := cgo.Handle(cb).Value().(func())
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	gofunc()
}

func (this *QQuickWindow) AfterAnimating() {
	C.QQuickWindow_afterAnimating(this.h)
}
func (this *QQuickWindow) OnAfterAnimating(slot func()) {
	C.QQuickWindow_connect_afterAnimating(this.h, C.intptr_t(cgo.NewHandle(slot)))
}

//export miqt_exec_callback_QQuickWindow_afterAnimating
func miqt_exec_callback_QQuickWindow_afterAnimating(cb C.intptr_t) {
	gofunc, ok := cgo.Handle(cb).Value().(func())
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	gofunc()
}

func (this *QQuickWindow) SceneGraphAboutToStop() {
	C.QQuickWindow_sceneGraphAboutToStop(this.h)
}
func (this *QQuickWindow) OnSceneGraphAboutToStop(slot func()) {
	C.QQuickWindow_connect_sceneGraphAboutToStop(this.h, C.intptr_t(cgo.NewHandle(slot)))
}

//export miqt_exec_callback_QQuickWindow_sceneGraphAboutToStop
func miqt_exec_callback_QQuickWindow_sceneGraphAboutToStop(cb C.intptr_t) {
	gofunc, ok := cgo.Handle(cb).Value().(func())
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	gofunc()
}

func (this *QQuickWindow) ColorChanged(param1 *qt6.QColor) {
	defer runtime.KeepAlive(param1)
	C.QQuickWindow_colorChanged(this.h, (*C.QColor)(param1.UnsafePointer()))
}
func (this *QQuickWindow) OnColorChanged(slot func(param1 *qt6.QColor)) {
	C.QQuickWindow_connect_colorChanged(this.h, C.intptr_t(cgo.NewHandle(slot)))
}

//export miqt_exec_callback_QQuickWindow_colorChanged
func miqt_exec_callback_QQuickWindow_colorChanged(cb C.intptr_t, param1 *C.QColor) {
	gofunc, ok := cgo.Handle(cb).Value().(func(param1 *qt6.QColor))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQColor(unsafe.Pointer(param1))

	gofunc(slotval1)
}

func (this *QQuickWindow) ActiveFocusItemChanged() {
	C.QQuickWindow_activeFocusItemChanged(this.h)
}
func (this *QQuickWindow) OnActiveFocusItemChanged(slot func()) {
	C.QQuickWindow_connect_activeFocusItemChanged(this.h, C.intptr_t(cgo.NewHandle(slot)))
}

//export miqt_exec_callback_QQuickWindow_activeFocusItemChanged
func miqt_exec_callback_QQuickWindow_activeFocusItemChanged(cb C.intptr_t) {
	gofunc, ok := cgo.Handle(cb).Value().(func())
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	gofunc()
}

func (this *QQuickWindow) SceneGraphError(error QQuickWindow__SceneGraphError, message string) {
	message_ms := C.struct_miqt_string{}
	message_ms.data = C.CString(message)
	message_ms.len = C.size_t(len(message))
	defer C.free(unsafe.Pointer(message_ms.data))
	C.QQuickWindow_sceneGraphError(this.h, (C.int)(error), message_ms)
}
func (this *QQuickWindow) OnSceneGraphError(slot func(error QQuickWindow__SceneGraphError, message string)) {
	C.QQuickWindow_connect_sceneGraphError(this.h, C.intptr_t(cgo.NewHandle(slot)))
}

//export miqt_exec_callback_QQuickWindow_sceneGraphError
func miqt_exec_callback_QQuickWindow_sceneGraphError(cb C.intptr_t, error C.int, message C.struct_miqt_string) {
	gofunc, ok := cgo.Handle(cb).Value().(func(error QQuickWindow__SceneGraphError, message string))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := (QQuickWindow__SceneGraphError)(error)

	var message_ms C.struct_miqt_string = message
	message_ret := C.GoStringN(message_ms.data, C.int(int64(message_ms.len)))
	C.free(unsafe.Pointer(message_ms.data))
	slotval2 := message_ret

	gofunc(slotval1, slotval2)
}

func (this *QQuickWindow) BeforeRenderPassRecording() {
	C.QQuickWindow_beforeRenderPassRecording(this.h)
}
func (this *QQuickWindow) OnBeforeRenderPassRecording(slot func()) {
	C.QQuickWindow_connect_beforeRenderPassRecording(this.h, C.intptr_t(cgo.NewHandle(slot)))
}

//export miqt_exec_callback_QQuickWindow_beforeRenderPassRecording
func miqt_exec_callback_QQuickWindow_beforeRenderPassRecording(cb C.intptr_t) {
	gofunc, ok := cgo.Handle(cb).Value().(func())
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	gofunc()
}

func (this *QQuickWindow) AfterRenderPassRecording() {
	C.QQuickWindow_afterRenderPassRecording(this.h)
}
func (this *QQuickWindow) OnAfterRenderPassRecording(slot func()) {
	C.QQuickWindow_connect_afterRenderPassRecording(this.h, C.intptr_t(cgo.NewHandle(slot)))
}

//export miqt_exec_callback_QQuickWindow_afterRenderPassRecording
func miqt_exec_callback_QQuickWindow_afterRenderPassRecording(cb C.intptr_t) {
	gofunc, ok := cgo.Handle(cb).Value().(func())
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	gofunc()
}

func (this *QQuickWindow) PaletteChanged() {
	C.QQuickWindow_paletteChanged(this.h)
}
func (this *QQuickWindow) OnPaletteChanged(slot func()) {
	C.QQuickWindow_connect_paletteChanged(this.h, C.intptr_t(cgo.NewHandle(slot)))
}

//export miqt_exec_callback_QQuickWindow_paletteChanged
func miqt_exec_callback_QQuickWindow_paletteChanged(cb C.intptr_t) {
	gofunc, ok := cgo.Handle(cb).Value().(func())
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	gofunc()
}

func (this *QQuickWindow) PaletteCreated() {
	C.QQuickWindow_paletteCreated(this.h)
}
func (this *QQuickWindow) OnPaletteCreated(slot func()) {
	C.QQuickWindow_connect_paletteCreated(this.h, C.intptr_t(cgo.NewHandle(slot)))
}

//export miqt_exec_callback_QQuickWindow_paletteCreated
func miqt_exec_callback_QQuickWindow_paletteCreated(cb C.intptr_t) {
	gofunc, ok := cgo.Handle(cb).Value().(func())
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	gofunc()
}

func (this *QQuickWindow) BeforeFrameBegin() {
	C.QQuickWindow_beforeFrameBegin(this.h)
}
func (this *QQuickWindow) OnBeforeFrameBegin(slot func()) {
	C.QQuickWindow_connect_beforeFrameBegin(this.h, C.intptr_t(cgo.NewHandle(slot)))
}

//export miqt_exec_callback_QQuickWindow_beforeFrameBegin
func miqt_exec_callback_QQuickWindow_beforeFrameBegin(cb C.intptr_t) {
	gofunc, ok := cgo.Handle(cb).Value().(func())
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	gofunc()
}

func (this *QQuickWindow) AfterFrameEnd() {
	C.QQuickWindow_afterFrameEnd(this.h)
}
func (this *QQuickWindow) OnAfterFrameEnd(slot func()) {
	C.QQuickWindow_connect_afterFrameEnd(this.h, C.intptr_t(cgo.NewHandle(slot)))
}

//export miqt_exec_callback_QQuickWindow_afterFrameEnd
func miqt_exec_callback_QQuickWindow_afterFrameEnd(cb C.intptr_t) {
	gofunc, ok := cgo.Handle(cb).Value().(func())
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	gofunc()
}

func (this *QQuickWindow) Update() {
	C.QQuickWindow_update(this.h)
}

func (this *QQuickWindow) ReleaseResources() {
	C.QQuickWindow_releaseResources(this.h)
}

func QQuickWindow_Tr2(s string, c string) string {
	s_Cstring := C.CString(s)
	defer C.free(unsafe.Pointer(s_Cstring))
	c_Cstring := C.CString(c)
	defer C.free(unsafe.Pointer(c_Cstring))
	var _ms C.struct_miqt_string = C.QQuickWindow_tr2(s_Cstring, c_Cstring)
	_ret := C.GoStringN(_ms.data, C.int(int64(_ms.len)))
	C.free(unsafe.Pointer(_ms.data))
	return _ret
}

func QQuickWindow_Tr3(s string, c string, n int) string {
	s_Cstring := C.CString(s)
	defer C.free(unsafe.Pointer(s_Cstring))
	c_Cstring := C.CString(c)
	defer C.free(unsafe.Pointer(c_Cstring))
	var _ms C.struct_miqt_string = C.QQuickWindow_tr3(s_Cstring, c_Cstring, (C.int)(n))
	_ret := C.GoStringN(_ms.data, C.int(int64(_ms.len)))
	C.free(unsafe.Pointer(_ms.data))
	return _ret
}

// ResolveInterface can only be called from a QQuickWindow that was directly constructed.
func (this *QQuickWindow) ResolveInterface(name string, revision int) unsafe.Pointer {
	name_Cstring := C.CString(name)
	defer C.free(unsafe.Pointer(name_Cstring))

	var _dynamic_cast_ok C.bool = false
	_method_ret := (unsafe.Pointer)(C.QQuickWindow_protectedbase_resolveInterface(&_dynamic_cast_ok, unsafe.Pointer(this.h), name_Cstring, (C.int)(revision)))

	if !_dynamic_cast_ok {
		panic("miqt: can only call protected methods for directly constructed types")
	}

	return _method_ret

}

// Sender can only be called from a QQuickWindow that was directly constructed.
func (this *QQuickWindow) Sender() *qt6.QObject {

	var _dynamic_cast_ok C.bool = false
	_method_ret := qt6.UnsafeNewQObject(unsafe.Pointer(C.QQuickWindow_protectedbase_sender(&_dynamic_cast_ok, unsafe.Pointer(this.h))))

	if !_dynamic_cast_ok {
		panic("miqt: can only call protected methods for directly constructed types")
	}

	return _method_ret

}

// SenderSignalIndex can only be called from a QQuickWindow that was directly constructed.
func (this *QQuickWindow) SenderSignalIndex() int {

	var _dynamic_cast_ok C.bool = false
	_method_ret := (int)(C.QQuickWindow_protectedbase_senderSignalIndex(&_dynamic_cast_ok, unsafe.Pointer(this.h)))

	if !_dynamic_cast_ok {
		panic("miqt: can only call protected methods for directly constructed types")
	}

	return _method_ret

}

// Receivers can only be called from a QQuickWindow that was directly constructed.
func (this *QQuickWindow) Receivers(signal string) int {
	signal_Cstring := C.CString(signal)
	defer C.free(unsafe.Pointer(signal_Cstring))

	var _dynamic_cast_ok C.bool = false
	_method_ret := (int)(C.QQuickWindow_protectedbase_receivers(&_dynamic_cast_ok, unsafe.Pointer(this.h), signal_Cstring))

	if !_dynamic_cast_ok {
		panic("miqt: can only call protected methods for directly constructed types")
	}

	return _method_ret

}

// IsSignalConnected can only be called from a QQuickWindow that was directly constructed.
func (this *QQuickWindow) IsSignalConnected(signal *qt6.QMetaMethod) bool {
	defer runtime.KeepAlive(signal)

	var _dynamic_cast_ok C.bool = false
	_method_ret := (bool)(C.QQuickWindow_protectedbase_isSignalConnected(&_dynamic_cast_ok, unsafe.Pointer(this.h), (*C.QMetaMethod)(signal.UnsafePointer())))

	if !_dynamic_cast_ok {
		panic("miqt: can only call protected methods for directly constructed types")
	}

	return _method_ret

}

func (this *QQuickWindow) callVirtualBase_FocusObject() *qt6.QObject {

	return qt6.UnsafeNewQObject(unsafe.Pointer(C.QQuickWindow_virtualbase_focusObject(unsafe.Pointer(this.h))))

}
func (this *QQuickWindow) OnFocusObject(slot func(super func() *qt6.QObject) *qt6.QObject) {
	ok := C.QQuickWindow_override_virtual_focusObject(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWindow_focusObject
func miqt_exec_callback_QQuickWindow_focusObject(self *C.QQuickWindow, cb C.intptr_t) *C.QObject {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func() *qt6.QObject) *qt6.QObject)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc((&QQuickWindow{h: self}).callVirtualBase_FocusObject)

	return (*C.QObject)(virtualReturn.UnsafePointer())

}

func (this *QQuickWindow) callVirtualBase_AccessibleRoot() *qt6.QAccessibleInterface {

	return qt6.UnsafeNewQAccessibleInterface(unsafe.Pointer(C.QQuickWindow_virtualbase_accessibleRoot(unsafe.Pointer(this.h))))

}
func (this *QQuickWindow) OnAccessibleRoot(slot func(super func() *qt6.QAccessibleInterface) *qt6.QAccessibleInterface) {
	ok := C.QQuickWindow_override_virtual_accessibleRoot(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWindow_accessibleRoot
func miqt_exec_callback_QQuickWindow_accessibleRoot(self *C.QQuickWindow, cb C.intptr_t) *C.QAccessibleInterface {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func() *qt6.QAccessibleInterface) *qt6.QAccessibleInterface)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc((&QQuickWindow{h: self}).callVirtualBase_AccessibleRoot)
	defer runtime.KeepAlive(virtualReturn)

	return (*C.QAccessibleInterface)(virtualReturn.UnsafePointer())

}

func (this *QQuickWindow) callVirtualBase_ExposeEvent(param1 *qt6.QExposeEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickWindow_virtualbase_exposeEvent(unsafe.Pointer(this.h), (*C.QExposeEvent)(param1.UnsafePointer()))

}
func (this *QQuickWindow) OnExposeEvent(slot func(super func(param1 *qt6.QExposeEvent), param1 *qt6.QExposeEvent)) {
	ok := C.QQuickWindow_override_virtual_exposeEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWindow_exposeEvent
func miqt_exec_callback_QQuickWindow_exposeEvent(self *C.QQuickWindow, cb C.intptr_t, param1 *C.QExposeEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QExposeEvent), param1 *qt6.QExposeEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQExposeEvent(unsafe.Pointer(param1))

	gofunc((&QQuickWindow{h: self}).callVirtualBase_ExposeEvent, slotval1)

}

func (this *QQuickWindow) callVirtualBase_ResizeEvent(param1 *qt6.QResizeEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickWindow_virtualbase_resizeEvent(unsafe.Pointer(this.h), (*C.QResizeEvent)(param1.UnsafePointer()))

}
func (this *QQuickWindow) OnResizeEvent(slot func(super func(param1 *qt6.QResizeEvent), param1 *qt6.QResizeEvent)) {
	ok := C.QQuickWindow_override_virtual_resizeEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWindow_resizeEvent
func miqt_exec_callback_QQuickWindow_resizeEvent(self *C.QQuickWindow, cb C.intptr_t, param1 *C.QResizeEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QResizeEvent), param1 *qt6.QResizeEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQResizeEvent(unsafe.Pointer(param1))

	gofunc((&QQuickWindow{h: self}).callVirtualBase_ResizeEvent, slotval1)

}

func (this *QQuickWindow) callVirtualBase_ShowEvent(param1 *qt6.QShowEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickWindow_virtualbase_showEvent(unsafe.Pointer(this.h), (*C.QShowEvent)(param1.UnsafePointer()))

}
func (this *QQuickWindow) OnShowEvent(slot func(super func(param1 *qt6.QShowEvent), param1 *qt6.QShowEvent)) {
	ok := C.QQuickWindow_override_virtual_showEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWindow_showEvent
func miqt_exec_callback_QQuickWindow_showEvent(self *C.QQuickWindow, cb C.intptr_t, param1 *C.QShowEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QShowEvent), param1 *qt6.QShowEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQShowEvent(unsafe.Pointer(param1))

	gofunc((&QQuickWindow{h: self}).callVirtualBase_ShowEvent, slotval1)

}

func (this *QQuickWindow) callVirtualBase_HideEvent(param1 *qt6.QHideEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickWindow_virtualbase_hideEvent(unsafe.Pointer(this.h), (*C.QHideEvent)(param1.UnsafePointer()))

}
func (this *QQuickWindow) OnHideEvent(slot func(super func(param1 *qt6.QHideEvent), param1 *qt6.QHideEvent)) {
	ok := C.QQuickWindow_override_virtual_hideEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWindow_hideEvent
func miqt_exec_callback_QQuickWindow_hideEvent(self *C.QQuickWindow, cb C.intptr_t, param1 *C.QHideEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QHideEvent), param1 *qt6.QHideEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQHideEvent(unsafe.Pointer(param1))

	gofunc((&QQuickWindow{h: self}).callVirtualBase_HideEvent, slotval1)

}

func (this *QQuickWindow) callVirtualBase_CloseEvent(param1 *qt6.QCloseEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickWindow_virtualbase_closeEvent(unsafe.Pointer(this.h), (*C.QCloseEvent)(param1.UnsafePointer()))

}
func (this *QQuickWindow) OnCloseEvent(slot func(super func(param1 *qt6.QCloseEvent), param1 *qt6.QCloseEvent)) {
	ok := C.QQuickWindow_override_virtual_closeEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWindow_closeEvent
func miqt_exec_callback_QQuickWindow_closeEvent(self *C.QQuickWindow, cb C.intptr_t, param1 *C.QCloseEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QCloseEvent), param1 *qt6.QCloseEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQCloseEvent(unsafe.Pointer(param1))

	gofunc((&QQuickWindow{h: self}).callVirtualBase_CloseEvent, slotval1)

}

func (this *QQuickWindow) callVirtualBase_FocusInEvent(param1 *qt6.QFocusEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickWindow_virtualbase_focusInEvent(unsafe.Pointer(this.h), (*C.QFocusEvent)(param1.UnsafePointer()))

}
func (this *QQuickWindow) OnFocusInEvent(slot func(super func(param1 *qt6.QFocusEvent), param1 *qt6.QFocusEvent)) {
	ok := C.QQuickWindow_override_virtual_focusInEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWindow_focusInEvent
func miqt_exec_callback_QQuickWindow_focusInEvent(self *C.QQuickWindow, cb C.intptr_t, param1 *C.QFocusEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QFocusEvent), param1 *qt6.QFocusEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQFocusEvent(unsafe.Pointer(param1))

	gofunc((&QQuickWindow{h: self}).callVirtualBase_FocusInEvent, slotval1)

}

func (this *QQuickWindow) callVirtualBase_FocusOutEvent(param1 *qt6.QFocusEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickWindow_virtualbase_focusOutEvent(unsafe.Pointer(this.h), (*C.QFocusEvent)(param1.UnsafePointer()))

}
func (this *QQuickWindow) OnFocusOutEvent(slot func(super func(param1 *qt6.QFocusEvent), param1 *qt6.QFocusEvent)) {
	ok := C.QQuickWindow_override_virtual_focusOutEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWindow_focusOutEvent
func miqt_exec_callback_QQuickWindow_focusOutEvent(self *C.QQuickWindow, cb C.intptr_t, param1 *C.QFocusEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QFocusEvent), param1 *qt6.QFocusEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQFocusEvent(unsafe.Pointer(param1))

	gofunc((&QQuickWindow{h: self}).callVirtualBase_FocusOutEvent, slotval1)

}

func (this *QQuickWindow) callVirtualBase_Event(param1 *qt6.QEvent) bool {
	defer runtime.KeepAlive(param1)

	return (bool)(C.QQuickWindow_virtualbase_event(unsafe.Pointer(this.h), (*C.QEvent)(param1.UnsafePointer())))

}
func (this *QQuickWindow) OnEvent(slot func(super func(param1 *qt6.QEvent) bool, param1 *qt6.QEvent) bool) {
	ok := C.QQuickWindow_override_virtual_event(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWindow_event
func miqt_exec_callback_QQuickWindow_event(self *C.QQuickWindow, cb C.intptr_t, param1 *C.QEvent) C.bool {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QEvent) bool, param1 *qt6.QEvent) bool)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQEvent(unsafe.Pointer(param1))

	virtualReturn := gofunc((&QQuickWindow{h: self}).callVirtualBase_Event, slotval1)

	return (C.bool)(virtualReturn)

}

func (this *QQuickWindow) callVirtualBase_KeyPressEvent(param1 *qt6.QKeyEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickWindow_virtualbase_keyPressEvent(unsafe.Pointer(this.h), (*C.QKeyEvent)(param1.UnsafePointer()))

}
func (this *QQuickWindow) OnKeyPressEvent(slot func(super func(param1 *qt6.QKeyEvent), param1 *qt6.QKeyEvent)) {
	ok := C.QQuickWindow_override_virtual_keyPressEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWindow_keyPressEvent
func miqt_exec_callback_QQuickWindow_keyPressEvent(self *C.QQuickWindow, cb C.intptr_t, param1 *C.QKeyEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QKeyEvent), param1 *qt6.QKeyEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQKeyEvent(unsafe.Pointer(param1))

	gofunc((&QQuickWindow{h: self}).callVirtualBase_KeyPressEvent, slotval1)

}

func (this *QQuickWindow) callVirtualBase_KeyReleaseEvent(param1 *qt6.QKeyEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickWindow_virtualbase_keyReleaseEvent(unsafe.Pointer(this.h), (*C.QKeyEvent)(param1.UnsafePointer()))

}
func (this *QQuickWindow) OnKeyReleaseEvent(slot func(super func(param1 *qt6.QKeyEvent), param1 *qt6.QKeyEvent)) {
	ok := C.QQuickWindow_override_virtual_keyReleaseEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWindow_keyReleaseEvent
func miqt_exec_callback_QQuickWindow_keyReleaseEvent(self *C.QQuickWindow, cb C.intptr_t, param1 *C.QKeyEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QKeyEvent), param1 *qt6.QKeyEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQKeyEvent(unsafe.Pointer(param1))

	gofunc((&QQuickWindow{h: self}).callVirtualBase_KeyReleaseEvent, slotval1)

}

func (this *QQuickWindow) callVirtualBase_MousePressEvent(param1 *qt6.QMouseEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickWindow_virtualbase_mousePressEvent(unsafe.Pointer(this.h), (*C.QMouseEvent)(param1.UnsafePointer()))

}
func (this *QQuickWindow) OnMousePressEvent(slot func(super func(param1 *qt6.QMouseEvent), param1 *qt6.QMouseEvent)) {
	ok := C.QQuickWindow_override_virtual_mousePressEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWindow_mousePressEvent
func miqt_exec_callback_QQuickWindow_mousePressEvent(self *C.QQuickWindow, cb C.intptr_t, param1 *C.QMouseEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QMouseEvent), param1 *qt6.QMouseEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQMouseEvent(unsafe.Pointer(param1))

	gofunc((&QQuickWindow{h: self}).callVirtualBase_MousePressEvent, slotval1)

}

func (this *QQuickWindow) callVirtualBase_MouseReleaseEvent(param1 *qt6.QMouseEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickWindow_virtualbase_mouseReleaseEvent(unsafe.Pointer(this.h), (*C.QMouseEvent)(param1.UnsafePointer()))

}
func (this *QQuickWindow) OnMouseReleaseEvent(slot func(super func(param1 *qt6.QMouseEvent), param1 *qt6.QMouseEvent)) {
	ok := C.QQuickWindow_override_virtual_mouseReleaseEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWindow_mouseReleaseEvent
func miqt_exec_callback_QQuickWindow_mouseReleaseEvent(self *C.QQuickWindow, cb C.intptr_t, param1 *C.QMouseEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QMouseEvent), param1 *qt6.QMouseEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQMouseEvent(unsafe.Pointer(param1))

	gofunc((&QQuickWindow{h: self}).callVirtualBase_MouseReleaseEvent, slotval1)

}

func (this *QQuickWindow) callVirtualBase_MouseDoubleClickEvent(param1 *qt6.QMouseEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickWindow_virtualbase_mouseDoubleClickEvent(unsafe.Pointer(this.h), (*C.QMouseEvent)(param1.UnsafePointer()))

}
func (this *QQuickWindow) OnMouseDoubleClickEvent(slot func(super func(param1 *qt6.QMouseEvent), param1 *qt6.QMouseEvent)) {
	ok := C.QQuickWindow_override_virtual_mouseDoubleClickEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWindow_mouseDoubleClickEvent
func miqt_exec_callback_QQuickWindow_mouseDoubleClickEvent(self *C.QQuickWindow, cb C.intptr_t, param1 *C.QMouseEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QMouseEvent), param1 *qt6.QMouseEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQMouseEvent(unsafe.Pointer(param1))

	gofunc((&QQuickWindow{h: self}).callVirtualBase_MouseDoubleClickEvent, slotval1)

}

func (this *QQuickWindow) callVirtualBase_MouseMoveEvent(param1 *qt6.QMouseEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickWindow_virtualbase_mouseMoveEvent(unsafe.Pointer(this.h), (*C.QMouseEvent)(param1.UnsafePointer()))

}
func (this *QQuickWindow) OnMouseMoveEvent(slot func(super func(param1 *qt6.QMouseEvent), param1 *qt6.QMouseEvent)) {
	ok := C.QQuickWindow_override_virtual_mouseMoveEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWindow_mouseMoveEvent
func miqt_exec_callback_QQuickWindow_mouseMoveEvent(self *C.QQuickWindow, cb C.intptr_t, param1 *C.QMouseEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QMouseEvent), param1 *qt6.QMouseEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQMouseEvent(unsafe.Pointer(param1))

	gofunc((&QQuickWindow{h: self}).callVirtualBase_MouseMoveEvent, slotval1)

}

func (this *QQuickWindow) callVirtualBase_WheelEvent(param1 *qt6.QWheelEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickWindow_virtualbase_wheelEvent(unsafe.Pointer(this.h), (*C.QWheelEvent)(param1.UnsafePointer()))

}
func (this *QQuickWindow) OnWheelEvent(slot func(super func(param1 *qt6.QWheelEvent), param1 *qt6.QWheelEvent)) {
	ok := C.QQuickWindow_override_virtual_wheelEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWindow_wheelEvent
func miqt_exec_callback_QQuickWindow_wheelEvent(self *C.QQuickWindow, cb C.intptr_t, param1 *C.QWheelEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QWheelEvent), param1 *qt6.QWheelEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQWheelEvent(unsafe.Pointer(param1))

	gofunc((&QQuickWindow{h: self}).callVirtualBase_WheelEvent, slotval1)

}

func (this *QQuickWindow) callVirtualBase_TabletEvent(param1 *qt6.QTabletEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickWindow_virtualbase_tabletEvent(unsafe.Pointer(this.h), (*C.QTabletEvent)(param1.UnsafePointer()))

}
func (this *QQuickWindow) OnTabletEvent(slot func(super func(param1 *qt6.QTabletEvent), param1 *qt6.QTabletEvent)) {
	ok := C.QQuickWindow_override_virtual_tabletEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWindow_tabletEvent
func miqt_exec_callback_QQuickWindow_tabletEvent(self *C.QQuickWindow, cb C.intptr_t, param1 *C.QTabletEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QTabletEvent), param1 *qt6.QTabletEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQTabletEvent(unsafe.Pointer(param1))

	gofunc((&QQuickWindow{h: self}).callVirtualBase_TabletEvent, slotval1)

}

func (this *QQuickWindow) callVirtualBase_SurfaceType() qt6.QSurface__SurfaceType {

	return (qt6.QSurface__SurfaceType)(C.QQuickWindow_virtualbase_surfaceType(unsafe.Pointer(this.h)))

}
func (this *QQuickWindow) OnSurfaceType(slot func(super func() qt6.QSurface__SurfaceType) qt6.QSurface__SurfaceType) {
	ok := C.QQuickWindow_override_virtual_surfaceType(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWindow_surfaceType
func miqt_exec_callback_QQuickWindow_surfaceType(self *C.QQuickWindow, cb C.intptr_t) C.int {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func() qt6.QSurface__SurfaceType) qt6.QSurface__SurfaceType)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc((&QQuickWindow{h: self}).callVirtualBase_SurfaceType)

	return (C.int)(virtualReturn)

}

func (this *QQuickWindow) callVirtualBase_Format() *qt6.QSurfaceFormat {

	_goptr := qt6.UnsafeNewQSurfaceFormat(unsafe.Pointer(C.QQuickWindow_virtualbase_format(unsafe.Pointer(this.h))))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr

}
func (this *QQuickWindow) OnFormat(slot func(super func() *qt6.QSurfaceFormat) *qt6.QSurfaceFormat) {
	ok := C.QQuickWindow_override_virtual_format(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWindow_format
func miqt_exec_callback_QQuickWindow_format(self *C.QQuickWindow, cb C.intptr_t) *C.QSurfaceFormat {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func() *qt6.QSurfaceFormat) *qt6.QSurfaceFormat)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc((&QQuickWindow{h: self}).callVirtualBase_Format)
	defer runtime.KeepAlive(virtualReturn)

	return C.QQuickWindow_virtualreturncopy_QSurfaceFormat((*C.QSurfaceFormat)(virtualReturn.UnsafePointer()))

}

func (this *QQuickWindow) callVirtualBase_Size() *qt6.QSize {

	_goptr := qt6.UnsafeNewQSize(unsafe.Pointer(C.QQuickWindow_virtualbase_size(unsafe.Pointer(this.h))))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr

}
func (this *QQuickWindow) OnSize(slot func(super func() *qt6.QSize) *qt6.QSize) {
	ok := C.QQuickWindow_override_virtual_size(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWindow_size
func miqt_exec_callback_QQuickWindow_size(self *C.QQuickWindow, cb C.intptr_t) *C.QSize {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func() *qt6.QSize) *qt6.QSize)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	virtualReturn := gofunc((&QQuickWindow{h: self}).callVirtualBase_Size)
	defer runtime.KeepAlive(virtualReturn)

	return C.QQuickWindow_virtualreturncopy_QSize((*C.QSize)(virtualReturn.UnsafePointer()))

}

func (this *QQuickWindow) callVirtualBase_PaintEvent(param1 *qt6.QPaintEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickWindow_virtualbase_paintEvent(unsafe.Pointer(this.h), (*C.QPaintEvent)(param1.UnsafePointer()))

}
func (this *QQuickWindow) OnPaintEvent(slot func(super func(param1 *qt6.QPaintEvent), param1 *qt6.QPaintEvent)) {
	ok := C.QQuickWindow_override_virtual_paintEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWindow_paintEvent
func miqt_exec_callback_QQuickWindow_paintEvent(self *C.QQuickWindow, cb C.intptr_t, param1 *C.QPaintEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QPaintEvent), param1 *qt6.QPaintEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQPaintEvent(unsafe.Pointer(param1))

	gofunc((&QQuickWindow{h: self}).callVirtualBase_PaintEvent, slotval1)

}

func (this *QQuickWindow) callVirtualBase_MoveEvent(param1 *qt6.QMoveEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickWindow_virtualbase_moveEvent(unsafe.Pointer(this.h), (*C.QMoveEvent)(param1.UnsafePointer()))

}
func (this *QQuickWindow) OnMoveEvent(slot func(super func(param1 *qt6.QMoveEvent), param1 *qt6.QMoveEvent)) {
	ok := C.QQuickWindow_override_virtual_moveEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWindow_moveEvent
func miqt_exec_callback_QQuickWindow_moveEvent(self *C.QQuickWindow, cb C.intptr_t, param1 *C.QMoveEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QMoveEvent), param1 *qt6.QMoveEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQMoveEvent(unsafe.Pointer(param1))

	gofunc((&QQuickWindow{h: self}).callVirtualBase_MoveEvent, slotval1)

}

func (this *QQuickWindow) callVirtualBase_TouchEvent(param1 *qt6.QTouchEvent) {
	defer runtime.KeepAlive(param1)

	C.QQuickWindow_virtualbase_touchEvent(unsafe.Pointer(this.h), (*C.QTouchEvent)(param1.UnsafePointer()))

}
func (this *QQuickWindow) OnTouchEvent(slot func(super func(param1 *qt6.QTouchEvent), param1 *qt6.QTouchEvent)) {
	ok := C.QQuickWindow_override_virtual_touchEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWindow_touchEvent
func miqt_exec_callback_QQuickWindow_touchEvent(self *C.QQuickWindow, cb C.intptr_t, param1 *C.QTouchEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(param1 *qt6.QTouchEvent), param1 *qt6.QTouchEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQTouchEvent(unsafe.Pointer(param1))

	gofunc((&QQuickWindow{h: self}).callVirtualBase_TouchEvent, slotval1)

}

func (this *QQuickWindow) callVirtualBase_NativeEvent(eventType []byte, message unsafe.Pointer, result *uintptr) bool {
	defer runtime.KeepAlive(eventType)
	eventType_alias := C.struct_miqt_string{}
	if len(eventType) > 0 {
		eventType_alias.data = (*C.char)(unsafe.Pointer(&eventType[0]))
	} else {
		eventType_alias.data = (*C.char)(unsafe.Pointer(nil))
	}
	eventType_alias.len = C.size_t(len(eventType))

	return (bool)(C.QQuickWindow_virtualbase_nativeEvent(unsafe.Pointer(this.h), eventType_alias, message, (*C.intptr_t)(unsafe.Pointer(result))))

}
func (this *QQuickWindow) OnNativeEvent(slot func(super func(eventType []byte, message unsafe.Pointer, result *uintptr) bool, eventType []byte, message unsafe.Pointer, result *uintptr) bool) {
	ok := C.QQuickWindow_override_virtual_nativeEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWindow_nativeEvent
func miqt_exec_callback_QQuickWindow_nativeEvent(self *C.QQuickWindow, cb C.intptr_t, eventType C.struct_miqt_string, message unsafe.Pointer, result *C.intptr_t) C.bool {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(eventType []byte, message unsafe.Pointer, result *uintptr) bool, eventType []byte, message unsafe.Pointer, result *uintptr) bool)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	var eventType_bytearray C.struct_miqt_string = eventType
	eventType_ret := C.GoBytes(unsafe.Pointer(eventType_bytearray.data), C.int(int64(eventType_bytearray.len)))
	C.free(unsafe.Pointer(eventType_bytearray.data))
	slotval1 := eventType_ret
	slotval2 := (unsafe.Pointer)(message)

	slotval3 := (*uintptr)(unsafe.Pointer(result))

	virtualReturn := gofunc((&QQuickWindow{h: self}).callVirtualBase_NativeEvent, slotval1, slotval2, slotval3)

	return (C.bool)(virtualReturn)

}

func (this *QQuickWindow) callVirtualBase_EventFilter(watched *qt6.QObject, event *qt6.QEvent) bool {
	defer runtime.KeepAlive(event)

	return (bool)(C.QQuickWindow_virtualbase_eventFilter(unsafe.Pointer(this.h), (*C.QObject)(watched.UnsafePointer()), (*C.QEvent)(event.UnsafePointer())))

}
func (this *QQuickWindow) OnEventFilter(slot func(super func(watched *qt6.QObject, event *qt6.QEvent) bool, watched *qt6.QObject, event *qt6.QEvent) bool) {
	ok := C.QQuickWindow_override_virtual_eventFilter(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWindow_eventFilter
func miqt_exec_callback_QQuickWindow_eventFilter(self *C.QQuickWindow, cb C.intptr_t, watched *C.QObject, event *C.QEvent) C.bool {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(watched *qt6.QObject, event *qt6.QEvent) bool, watched *qt6.QObject, event *qt6.QEvent) bool)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQObject(unsafe.Pointer(watched))

	slotval2 := qt6.UnsafeNewQEvent(unsafe.Pointer(event))

	virtualReturn := gofunc((&QQuickWindow{h: self}).callVirtualBase_EventFilter, slotval1, slotval2)

	return (C.bool)(virtualReturn)

}

func (this *QQuickWindow) callVirtualBase_TimerEvent(event *qt6.QTimerEvent) {
	defer runtime.KeepAlive(event)

	C.QQuickWindow_virtualbase_timerEvent(unsafe.Pointer(this.h), (*C.QTimerEvent)(event.UnsafePointer()))

}
func (this *QQuickWindow) OnTimerEvent(slot func(super func(event *qt6.QTimerEvent), event *qt6.QTimerEvent)) {
	ok := C.QQuickWindow_override_virtual_timerEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWindow_timerEvent
func miqt_exec_callback_QQuickWindow_timerEvent(self *C.QQuickWindow, cb C.intptr_t, event *C.QTimerEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(event *qt6.QTimerEvent), event *qt6.QTimerEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQTimerEvent(unsafe.Pointer(event))

	gofunc((&QQuickWindow{h: self}).callVirtualBase_TimerEvent, slotval1)

}

func (this *QQuickWindow) callVirtualBase_ChildEvent(event *qt6.QChildEvent) {
	defer runtime.KeepAlive(event)

	C.QQuickWindow_virtualbase_childEvent(unsafe.Pointer(this.h), (*C.QChildEvent)(event.UnsafePointer()))

}
func (this *QQuickWindow) OnChildEvent(slot func(super func(event *qt6.QChildEvent), event *qt6.QChildEvent)) {
	ok := C.QQuickWindow_override_virtual_childEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWindow_childEvent
func miqt_exec_callback_QQuickWindow_childEvent(self *C.QQuickWindow, cb C.intptr_t, event *C.QChildEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(event *qt6.QChildEvent), event *qt6.QChildEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQChildEvent(unsafe.Pointer(event))

	gofunc((&QQuickWindow{h: self}).callVirtualBase_ChildEvent, slotval1)

}

func (this *QQuickWindow) callVirtualBase_CustomEvent(event *qt6.QEvent) {
	defer runtime.KeepAlive(event)

	C.QQuickWindow_virtualbase_customEvent(unsafe.Pointer(this.h), (*C.QEvent)(event.UnsafePointer()))

}
func (this *QQuickWindow) OnCustomEvent(slot func(super func(event *qt6.QEvent), event *qt6.QEvent)) {
	ok := C.QQuickWindow_override_virtual_customEvent(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWindow_customEvent
func miqt_exec_callback_QQuickWindow_customEvent(self *C.QQuickWindow, cb C.intptr_t, event *C.QEvent) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(event *qt6.QEvent), event *qt6.QEvent))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQEvent(unsafe.Pointer(event))

	gofunc((&QQuickWindow{h: self}).callVirtualBase_CustomEvent, slotval1)

}

func (this *QQuickWindow) callVirtualBase_ConnectNotify(signal *qt6.QMetaMethod) {
	defer runtime.KeepAlive(signal)

	C.QQuickWindow_virtualbase_connectNotify(unsafe.Pointer(this.h), (*C.QMetaMethod)(signal.UnsafePointer()))

}
func (this *QQuickWindow) OnConnectNotify(slot func(super func(signal *qt6.QMetaMethod), signal *qt6.QMetaMethod)) {
	ok := C.QQuickWindow_override_virtual_connectNotify(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWindow_connectNotify
func miqt_exec_callback_QQuickWindow_connectNotify(self *C.QQuickWindow, cb C.intptr_t, signal *C.QMetaMethod) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(signal *qt6.QMetaMethod), signal *qt6.QMetaMethod))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQMetaMethod(unsafe.Pointer(signal))

	gofunc((&QQuickWindow{h: self}).callVirtualBase_ConnectNotify, slotval1)

}

func (this *QQuickWindow) callVirtualBase_DisconnectNotify(signal *qt6.QMetaMethod) {
	defer runtime.KeepAlive(signal)

	C.QQuickWindow_virtualbase_disconnectNotify(unsafe.Pointer(this.h), (*C.QMetaMethod)(signal.UnsafePointer()))

}
func (this *QQuickWindow) OnDisconnectNotify(slot func(super func(signal *qt6.QMetaMethod), signal *qt6.QMetaMethod)) {
	ok := C.QQuickWindow_override_virtual_disconnectNotify(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QQuickWindow_disconnectNotify
func miqt_exec_callback_QQuickWindow_disconnectNotify(self *C.QQuickWindow, cb C.intptr_t, signal *C.QMetaMethod) {
	gofunc, ok := cgo.Handle(cb).Value().(func(super func(signal *qt6.QMetaMethod), signal *qt6.QMetaMethod))
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := qt6.UnsafeNewQMetaMethod(unsafe.Pointer(signal))

	gofunc((&QQuickWindow{h: self}).callVirtualBase_DisconnectNotify, slotval1)

}

// Delete this object from C++ memory.
func (this *QQuickWindow) Delete() {
	C.QQuickWindow_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
// This is a QObject class, so this is unsupported: the bindings do not
// keep it alive during calls into C++, and its parent may delete it.
func (this *QQuickWindow) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QQuickWindow_delete((*C.QQuickWindow)(gc[0]))
	})
	this.miqtSetGC(gc)
}

type QQuickWindow__GraphicsStateInfo struct {
	h  *C.QQuickWindow__GraphicsStateInfo
	gc *[1]unsafe.Pointer
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QQuickWindow__GraphicsStateInfo) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
}

func (this *QQuickWindow__GraphicsStateInfo) cPointer() *C.QQuickWindow__GraphicsStateInfo {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QQuickWindow__GraphicsStateInfo) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQQuickWindow__GraphicsStateInfo constructs the type using only CGO pointers.
func newQQuickWindow__GraphicsStateInfo(h *C.QQuickWindow__GraphicsStateInfo) *QQuickWindow__GraphicsStateInfo {
	if h == nil {
		return nil
	}

	return &QQuickWindow__GraphicsStateInfo{h: h}
}

// UnsafeNewQQuickWindow__GraphicsStateInfo constructs the type using only unsafe pointers.
func UnsafeNewQQuickWindow__GraphicsStateInfo(h unsafe.Pointer) *QQuickWindow__GraphicsStateInfo {
	return newQQuickWindow__GraphicsStateInfo((*C.QQuickWindow__GraphicsStateInfo)(h))
}

func (this *QQuickWindow__GraphicsStateInfo) CurrentFrameSlot() int {
	defer runtime.KeepAlive(this)
	return (int)(C.QQuickWindow__GraphicsStateInfo_currentFrameSlot(this.h))
}

func (this *QQuickWindow__GraphicsStateInfo) SetCurrentFrameSlot(currentFrameSlot int) {
	defer runtime.KeepAlive(this)
	C.QQuickWindow__GraphicsStateInfo_setCurrentFrameSlot(this.h, (C.int)(currentFrameSlot))
}

func (this *QQuickWindow__GraphicsStateInfo) FramesInFlight() int {
	defer runtime.KeepAlive(this)
	return (int)(C.QQuickWindow__GraphicsStateInfo_framesInFlight(this.h))
}

func (this *QQuickWindow__GraphicsStateInfo) SetFramesInFlight(framesInFlight int) {
	defer runtime.KeepAlive(this)
	C.QQuickWindow__GraphicsStateInfo_setFramesInFlight(this.h, (C.int)(framesInFlight))
}

// Delete this object from C++ memory.
func (this *QQuickWindow__GraphicsStateInfo) Delete() {
	C.QQuickWindow__GraphicsStateInfo_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
func (this *QQuickWindow__GraphicsStateInfo) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QQuickWindow__GraphicsStateInfo_delete((*C.QQuickWindow__GraphicsStateInfo)(gc[0]))
	})
	this.miqtSetGC(gc)
}
