package qt

/*

#include "gen_qtextcodec.h"
#include <stdlib.h>

*/
import "C"

import (
	"runtime"
	"unsafe"
)

type QTextCodec__ConversionFlag int

const (
	QTextCodec__DefaultConversion    QTextCodec__ConversionFlag = 0
	QTextCodec__ConvertInvalidToNull QTextCodec__ConversionFlag = -2147483648 // overflow
	QTextCodec__IgnoreHeader         QTextCodec__ConversionFlag = 1
	QTextCodec__FreeFunction         QTextCodec__ConversionFlag = 2
)

type QTextCodec struct {
	h  *C.QTextCodec
	gc *[1]unsafe.Pointer
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QTextCodec) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
}

func (this *QTextCodec) cPointer() *C.QTextCodec {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QTextCodec) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQTextCodec constructs the type using only CGO pointers.
func newQTextCodec(h *C.QTextCodec) *QTextCodec {
	if h == nil {
		return nil
	}

	return &QTextCodec{h: h}
}

// UnsafeNewQTextCodec constructs the type using only unsafe pointers.
func UnsafeNewQTextCodec(h unsafe.Pointer) *QTextCodec {
	return newQTextCodec((*C.QTextCodec)(h))
}

func QTextCodec_CodecForName(name []byte) *QTextCodec {
	defer runtime.KeepAlive(name)
	name_alias := C.struct_miqt_string{}
	if len(name) > 0 {
		name_alias.data = (*C.char)(unsafe.Pointer(&name[0]))
	} else {
		name_alias.data = (*C.char)(unsafe.Pointer(nil))
	}
	name_alias.len = C.size_t(len(name))
	return newQTextCodec(C.QTextCodec_codecForName(name_alias))
}

func QTextCodec_CodecForNameWithName(name string) *QTextCodec {
	name_Cstring := C.CString(name)
	defer C.free(unsafe.Pointer(name_Cstring))
	return newQTextCodec(C.QTextCodec_codecForNameWithName(name_Cstring))
}

func QTextCodec_CodecForMib(mib int) *QTextCodec {
	return newQTextCodec(C.QTextCodec_codecForMib((C.int)(mib)))
}

