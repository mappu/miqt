package qt

/*

#include "gen_quuid.h"
#include <stdlib.h>

*/
import "C"

import (
	"runtime"
	"unsafe"
)

type QUuid__Variant int

const (
	QUuid__VarUnknown QUuid__Variant = -1
	QUuid__NCS        QUuid__Variant = 0
	QUuid__DCE        QUuid__Variant = 2
	QUuid__Microsoft  QUuid__Variant = 6
	QUuid__Reserved   QUuid__Variant = 7
)

type QUuid__Version int

const (
	QUuid__VerUnknown    QUuid__Version = -1
	QUuid__Time          QUuid__Version = 1
	QUuid__EmbeddedPOSIX QUuid__Version = 2
	QUuid__Md5           QUuid__Version = 3
	QUuid__Name          QUuid__Version = 3
	QUuid__Random        QUuid__Version = 4
	QUuid__Sha1          QUuid__Version = 5
)

type QUuid__StringFormat int

const (
	QUuid__WithBraces    QUuid__StringFormat = 0
	QUuid__WithoutBraces QUuid__StringFormat = 1
	QUuid__Id128         QUuid__StringFormat = 3
)

type QUuid struct {
	h  *C.QUuid
	gc *[1]unsafe.Pointer
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QUuid) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
}

func (this *QUuid) cPointer() *C.QUuid {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QUuid) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQUuid constructs the type using only CGO pointers.
func newQUuid(h *C.QUuid) *QUuid {
	if h == nil {
		return nil
	}

	return &QUuid{h: h}
}

// UnsafeNewQUuid constructs the type using only unsafe pointers.
func UnsafeNewQUuid(h unsafe.Pointer) *QUuid {
	return newQUuid((*C.QUuid)(h))
}

// NewQUuid constructs a new QUuid object.
func NewQUuid() *QUuid {

	return newQUuid(C.QUuid_new())
}

// NewQUuid2 constructs a new QUuid object.
func NewQUuid2(l uint, w1 uint16, w2 uint16, b1 byte, b2 byte, b3 byte, b4 byte, b5 byte, b6 byte, b7 byte, b8 byte) *QUuid {

	return newQUuid(C.QUuid_new2((C.uint)(l), (C.ushort)(w1), (C.ushort)(w2), (C.uchar)(b1), (C.uchar)(b2), (C.uchar)(b3), (C.uchar)(b4), (C.uchar)(b5), (C.uchar)(b6), (C.uchar)(b7), (C.uchar)(b8)))
}

// NewQUuid3 constructs a new QUuid object.
func NewQUuid3(param1 string) *QUuid {
	param1_ms := C.struct_miqt_string{}
	param1_ms.data = C.CString(param1)
	param1_ms.len = C.size_t(len(param1))
	defer C.free(unsafe.Pointer(param1_ms.data))

	return newQUuid(C.QUuid_new3(param1_ms))
}

// NewQUuid4 constructs a new QUuid object.
func NewQUuid4(param1 string) *QUuid {
	param1_Cstring := C.CString(param1)
	defer C.free(unsafe.Pointer(param1_Cstring))

	return newQUuid(C.QUuid_new4(param1_Cstring))
}

// NewQUuid5 constructs a new QUuid object.
func NewQUuid5(param1 []byte) *QUuid {
	defer runtime.KeepAlive(param1)
	param1_alias := C.struct_miqt_string{}
	if len(param1) > 0 {
		param1_alias.data = (*C.char)(unsafe.Pointer(&param1[0]))
	} else {
		param1_alias.data = (*C.char)(unsafe.Pointer(nil))
	}
	param1_alias.len = C.size_t(len(param1))

	return newQUuid(C.QUuid_new5(param1_alias))
}

// NewQUuid6 constructs a new QUuid object.
func NewQUuid6(param1 *QUuid) *QUuid {
	defer runtime.KeepAlive(param1)

	return newQUuid(C.QUuid_new6(param1.cPointer()))
}

func (this *QUuid) ToString() string {
	defer runtime.KeepAlive(this)
	var _ms C.struct_miqt_string = C.QUuid_toString(this.h)
	_ret := C.GoStringN(_ms.data, C.int(int64(_ms.len)))
	C.free(unsafe.Pointer(_ms.data))
	return _ret
}

func (this *QUuid) ToStringWithMode(mode QUuid__StringFormat) string {
	defer runtime.KeepAlive(this)
	var _ms C.struct_miqt_string = C.QUuid_toStringWithMode(this.h, (C.int)(mode))
	_ret := C.GoStringN(_ms.data, C.int(int64(_ms.len)))
	C.free(unsafe.Pointer(_ms.data))
	return _ret
}

func (this *QUuid) ToByteArray() []byte {
	defer runtime.KeepAlive(this)
	var _bytearray C.struct_miqt_string = C.QUuid_toByteArray(this.h)
	_ret := C.GoBytes(unsafe.Pointer(_bytearray.data), C.int(int64(_bytearray.len)))
	C.free(unsafe.Pointer(_bytearray.data))
	return _ret
}

func (this *QUuid) ToByteArrayWithMode(mode QUuid__StringFormat) []byte {
	defer runtime.KeepAlive(this)
	var _bytearray C.struct_miqt_string = C.QUuid_toByteArrayWithMode(this.h, (C.int)(mode))
	_ret := C.GoBytes(unsafe.Pointer(_bytearray.data), C.int(int64(_bytearray.len)))
	C.free(unsafe.Pointer(_bytearray.data))
	return _ret
}

