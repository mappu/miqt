package webengine

/*

#include "gen_qwebenginehttprequest.h"
#include <stdlib.h>

*/
import "C"

import (
	"github.com/mappu/miqt/qt6"
	"runtime"
	"unsafe"
)

type QWebEngineHttpRequest__Method int

const (
	QWebEngineHttpRequest__Get  QWebEngineHttpRequest__Method = 0
	QWebEngineHttpRequest__Post QWebEngineHttpRequest__Method = 1
)

type QWebEngineHttpRequest struct {
	h  *C.QWebEngineHttpRequest
	gc *[1]unsafe.Pointer
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QWebEngineHttpRequest) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
}

func (this *QWebEngineHttpRequest) cPointer() *C.QWebEngineHttpRequest {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QWebEngineHttpRequest) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQWebEngineHttpRequest constructs the type using only CGO pointers.
func newQWebEngineHttpRequest(h *C.QWebEngineHttpRequest) *QWebEngineHttpRequest {
	if h == nil {
		return nil
	}

	return &QWebEngineHttpRequest{h: h}
}

// UnsafeNewQWebEngineHttpRequest constructs the type using only unsafe pointers.
func UnsafeNewQWebEngineHttpRequest(h unsafe.Pointer) *QWebEngineHttpRequest {
	return newQWebEngineHttpRequest((*C.QWebEngineHttpRequest)(h))
}

// NewQWebEngineHttpRequest constructs a new QWebEngineHttpRequest object.
func NewQWebEngineHttpRequest() *QWebEngineHttpRequest {

	return newQWebEngineHttpRequest(C.QWebEngineHttpRequest_new())
}

// NewQWebEngineHttpRequest2 constructs a new QWebEngineHttpRequest object.
func NewQWebEngineHttpRequest2(other *QWebEngineHttpRequest) *QWebEngineHttpRequest {
	defer runtime.KeepAlive(other)

	return newQWebEngineHttpRequest(C.QWebEngineHttpRequest_new2(other.cPointer()))
}

// NewQWebEngineHttpRequest3 constructs a new QWebEngineHttpRequest object.
func NewQWebEngineHttpRequest3(url *qt6.QUrl) *QWebEngineHttpRequest {
	defer runtime.KeepAlive(url)

	return newQWebEngineHttpRequest(C.QWebEngineHttpRequest_new3((*C.QUrl)(url.UnsafePointer())))
}

// NewQWebEngineHttpRequest4 constructs a new QWebEngineHttpRequest object.
func NewQWebEngineHttpRequest4(url *qt6.QUrl, method *QWebEngineHttpRequest__Method) *QWebEngineHttpRequest {
	defer runtime.KeepAlive(url)

	return newQWebEngineHttpRequest(C.QWebEngineHttpRequest_new4((*C.QUrl)(url.UnsafePointer()), (*C.int)(unsafe.Pointer(method))))
}

func (this *QWebEngineHttpRequest) OperatorAssign(other *QWebEngineHttpRequest) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(other)
	C.QWebEngineHttpRequest_operatorAssign(this.h, other.cPointer())
}

func QWebEngineHttpRequest_PostRequest(url *qt6.QUrl, postData map[string]string) *QWebEngineHttpRequest {
	defer runtime.KeepAlive(url)
	postData_Keys_CArray_ptr := (*C.struct_miqt_string)(C.malloc(C.size_t(int(unsafe.Sizeof(C.struct_miqt_string{})) * len(postData))))
	defer C.free(unsafe.Pointer(postData_Keys_CArray_ptr))
	postData_Keys_CArray := unsafe.Slice(postData_Keys_CArray_ptr, len(postData))
	postData_Values_CArray_ptr := (*C.struct_miqt_string)(C.malloc(C.size_t(int(unsafe.Sizeof(C.struct_miqt_string{})) * len(postData))))
	defer C.free(unsafe.Pointer(postData_Values_CArray_ptr))
	postData_Values_CArray := unsafe.Slice(postData_Values_CArray_ptr, len(postData))
	postData_ctr := 0
	for postData_k, postData_v := range postData {
		postData_k_ms := C.struct_miqt_string{}
		postData_k_ms.data = C.CString(postData_k)
		postData_k_ms.len = C.size_t(len(postData_k))
		defer C.free(unsafe.Pointer(postData_k_ms.data))
		postData_Keys_CArray[postData_ctr] = postData_k_ms
		postData_v_ms := C.struct_miqt_string{}
		postData_v_ms.data = C.CString(postData_v)
		postData_v_ms.len = C.size_t(len(postData_v))
		defer C.free(unsafe.Pointer(postData_v_ms.data))
		postData_Values_CArray[postData_ctr] = postData_v_ms
		postData_ctr++
	}
	postData_mm := C.struct_miqt_map{
		len:    C.size_t(len(postData)),
		keys:   unsafe.Pointer(postData_Keys_CArray_ptr),
		values: unsafe.Pointer(postData_Values_CArray_ptr),
	}
	_goptr := newQWebEngineHttpRequest(C.QWebEngineHttpRequest_postRequest((*C.QUrl)(url.UnsafePointer()), postData_mm))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QWebEngineHttpRequest) Swap(other *QWebEngineHttpRequest) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(other)
	C.QWebEngineHttpRequest_swap(this.h, other.cPointer())
}

func (this *QWebEngineHttpRequest) OperatorEqual(other *QWebEngineHttpRequest) bool {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(other)
	return (bool)(C.QWebEngineHttpRequest_operatorEqual(this.h, other.cPointer()))
}

func (this *QWebEngineHttpRequest) OperatorNotEqual(other *QWebEngineHttpRequest) bool {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(other)
	return (bool)(C.QWebEngineHttpRequest_operatorNotEqual(this.h, other.cPointer()))
}