func QTextCodec_AvailableCodecs() [][]byte {
	var _ma C.struct_miqt_array = C.QTextCodec_availableCodecs()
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

func QTextCodec_AvailableMibs() []int {
	var _ma C.struct_miqt_array = C.QTextCodec_availableMibs()
	_ret := make([]int, int(_ma.len))
	_outCast := unsafe.Slice((*C.int)(unsafe.Pointer(_ma.data)), int(_ma.len))
	for i := 0; i < int(_ma.len); i++ {
		_ret[i] = (int)(_outCast[i])
	}
	return _ret
}

func QTextCodec_CodecForLocale() *QTextCodec {
	return newQTextCodec(C.QTextCodec_codecForLocale())
}

func QTextCodec_SetCodecForLocale(c *QTextCodec) {
	defer runtime.KeepAlive(c)
	C.QTextCodec_setCodecForLocale(c.cPointer())
}

func QTextCodec_CodecForHtml(ba []byte) *QTextCodec {
	defer runtime.KeepAlive(ba)
	ba_alias := C.struct_miqt_string{}
	if len(ba) > 0 {
		ba_alias.data = (*C.char)(unsafe.Pointer(&ba[0]))
	} else {
		ba_alias.data = (*C.char)(unsafe.Pointer(nil))
	}
	ba_alias.len = C.size_t(len(ba))
	return newQTextCodec(C.QTextCodec_codecForHtml(ba_alias))
}

func QTextCodec_CodecForHtml2(ba []byte, defaultCodec *QTextCodec) *QTextCodec {
	defer runtime.KeepAlive(ba)
	defer runtime.KeepAlive(defaultCodec)
	ba_alias := C.struct_miqt_string{}
	if len(ba) > 0 {
		ba_alias.data = (*C.char)(unsafe.Pointer(&ba[0]))
	} else {
		ba_alias.data = (*C.char)(unsafe.Pointer(nil))
	}
	ba_alias.len = C.size_t(len(ba))
	return newQTextCodec(C.QTextCodec_codecForHtml2(ba_alias, defaultCodec.cPointer()))
}

func QTextCodec_CodecForUtfText(ba []byte) *QTextCodec {
	defer runtime.KeepAlive(ba)
	ba_alias := C.struct_miqt_string{}
	if len(ba) > 0 {
		ba_alias.data = (*C.char)(unsafe.Pointer(&ba[0]))
	} else {
		ba_alias.data = (*C.char)(unsafe.Pointer(nil))
	}
	ba_alias.len = C.size_t(len(ba))
	return newQTextCodec(C.QTextCodec_codecForUtfText(ba_alias))
}

func QTextCodec_CodecForUtfText2(ba []byte, defaultCodec *QTextCodec) *QTextCodec {
	defer runtime.KeepAlive(ba)
	defer runtime.KeepAlive(defaultCodec)
	ba_alias := C.struct_miqt_string{}
	if len(ba) > 0 {
		ba_alias.data = (*C.char)(unsafe.Pointer(&ba[0]))
	} else {
		ba_alias.data = (*C.char)(unsafe.Pointer(nil))
	}
	ba_alias.len = C.size_t(len(ba))
	return newQTextCodec(C.QTextCodec_codecForUtfText2(ba_alias, defaultCodec.cPointer()))
}

func (this *QTextCodec) CanEncode(param1 QChar) bool {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(param1)
	return (bool)(C.QTextCodec_canEncode(this.h, param1.cPointer()))
}

func (this *QTextCodec) CanEncodeWithQString(param1 string) bool {
	defer runtime.KeepAlive(this)
	param1_ms := C.struct_miqt_string{}
	param1_ms.data = C.CString(param1)
	param1_ms.len = C.size_t(len(param1))
	defer C.free(unsafe.Pointer(param1_ms.data))
	return (bool)(C.QTextCodec_canEncodeWithQString(this.h, param1_ms))
}

func (this *QTextCodec) ToUnicode(param1 []byte) string {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(param1)
	param1_alias := C.struct_miqt_string{}
	if len(param1) > 0 {
		param1_alias.data = (*C.char)(unsafe.Pointer(&param1[0]))
	} else {
		param1_alias.data = (*C.char)(unsafe.Pointer(nil))
	}
	param1_alias.len = C.size_t(len(param1))
	var _ms C.struct_miqt_string = C.QTextCodec_toUnicode(this.h, param1_alias)
	_ret := C.GoStringN(_ms.data, C.int(int64(_ms.len)))
	C.free(unsafe.Pointer(_ms.data))
	return _ret
}

func (this *QTextCodec) ToUnicodeWithChars(chars string) string {
	defer runtime.KeepAlive(this)
	chars_Cstring := C.CString(chars)
	defer C.free(unsafe.Pointer(chars_Cstring))
	var _ms C.struct_miqt_string = C.QTextCodec_toUnicodeWithChars(this.h, chars_Cstring)
	_ret := C.GoStringN(_ms.data, C.int(int64(_ms.len)))
	C.free(unsafe.Pointer(_ms.data))
	return _ret
}

func (this *QTextCodec) FromUnicode(uc string) []byte {
	defer runtime.KeepAlive(this)
	uc_ms := C.struct_miqt_string{}
	uc_ms.data = C.CString(uc)
	uc_ms.len = C.size_t(len(uc))
	defer C.free(unsafe.Pointer(uc_ms.data))
	var _bytearray C.struct_miqt_string = C.QTextCodec_fromUnicode(this.h, uc_ms)
	_ret := C.GoBytes(unsafe.Pointer(_bytearray.data), C.int(int64(_bytearray.len)))
	C.free(unsafe.Pointer(_bytearray.data))
	return _ret
}

func (this *QTextCodec) ToUnicode2(in string, length int) string {
	defer runtime.KeepAlive(this)
	in_Cstring := C.CString(in)
	defer C.free(unsafe.Pointer(in_Cstring))
	var _ms C.struct_miqt_string = C.QTextCodec_toUnicode2(this.h, in_Cstring, (C.int)(length))
	_ret := C.GoStringN(_ms.data, C.int(int64(_ms.len)))
	C.free(unsafe.Pointer(_ms.data))
	return _ret
}

func (this *QTextCodec) FromUnicode2(in *QChar, length int) []byte {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(in)
	var _bytearray C.struct_miqt_string = C.QTextCodec_fromUnicode2(this.h, in.cPointer(), (C.int)(length))
	_ret := C.GoBytes(unsafe.Pointer(_bytearray.data), C.int(int64(_bytearray.len)))
	C.free(unsafe.Pointer(_bytearray.data))
	return _ret
}

func (this *QTextCodec) MakeDecoder() *QTextDecoder {
	defer runtime.KeepAlive(this)
	return newQTextDecoder(C.QTextCodec_makeDecoder(this.h))
}

func (this *QTextCodec) MakeEncoder() *QTextEncoder {
	defer runtime.KeepAlive(this)
	return newQTextEncoder(C.QTextCodec_makeEncoder(this.h))
}

func (this *QTextCodec) Name() []byte {
	defer runtime.KeepAlive(this)
	var _bytearray C.struct_miqt_string = C.QTextCodec_name(this.h)
	_ret := C.GoBytes(unsafe.Pointer(_bytearray.data), C.int(int64(_bytearray.len)))
	C.free(unsafe.Pointer(_bytearray.data))
	return _ret
}

func (this *QTextCodec) Aliases() [][]byte {
	defer runtime.KeepAlive(this)
	var _ma C.struct_miqt_array = C.QTextCodec_aliases(this.h)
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

func (this *QTextCodec) MibEnum() int {
	defer runtime.KeepAlive(this)
	return (int)(C.QTextCodec_mibEnum(this.h))
}

func (this *QTextCodec) ToUnicode3(in string, length int, state *QTextCodec__ConverterState) string {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(state)
	in_Cstring := C.CString(in)
	defer C.free(unsafe.Pointer(in_Cstring))
	var _ms C.struct_miqt_string = C.QTextCodec_toUnicode3(this.h, in_Cstring, (C.int)(length), state.cPointer())
	_ret := C.GoStringN(_ms.data, C.int(int64(_ms.len)))
	C.free(unsafe.Pointer(_ms.data))
	return _ret
}

func (this *QTextCodec) FromUnicode3(in *QChar, length int, state *QTextCodec__ConverterState) []byte {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(in)
	defer runtime.KeepAlive(state)
	var _bytearray C.struct_miqt_string = C.QTextCodec_fromUnicode3(this.h, in.cPointer(), (C.int)(length), state.cPointer())
	_ret := C.GoBytes(unsafe.Pointer(_bytearray.data), C.int(int64(_bytearray.len)))
	C.free(unsafe.Pointer(_bytearray.data))
	return _ret
}

func (this *QTextCodec) MakeDecoderWithFlags(flags QTextCodec__ConversionFlag) *QTextDecoder {
	defer runtime.KeepAlive(this)
	return newQTextDecoder(C.QTextCodec_makeDecoderWithFlags(this.h, (C.int)(flags)))
}

func (this *QTextCodec) MakeEncoderWithFlags(flags QTextCodec__ConversionFlag) *QTextEncoder {
	defer runtime.KeepAlive(this)
	return newQTextEncoder(C.QTextCodec_makeEncoderWithFlags(this.h, (C.int)(flags)))
}

type QTextEncoder struct {
	h  *C.QTextEncoder
	gc *[1]unsafe.Pointer
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QTextEncoder) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
}

func (this *QTextEncoder) cPointer() *C.QTextEncoder {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QTextEncoder) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQTextEncoder constructs the type using only CGO pointers.
func newQTextEncoder(h *C.QTextEncoder) *QTextEncoder {
	if h == nil {
		return nil
	}

	return &QTextEncoder{h: h}
}

// UnsafeNewQTextEncoder constructs the type using only unsafe pointers.
func UnsafeNewQTextEncoder(h unsafe.Pointer) *QTextEncoder {
	return newQTextEncoder((*C.QTextEncoder)(h))
}

// NewQTextEncoder constructs a new QTextEncoder object.
func NewQTextEncoder(codec *QTextCodec) *QTextEncoder {
	defer runtime.KeepAlive(codec)

	return newQTextEncoder(C.QTextEncoder_new(codec.cPointer()))
}

// NewQTextEncoder2 constructs a new QTextEncoder object.
func NewQTextEncoder2(codec *QTextCodec, flags QTextCodec__ConversionFlag) *QTextEncoder {
	defer runtime.KeepAlive(codec)

	return newQTextEncoder(C.QTextEncoder_new2(codec.cPointer(), (C.int)(flags)))
}

func (this *QTextEncoder) FromUnicode(str string) []byte {
	defer runtime.KeepAlive(this)
	str_ms := C.struct_miqt_string{}
	str_ms.data = C.CString(str)
	str_ms.len = C.size_t(len(str))
	defer C.free(unsafe.Pointer(str_ms.data))
	var _bytearray C.struct_miqt_string = C.QTextEncoder_fromUnicode(this.h, str_ms)
	_ret := C.GoBytes(unsafe.Pointer(_bytearray.data), C.int(int64(_bytearray.len)))
	C.free(unsafe.Pointer(_bytearray.data))
	return _ret
}

func (this *QTextEncoder) FromUnicode2(uc *QChar, lenVal int) []byte {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(uc)
	var _bytearray C.struct_miqt_string = C.QTextEncoder_fromUnicode2(this.h, uc.cPointer(), (C.int)(lenVal))
	_ret := C.GoBytes(unsafe.Pointer(_bytearray.data), C.int(int64(_bytearray.len)))
	C.free(unsafe.Pointer(_bytearray.data))
	return _ret
}

func (this *QTextEncoder) HasFailure() bool {
	defer runtime.KeepAlive(this)
	return (bool)(C.QTextEncoder_hasFailure(this.h))
}

// Delete this object from C++ memory.
func (this *QTextEncoder) Delete() {
	C.QTextEncoder_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
func (this *QTextEncoder) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QTextEncoder_delete((*C.QTextEncoder)(gc[0]))
	})
	this.miqtSetGC(gc)
}

