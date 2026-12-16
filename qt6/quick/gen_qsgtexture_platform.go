package quick

/*

#include "gen_qsgtexture_platform.h"
#include <stdlib.h>

*/
import "C"

import (
	"unsafe"
)

type QNativeInterface__QSGOpenGLTexture struct {
	h  *C.QNativeInterface__QSGOpenGLTexture
	gc *[1]unsafe.Pointer
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QNativeInterface__QSGOpenGLTexture) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
}

func (this *QNativeInterface__QSGOpenGLTexture) cPointer() *C.QNativeInterface__QSGOpenGLTexture {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QNativeInterface__QSGOpenGLTexture) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQNativeInterface__QSGOpenGLTexture constructs the type using only CGO pointers.
func newQNativeInterface__QSGOpenGLTexture(h *C.QNativeInterface__QSGOpenGLTexture) *QNativeInterface__QSGOpenGLTexture {
	if h == nil {
		return nil
	}

	return &QNativeInterface__QSGOpenGLTexture{h: h}
}

// UnsafeNewQNativeInterface__QSGOpenGLTexture constructs the type using only unsafe pointers.
func UnsafeNewQNativeInterface__QSGOpenGLTexture(h unsafe.Pointer) *QNativeInterface__QSGOpenGLTexture {
	return newQNativeInterface__QSGOpenGLTexture((*C.QNativeInterface__QSGOpenGLTexture)(h))
}

type QNativeInterface__QSGVulkanTexture struct {
	h  *C.QNativeInterface__QSGVulkanTexture
	gc *[1]unsafe.Pointer
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QNativeInterface__QSGVulkanTexture) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
}

func (this *QNativeInterface__QSGVulkanTexture) cPointer() *C.QNativeInterface__QSGVulkanTexture {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QNativeInterface__QSGVulkanTexture) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQNativeInterface__QSGVulkanTexture constructs the type using only CGO pointers.
func newQNativeInterface__QSGVulkanTexture(h *C.QNativeInterface__QSGVulkanTexture) *QNativeInterface__QSGVulkanTexture {
	if h == nil {
		return nil
	}

	return &QNativeInterface__QSGVulkanTexture{h: h}
}

// UnsafeNewQNativeInterface__QSGVulkanTexture constructs the type using only unsafe pointers.
func UnsafeNewQNativeInterface__QSGVulkanTexture(h unsafe.Pointer) *QNativeInterface__QSGVulkanTexture {
	return newQNativeInterface__QSGVulkanTexture((*C.QNativeInterface__QSGVulkanTexture)(h))
}