func (this *QWebEngineHttpRequest) Method() QWebEngineHttpRequest__Method {
	defer runtime.KeepAlive(this)
	return (QWebEngineHttpRequest__Method)(C.QWebEngineHttpRequest_method(this.h))
}

func (this *QWebEngineHttpRequest) SetMethod(method QWebEngineHttpRequest__Method) {
	defer runtime.KeepAlive(this)
	C.QWebEngineHttpRequest_setMethod(this.h, (C.int)(method))
}

func (this *QWebEngineHttpRequest) Url() *qt6.QUrl {
	defer runtime.KeepAlive(this)
	_goptr := qt6.UnsafeNewQUrl(unsafe.Pointer(C.QWebEngineHttpRequest_url(this.h)))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QWebEngineHttpRequest) SetUrl(url *qt6.QUrl) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(url)
	C.QWebEngineHttpRequest_setUrl(this.h, (*C.QUrl)(url.UnsafePointer()))
}

func (this *QWebEngineHttpRequest) PostData() []byte {
	defer runtime.KeepAlive(this)
	var _bytearray C.struct_miqt_string = C.QWebEngineHttpRequest_postData(this.h)
	_ret := C.GoBytes(unsafe.Pointer(_bytearray.data), C.int(int64(_bytearray.len)))
	C.free(unsafe.Pointer(_bytearray.data))
	return _ret
}

func (this *QWebEngineHttpRequest) SetPostData(postData []byte) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(postData)
	postData_alias := C.struct_miqt_string{}
	if len(postData) > 0 {
		postData_alias.data = (*C.char)(unsafe.Pointer(&postData[0]))
	} else {
		postData_alias.data = (*C.char)(unsafe.Pointer(nil))
	}
	postData_alias.len = C.size_t(len(postData))
	C.QWebEngineHttpRequest_setPostData(this.h, postData_alias)
}

func (this *QWebEngineHttpRequest) HasHeader(headerName []byte) bool {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(headerName)
	headerName_alias := C.struct_miqt_string{}
	if len(headerName) > 0 {
		headerName_alias.data = (*C.char)(unsafe.Pointer(&headerName[0]))
	} else {
		headerName_alias.data = (*C.char)(unsafe.Pointer(nil))
	}
	headerName_alias.len = C.size_t(len(headerName))
	return (bool)(C.QWebEngineHttpRequest_hasHeader(this.h, headerName_alias))
}

func (this *QWebEngineHttpRequest) Headers() [][]byte {
	defer runtime.KeepAlive(this)
	var _ma C.struct_miqt_array = C.QWebEngineHttpRequest_headers(this.h)
	_ret := make([][]byte, int(_ma.len))
	_outCast := unsafe.Slice((*C.struct_miqt_string)(unsafe.Pointer(_ma.data)), int(_ma.len))
	for i := 0; i < int(_ma.len); i++ {
		var _lv_bytearray C.struct_miqt_string = _outCast[i]
		_lv_ret := C.GoBytes(unsafe.Pointer(_lv_bytearray.data), C.int(int64(_lv_bytearray.len)))
		C.free(unsafe.Pointer(_lv_bytearray.data))
		_ret[i] = _lv_ret
	}
	return _ret
}

func (this *QWebEngineHttpRequest) Header(headerName []byte) []byte {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(headerName)
	headerName_alias := C.struct_miqt_string{}
	if len(headerName) > 0 {
		headerName_alias.data = (*C.char)(unsafe.Pointer(&headerName[0]))
	} else {
		headerName_alias.data = (*C.char)(unsafe.Pointer(nil))
	}
	headerName_alias.len = C.size_t(len(headerName))
	var _bytearray C.struct_miqt_string = C.QWebEngineHttpRequest_header(this.h, headerName_alias)
	_ret := C.GoBytes(unsafe.Pointer(_bytearray.data), C.int(int64(_bytearray.len)))
	C.free(unsafe.Pointer(_bytearray.data))
	return _ret
}

func (this *QWebEngineHttpRequest) SetHeader(headerName []byte, value []byte) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(headerName)
	defer runtime.KeepAlive(value)
	headerName_alias := C.struct_miqt_string{}
	if len(headerName) > 0 {
		headerName_alias.data = (*C.char)(unsafe.Pointer(&headerName[0]))
	} else {
		headerName_alias.data = (*C.char)(unsafe.Pointer(nil))
	}
	headerName_alias.len = C.size_t(len(headerName))
	value_alias := C.struct_miqt_string{}
	if len(value) > 0 {
		value_alias.data = (*C.char)(unsafe.Pointer(&value[0]))
	} else {
		value_alias.data = (*C.char)(unsafe.Pointer(nil))
	}
	value_alias.len = C.size_t(len(value))
	C.QWebEngineHttpRequest_setHeader(this.h, headerName_alias, value_alias)
}

func (this *QWebEngineHttpRequest) UnsetHeader(headerName []byte) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(headerName)
	headerName_alias := C.struct_miqt_string{}
	if len(headerName) > 0 {
		headerName_alias.data = (*C.char)(unsafe.Pointer(&headerName[0]))
	} else {
		headerName_alias.data = (*C.char)(unsafe.Pointer(nil))
	}
	headerName_alias.len = C.size_t(len(headerName))
	C.QWebEngineHttpRequest_unsetHeader(this.h, headerName_alias)
}

// Delete this object from C++ memory.
func (this *QWebEngineHttpRequest) Delete() {
	C.QWebEngineHttpRequest_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
func (this *QWebEngineHttpRequest) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QWebEngineHttpRequest_delete((*C.QWebEngineHttpRequest)(gc[0]))
	})
	this.miqtSetGC(gc)
}