type QTextDecoder struct {
	h  *C.QTextDecoder
	gc *[1]unsafe.Pointer
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QTextDecoder) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
}

func (this *QTextDecoder) cPointer() *C.QTextDecoder {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QTextDecoder) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQTextDecoder constructs the type using only CGO pointers.
func newQTextDecoder(h *C.QTextDecoder) *QTextDecoder {
	if h == nil {
		return nil
	}

	return &QTextDecoder{h: h}
}

// UnsafeNewQTextDecoder constructs the type using only unsafe pointers.
func UnsafeNewQTextDecoder(h unsafe.Pointer) *QTextDecoder {
	return newQTextDecoder((*C.QTextDecoder)(h))
}

// NewQTextDecoder constructs a new QTextDecoder object.
func NewQTextDecoder(codec *QTextCodec) *QTextDecoder {
	defer runtime.KeepAlive(codec)

	return newQTextDecoder(C.QTextDecoder_new(codec.cPointer()))
}

// NewQTextDecoder2 constructs a new QTextDecoder object.
func NewQTextDecoder2(codec *QTextCodec, flags QTextCodec__ConversionFlag) *QTextDecoder {
	defer runtime.KeepAlive(codec)

	return newQTextDecoder(C.QTextDecoder_new2(codec.cPointer(), (C.int)(flags)))
}