func (this *QUuid) ToRfc4122() []byte {
	defer runtime.KeepAlive(this)
	var _bytearray C.struct_miqt_string = C.QUuid_toRfc4122(this.h)
	_ret := C.GoBytes(unsafe.Pointer(_bytearray.data), C.int(int64(_bytearray.len)))
	C.free(unsafe.Pointer(_bytearray.data))
	return _ret
}

func QUuid_FromRfc4122(param1 []byte) *QUuid {
	defer runtime.KeepAlive(param1)
	param1_alias := C.struct_miqt_string{}
	if len(param1) > 0 {
		param1_alias.data = (*C.char)(unsafe.Pointer(&param1[0]))
	} else {
		param1_alias.data = (*C.char)(unsafe.Pointer(nil))
	}
	param1_alias.len = C.size_t(len(param1))
	_goptr := newQUuid(C.QUuid_fromRfc4122(param1_alias))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QUuid) IsNull() bool {
	defer runtime.KeepAlive(this)
	return (bool)(C.QUuid_isNull(this.h))
}

func (this *QUuid) OperatorEqual(orig *QUuid) bool {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(orig)
	return (bool)(C.QUuid_operatorEqual(this.h, orig.cPointer()))
}

func (this *QUuid) OperatorNotEqual(orig *QUuid) bool {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(orig)
	return (bool)(C.QUuid_operatorNotEqual(this.h, orig.cPointer()))
}

func (this *QUuid) OperatorLesser(other *QUuid) bool {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(other)
	return (bool)(C.QUuid_operatorLesser(this.h, other.cPointer()))
}

func (this *QUuid) OperatorGreater(other *QUuid) bool {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(other)
	return (bool)(C.QUuid_operatorGreater(this.h, other.cPointer()))
}

func QUuid_CreateUuid() *QUuid {
	_goptr := newQUuid(C.QUuid_createUuid())
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func QUuid_CreateUuidV3(ns *QUuid, baseData []byte) *QUuid {
	defer runtime.KeepAlive(ns)
	defer runtime.KeepAlive(baseData)
	baseData_alias := C.struct_miqt_string{}
	if len(baseData) > 0 {
		baseData_alias.data = (*C.char)(unsafe.Pointer(&baseData[0]))
	} else {
		baseData_alias.data = (*C.char)(unsafe.Pointer(nil))
	}
	baseData_alias.len = C.size_t(len(baseData))
	_goptr := newQUuid(C.QUuid_createUuidV3(ns.cPointer(), baseData_alias))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func QUuid_CreateUuidV5(ns *QUuid, baseData []byte) *QUuid {
	defer runtime.KeepAlive(ns)
	defer runtime.KeepAlive(baseData)
	baseData_alias := C.struct_miqt_string{}
	if len(baseData) > 0 {
		baseData_alias.data = (*C.char)(unsafe.Pointer(&baseData[0]))
	} else {
		baseData_alias.data = (*C.char)(unsafe.Pointer(nil))
	}
	baseData_alias.len = C.size_t(len(baseData))
	_goptr := newQUuid(C.QUuid_createUuidV5(ns.cPointer(), baseData_alias))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func QUuid_CreateUuidV32(ns *QUuid, baseData string) *QUuid {
	defer runtime.KeepAlive(ns)
	baseData_ms := C.struct_miqt_string{}
	baseData_ms.data = C.CString(baseData)
	baseData_ms.len = C.size_t(len(baseData))
	defer C.free(unsafe.Pointer(baseData_ms.data))
	_goptr := newQUuid(C.QUuid_createUuidV32(ns.cPointer(), baseData_ms))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func QUuid_CreateUuidV52(ns *QUuid, baseData string) *QUuid {
	defer runtime.KeepAlive(ns)
	baseData_ms := C.struct_miqt_string{}
	baseData_ms.data = C.CString(baseData)
	baseData_ms.len = C.size_t(len(baseData))
	defer C.free(unsafe.Pointer(baseData_ms.data))
	_goptr := newQUuid(C.QUuid_createUuidV52(ns.cPointer(), baseData_ms))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QUuid) Variant() QUuid__Variant {
	defer runtime.KeepAlive(this)
	return (QUuid__Variant)(C.QUuid_variant(this.h))
}

func (this *QUuid) Version() QUuid__Version {
	defer runtime.KeepAlive(this)
	return (QUuid__Version)(C.QUuid_version(this.h))
}

func (this *QUuid) Data1() uint {
	defer runtime.KeepAlive(this)
	return (uint)(C.QUuid_data1(this.h))
}

func (this *QUuid) SetData1(data1 uint) {
	defer runtime.KeepAlive(this)
	C.QUuid_setData1(this.h, (C.uint)(data1))
}

func (this *QUuid) Data2() uint16 {
	defer runtime.KeepAlive(this)
	return (uint16)(C.QUuid_data2(this.h))
}

func (this *QUuid) SetData2(data2 uint16) {
	defer runtime.KeepAlive(this)
	C.QUuid_setData2(this.h, (C.ushort)(data2))
}

func (this *QUuid) Data3() uint16 {
	defer runtime.KeepAlive(this)
	return (uint16)(C.QUuid_data3(this.h))
}

func (this *QUuid) SetData3(data3 uint16) {
	defer runtime.KeepAlive(this)
	C.QUuid_setData3(this.h, (C.ushort)(data3))
}

// Delete this object from C++ memory.
func (this *QUuid) Delete() {
	C.QUuid_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
func (this *QUuid) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QUuid_delete((*C.QUuid)(gc[0]))
	})
	this.miqtSetGC(gc)
}