func (this *QTextDecoder) ToUnicode(chars string, lenVal int) string {
	defer runtime.KeepAlive(this)
	chars_Cstring := C.CString(chars)
	defer C.free(unsafe.Pointer(chars_Cstring))
	var _ms C.struct_miqt_string = C.QTextDecoder_toUnicode(this.h, chars_Cstring, (C.int)(lenVal))
	_ret := C.GoStringN(_ms.data, C.int(int64(_ms.len)))
	C.free(unsafe.Pointer(_ms.data))
	return _ret
}

func (this *QTextDecoder) ToUnicodeWithBa(ba []byte) string {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(ba)
	ba_alias := C.struct_miqt_string{}
	if len(ba) > 0 {
		ba_alias.data = (*C.char)(unsafe.Pointer(&ba[0]))
	} else {
		ba_alias.data = (*C.char)(unsafe.Pointer(nil))
	}
	ba_alias.len = C.size_t(len(ba))
	var _ms C.struct_miqt_string = C.QTextDecoder_toUnicodeWithBa(this.h, ba_alias)
	_ret := C.GoStringN(_ms.data, C.int(int64(_ms.len)))
	C.free(unsafe.Pointer(_ms.data))
	return _ret
}

func (this *QTextDecoder) HasFailure() bool {
	defer runtime.KeepAlive(this)
	return (bool)(C.QTextDecoder_hasFailure(this.h))
}

func (this *QTextDecoder) NeedsMoreData() bool {
	defer runtime.KeepAlive(this)
	return (bool)(C.QTextDecoder_needsMoreData(this.h))
}

// Delete this object from C++ memory.
func (this *QTextDecoder) Delete() {
	C.QTextDecoder_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
func (this *QTextDecoder) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QTextDecoder_delete((*C.QTextDecoder)(gc[0]))
	})
	this.miqtSetGC(gc)
}

type QTextCodec__ConverterState struct {
	h  *C.QTextCodec__ConverterState
	gc *[1]unsafe.Pointer
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QTextCodec__ConverterState) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
}

func (this *QTextCodec__ConverterState) cPointer() *C.QTextCodec__ConverterState {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QTextCodec__ConverterState) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQTextCodec__ConverterState constructs the type using only CGO pointers.
func newQTextCodec__ConverterState(h *C.QTextCodec__ConverterState) *QTextCodec__ConverterState {
	if h == nil {
		return nil
	}

	return &QTextCodec__ConverterState{h: h}
}

// UnsafeNewQTextCodec__ConverterState constructs the type using only unsafe pointers.
func UnsafeNewQTextCodec__ConverterState(h unsafe.Pointer) *QTextCodec__ConverterState {
	return newQTextCodec__ConverterState((*C.QTextCodec__ConverterState)(h))
}

// NewQTextCodec__ConverterState constructs a new QTextCodec::ConverterState object.
func NewQTextCodec__ConverterState() *QTextCodec__ConverterState {

	return newQTextCodec__ConverterState(C.QTextCodec__ConverterState_new())
}

// NewQTextCodec__ConverterState2 constructs a new QTextCodec::ConverterState object.
func NewQTextCodec__ConverterState2(f QTextCodec__ConversionFlag) *QTextCodec__ConverterState {

	return newQTextCodec__ConverterState(C.QTextCodec__ConverterState_new2((C.int)(f)))
}

func (this *QTextCodec__ConverterState) Flags() QTextCodec__ConversionFlag {
	defer runtime.KeepAlive(this)
	return (QTextCodec__ConversionFlag)(C.QTextCodec__ConverterState_flags(this.h))
}

func (this *QTextCodec__ConverterState) SetFlags(flags QTextCodec__ConversionFlag) {
	defer runtime.KeepAlive(this)
	C.QTextCodec__ConverterState_setFlags(this.h, (C.int)(flags))
}

func (this *QTextCodec__ConverterState) RemainingChars() int {
	defer runtime.KeepAlive(this)
	return (int)(C.QTextCodec__ConverterState_remainingChars(this.h))
}

func (this *QTextCodec__ConverterState) SetRemainingChars(remainingChars int) {
	defer runtime.KeepAlive(this)
	C.QTextCodec__ConverterState_setRemainingChars(this.h, (C.int)(remainingChars))
}

func (this *QTextCodec__ConverterState) InvalidChars() int {
	defer runtime.KeepAlive(this)
	return (int)(C.QTextCodec__ConverterState_invalidChars(this.h))
}

func (this *QTextCodec__ConverterState) SetInvalidChars(invalidChars int) {
	defer runtime.KeepAlive(this)
	C.QTextCodec__ConverterState_setInvalidChars(this.h, (C.int)(invalidChars))
}

// Delete this object from C++ memory.
func (this *QTextCodec__ConverterState) Delete() {
	C.QTextCodec__ConverterState_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
func (this *QTextCodec__ConverterState) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QTextCodec__ConverterState_delete((*C.QTextCodec__ConverterState)(gc[0]))
	})
	this.miqtSetGC(gc)
}
