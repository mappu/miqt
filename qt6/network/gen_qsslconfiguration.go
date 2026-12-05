package network

/*

#include "gen_qsslconfiguration.h"
#include <stdlib.h>

*/
import "C"

import (
	"github.com/mappu/miqt/qt6"
	"runtime"
	"unsafe"
)

type QSslConfiguration__NextProtocolNegotiationStatus int

const (
	QSslConfiguration__NextProtocolNegotiationNone        QSslConfiguration__NextProtocolNegotiationStatus = 0
	QSslConfiguration__NextProtocolNegotiationNegotiated  QSslConfiguration__NextProtocolNegotiationStatus = 1
	QSslConfiguration__NextProtocolNegotiationUnsupported QSslConfiguration__NextProtocolNegotiationStatus = 2
)

type QSslConfiguration struct {
	h  *C.QSslConfiguration
	gc *[1]unsafe.Pointer
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QSslConfiguration) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
}

func (this *QSslConfiguration) cPointer() *C.QSslConfiguration {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QSslConfiguration) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQSslConfiguration constructs the type using only CGO pointers.
func newQSslConfiguration(h *C.QSslConfiguration) *QSslConfiguration {
	if h == nil {
		return nil
	}

	return &QSslConfiguration{h: h}
}

// UnsafeNewQSslConfiguration constructs the type using only unsafe pointers.
func UnsafeNewQSslConfiguration(h unsafe.Pointer) *QSslConfiguration {
	return newQSslConfiguration((*C.QSslConfiguration)(h))
}

// NewQSslConfiguration constructs a new QSslConfiguration object.
func NewQSslConfiguration() *QSslConfiguration {

	return newQSslConfiguration(C.QSslConfiguration_new())
}

// NewQSslConfiguration2 constructs a new QSslConfiguration object.
func NewQSslConfiguration2(other *QSslConfiguration) *QSslConfiguration {
	defer runtime.KeepAlive(other)

	return newQSslConfiguration(C.QSslConfiguration_new2(other.cPointer()))
}

func (this *QSslConfiguration) OperatorAssign(other *QSslConfiguration) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(other)
	C.QSslConfiguration_operatorAssign(this.h, other.cPointer())
}

func (this *QSslConfiguration) Swap(other *QSslConfiguration) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(other)
	C.QSslConfiguration_swap(this.h, other.cPointer())
}

func (this *QSslConfiguration) OperatorEqual(other *QSslConfiguration) bool {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(other)
	return (bool)(C.QSslConfiguration_operatorEqual(this.h, other.cPointer()))
}

func (this *QSslConfiguration) OperatorNotEqual(other *QSslConfiguration) bool {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(other)
	return (bool)(C.QSslConfiguration_operatorNotEqual(this.h, other.cPointer()))
}

func (this *QSslConfiguration) IsNull() bool {
	defer runtime.KeepAlive(this)
	return (bool)(C.QSslConfiguration_isNull(this.h))
}

func (this *QSslConfiguration) Protocol() QSsl__SslProtocol {
	defer runtime.KeepAlive(this)
	return (QSsl__SslProtocol)(C.QSslConfiguration_protocol(this.h))
}

func (this *QSslConfiguration) SetProtocol(protocol QSsl__SslProtocol) {
	defer runtime.KeepAlive(this)
	C.QSslConfiguration_setProtocol(this.h, (C.int)(protocol))
}

func (this *QSslConfiguration) PeerVerifyMode() QSslSocket__PeerVerifyMode {
	defer runtime.KeepAlive(this)
	return (QSslSocket__PeerVerifyMode)(C.QSslConfiguration_peerVerifyMode(this.h))
}

func (this *QSslConfiguration) SetPeerVerifyMode(mode QSslSocket__PeerVerifyMode) {
	defer runtime.KeepAlive(this)
	C.QSslConfiguration_setPeerVerifyMode(this.h, (C.int)(mode))
}

func (this *QSslConfiguration) PeerVerifyDepth() int {
	defer runtime.KeepAlive(this)
	return (int)(C.QSslConfiguration_peerVerifyDepth(this.h))
}

func (this *QSslConfiguration) SetPeerVerifyDepth(depth int) {
	defer runtime.KeepAlive(this)
	C.QSslConfiguration_setPeerVerifyDepth(this.h, (C.int)(depth))
}

func (this *QSslConfiguration) LocalCertificateChain() []QSslCertificate {
	defer runtime.KeepAlive(this)
	var _ma C.struct_miqt_array = C.QSslConfiguration_localCertificateChain(this.h)
	_ret := make([]QSslCertificate, int(_ma.len))
	_outCast := unsafe.Slice((**C.QSslCertificate)(unsafe.Pointer(_ma.data)), int(_ma.len))
	for i := 0; i < int(_ma.len); i++ {
		_lv_goptr := newQSslCertificate(_outCast[i])
		_lv_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
		_ret[i] = *_lv_goptr
	}
	return _ret
}

func (this *QSslConfiguration) SetLocalCertificateChain(localChain []QSslCertificate) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(localChain)
	localChain_CArray_ptr := (**C.QSslCertificate)(C.malloc(C.size_t(8 * len(localChain))))
	defer C.free(unsafe.Pointer(localChain_CArray_ptr))
	localChain_CArray := unsafe.Slice(localChain_CArray_ptr, len(localChain))
	for i := range localChain {
		localChain_CArray[i] = localChain[i].cPointer()
	}
	localChain_ma := C.struct_miqt_array{len: C.size_t(len(localChain)), data: unsafe.Pointer(localChain_CArray_ptr)}
	C.QSslConfiguration_setLocalCertificateChain(this.h, localChain_ma)
}

func (this *QSslConfiguration) LocalCertificate() *QSslCertificate {
	defer runtime.KeepAlive(this)
	_goptr := newQSslCertificate(C.QSslConfiguration_localCertificate(this.h))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QSslConfiguration) SetLocalCertificate(certificate *QSslCertificate) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(certificate)
	C.QSslConfiguration_setLocalCertificate(this.h, certificate.cPointer())
}

func (this *QSslConfiguration) PeerCertificate() *QSslCertificate {
	defer runtime.KeepAlive(this)
	_goptr := newQSslCertificate(C.QSslConfiguration_peerCertificate(this.h))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QSslConfiguration) PeerCertificateChain() []QSslCertificate {
	defer runtime.KeepAlive(this)
	var _ma C.struct_miqt_array = C.QSslConfiguration_peerCertificateChain(this.h)
	_ret := make([]QSslCertificate, int(_ma.len))
	_outCast := unsafe.Slice((**C.QSslCertificate)(unsafe.Pointer(_ma.data)), int(_ma.len))
	for i := 0; i < int(_ma.len); i++ {
		_lv_goptr := newQSslCertificate(_outCast[i])
		_lv_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
		_ret[i] = *_lv_goptr
	}
	return _ret
}

func (this *QSslConfiguration) SessionCipher() *QSslCipher {
	defer runtime.KeepAlive(this)
	_goptr := newQSslCipher(C.QSslConfiguration_sessionCipher(this.h))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QSslConfiguration) SessionProtocol() QSsl__SslProtocol {
	defer runtime.KeepAlive(this)
	return (QSsl__SslProtocol)(C.QSslConfiguration_sessionProtocol(this.h))
}

func (this *QSslConfiguration) PrivateKey() *QSslKey {
	defer runtime.KeepAlive(this)
	_goptr := newQSslKey(C.QSslConfiguration_privateKey(this.h))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QSslConfiguration) SetPrivateKey(key *QSslKey) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(key)
	C.QSslConfiguration_setPrivateKey(this.h, key.cPointer())
}

func (this *QSslConfiguration) Ciphers() []QSslCipher {
	defer runtime.KeepAlive(this)
	var _ma C.struct_miqt_array = C.QSslConfiguration_ciphers(this.h)
	_ret := make([]QSslCipher, int(_ma.len))
	_outCast := unsafe.Slice((**C.QSslCipher)(unsafe.Pointer(_ma.data)), int(_ma.len))
	for i := 0; i < int(_ma.len); i++ {
		_lv_goptr := newQSslCipher(_outCast[i])
		_lv_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
		_ret[i] = *_lv_goptr
	}
	return _ret
}

func (this *QSslConfiguration) SetCiphers(ciphers []QSslCipher) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(ciphers)
	ciphers_CArray_ptr := (**C.QSslCipher)(C.malloc(C.size_t(8 * len(ciphers))))
	defer C.free(unsafe.Pointer(ciphers_CArray_ptr))
	ciphers_CArray := unsafe.Slice(ciphers_CArray_ptr, len(ciphers))
	for i := range ciphers {
		ciphers_CArray[i] = ciphers[i].cPointer()
	}
	ciphers_ma := C.struct_miqt_array{len: C.size_t(len(ciphers)), data: unsafe.Pointer(ciphers_CArray_ptr)}
	C.QSslConfiguration_setCiphers(this.h, ciphers_ma)
}

func (this *QSslConfiguration) SetCiphersWithCiphers(ciphers string) {
	defer runtime.KeepAlive(this)
	ciphers_ms := C.struct_miqt_string{}
	ciphers_ms.data = C.CString(ciphers)
	ciphers_ms.len = C.size_t(len(ciphers))
	defer C.free(unsafe.Pointer(ciphers_ms.data))
	C.QSslConfiguration_setCiphersWithCiphers(this.h, ciphers_ms)
}

func QSslConfiguration_SupportedCiphers() []QSslCipher {
	var _ma C.struct_miqt_array = C.QSslConfiguration_supportedCiphers()
	_ret := make([]QSslCipher, int(_ma.len))
	_outCast := unsafe.Slice((**C.QSslCipher)(unsafe.Pointer(_ma.data)), int(_ma.len))
	for i := 0; i < int(_ma.len); i++ {
		_lv_goptr := newQSslCipher(_outCast[i])
		_lv_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
		_ret[i] = *_lv_goptr
	}
	return _ret
}

func (this *QSslConfiguration) CaCertificates() []QSslCertificate {
	defer runtime.KeepAlive(this)
	var _ma C.struct_miqt_array = C.QSslConfiguration_caCertificates(this.h)
	_ret := make([]QSslCertificate, int(_ma.len))
	_outCast := unsafe.Slice((**C.QSslCertificate)(unsafe.Pointer(_ma.data)), int(_ma.len))
	for i := 0; i < int(_ma.len); i++ {
		_lv_goptr := newQSslCertificate(_outCast[i])
		_lv_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
		_ret[i] = *_lv_goptr
	}
	return _ret
}

func (this *QSslConfiguration) SetCaCertificates(certificates []QSslCertificate) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(certificates)
	certificates_CArray_ptr := (**C.QSslCertificate)(C.malloc(C.size_t(8 * len(certificates))))
	defer C.free(unsafe.Pointer(certificates_CArray_ptr))
	certificates_CArray := unsafe.Slice(certificates_CArray_ptr, len(certificates))
	for i := range certificates {
		certificates_CArray[i] = certificates[i].cPointer()
	}
	certificates_ma := C.struct_miqt_array{len: C.size_t(len(certificates)), data: unsafe.Pointer(certificates_CArray_ptr)}
	C.QSslConfiguration_setCaCertificates(this.h, certificates_ma)
}

func (this *QSslConfiguration) AddCaCertificates(path string) bool {
	defer runtime.KeepAlive(this)
	path_ms := C.struct_miqt_string{}
	path_ms.data = C.CString(path)
	path_ms.len = C.size_t(len(path))
	defer C.free(unsafe.Pointer(path_ms.data))
	return (bool)(C.QSslConfiguration_addCaCertificates(this.h, path_ms))
}

func (this *QSslConfiguration) AddCaCertificate(certificate *QSslCertificate) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(certificate)
	C.QSslConfiguration_addCaCertificate(this.h, certificate.cPointer())
}

func (this *QSslConfiguration) AddCaCertificatesWithCertificates(certificates []QSslCertificate) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(certificates)
	certificates_CArray_ptr := (**C.QSslCertificate)(C.malloc(C.size_t(8 * len(certificates))))
	defer C.free(unsafe.Pointer(certificates_CArray_ptr))
	certificates_CArray := unsafe.Slice(certificates_CArray_ptr, len(certificates))
	for i := range certificates {
		certificates_CArray[i] = certificates[i].cPointer()
	}
	certificates_ma := C.struct_miqt_array{len: C.size_t(len(certificates)), data: unsafe.Pointer(certificates_CArray_ptr)}
	C.QSslConfiguration_addCaCertificatesWithCertificates(this.h, certificates_ma)
}

func QSslConfiguration_SystemCaCertificates() []QSslCertificate {
	var _ma C.struct_miqt_array = C.QSslConfiguration_systemCaCertificates()
	_ret := make([]QSslCertificate, int(_ma.len))
	_outCast := unsafe.Slice((**C.QSslCertificate)(unsafe.Pointer(_ma.data)), int(_ma.len))
	for i := 0; i < int(_ma.len); i++ {
		_lv_goptr := newQSslCertificate(_outCast[i])
		_lv_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
		_ret[i] = *_lv_goptr
	}
	return _ret
}

func (this *QSslConfiguration) SetSslOption(option QSsl__SslOption, on bool) {
	defer runtime.KeepAlive(this)
	C.QSslConfiguration_setSslOption(this.h, (C.int)(option), (C.bool)(on))
}

func (this *QSslConfiguration) TestSslOption(option QSsl__SslOption) bool {
	defer runtime.KeepAlive(this)
	return (bool)(C.QSslConfiguration_testSslOption(this.h, (C.int)(option)))
}

func (this *QSslConfiguration) SessionTicket() []byte {
	defer runtime.KeepAlive(this)
	var _bytearray C.struct_miqt_string = C.QSslConfiguration_sessionTicket(this.h)
	_ret := C.GoBytes(unsafe.Pointer(_bytearray.data), C.int(int64(_bytearray.len)))
	C.free(unsafe.Pointer(_bytearray.data))
	return _ret
}

func (this *QSslConfiguration) SetSessionTicket(sessionTicket []byte) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(sessionTicket)
	sessionTicket_alias := C.struct_miqt_string{}
	if len(sessionTicket) > 0 {
		sessionTicket_alias.data = (*C.char)(unsafe.Pointer(&sessionTicket[0]))
	} else {
		sessionTicket_alias.data = (*C.char)(unsafe.Pointer(nil))
	}
	sessionTicket_alias.len = C.size_t(len(sessionTicket))
	C.QSslConfiguration_setSessionTicket(this.h, sessionTicket_alias)
}

func (this *QSslConfiguration) SessionTicketLifeTimeHint() int {
	defer runtime.KeepAlive(this)
	return (int)(C.QSslConfiguration_sessionTicketLifeTimeHint(this.h))
}

func (this *QSslConfiguration) EphemeralServerKey() *QSslKey {
	defer runtime.KeepAlive(this)
	_goptr := newQSslKey(C.QSslConfiguration_ephemeralServerKey(this.h))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QSslConfiguration) EllipticCurves() []QSslEllipticCurve {
	defer runtime.KeepAlive(this)
	var _ma C.struct_miqt_array = C.QSslConfiguration_ellipticCurves(this.h)
	_ret := make([]QSslEllipticCurve, int(_ma.len))
	_outCast := unsafe.Slice((**C.QSslEllipticCurve)(unsafe.Pointer(_ma.data)), int(_ma.len))
	for i := 0; i < int(_ma.len); i++ {
		_lv_goptr := newQSslEllipticCurve(_outCast[i])
		_lv_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
		_ret[i] = *_lv_goptr
	}
	return _ret
}

func (this *QSslConfiguration) SetEllipticCurves(curves []QSslEllipticCurve) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(curves)
	curves_CArray_ptr := (**C.QSslEllipticCurve)(C.malloc(C.size_t(8 * len(curves))))
	defer C.free(unsafe.Pointer(curves_CArray_ptr))
	curves_CArray := unsafe.Slice(curves_CArray_ptr, len(curves))
	for i := range curves {
		curves_CArray[i] = curves[i].cPointer()
	}
	curves_ma := C.struct_miqt_array{len: C.size_t(len(curves)), data: unsafe.Pointer(curves_CArray_ptr)}
	C.QSslConfiguration_setEllipticCurves(this.h, curves_ma)
}

func QSslConfiguration_SupportedEllipticCurves() []QSslEllipticCurve {
	var _ma C.struct_miqt_array = C.QSslConfiguration_supportedEllipticCurves()
	_ret := make([]QSslEllipticCurve, int(_ma.len))
	_outCast := unsafe.Slice((**C.QSslEllipticCurve)(unsafe.Pointer(_ma.data)), int(_ma.len))
	for i := 0; i < int(_ma.len); i++ {
		_lv_goptr := newQSslEllipticCurve(_outCast[i])
		_lv_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
		_ret[i] = *_lv_goptr
	}
	return _ret
}

func (this *QSslConfiguration) PreSharedKeyIdentityHint() []byte {
	defer runtime.KeepAlive(this)
	var _bytearray C.struct_miqt_string = C.QSslConfiguration_preSharedKeyIdentityHint(this.h)
	_ret := C.GoBytes(unsafe.Pointer(_bytearray.data), C.int(int64(_bytearray.len)))
	C.free(unsafe.Pointer(_bytearray.data))
	return _ret
}

func (this *QSslConfiguration) SetPreSharedKeyIdentityHint(hint []byte) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(hint)
	hint_alias := C.struct_miqt_string{}
	if len(hint) > 0 {
		hint_alias.data = (*C.char)(unsafe.Pointer(&hint[0]))
	} else {
		hint_alias.data = (*C.char)(unsafe.Pointer(nil))
	}
	hint_alias.len = C.size_t(len(hint))
	C.QSslConfiguration_setPreSharedKeyIdentityHint(this.h, hint_alias)
}

func (this *QSslConfiguration) DiffieHellmanParameters() *QSslDiffieHellmanParameters {
	defer runtime.KeepAlive(this)
	_goptr := newQSslDiffieHellmanParameters(C.QSslConfiguration_diffieHellmanParameters(this.h))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QSslConfiguration) SetDiffieHellmanParameters(dhparams *QSslDiffieHellmanParameters) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(dhparams)
	C.QSslConfiguration_setDiffieHellmanParameters(this.h, dhparams.cPointer())
}

func (this *QSslConfiguration) SetBackendConfigurationOption(name []byte, value *qt6.QVariant) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(name)
	defer runtime.KeepAlive(value)
	name_alias := C.struct_miqt_string{}
	if len(name) > 0 {
		name_alias.data = (*C.char)(unsafe.Pointer(&name[0]))
	} else {
		name_alias.data = (*C.char)(unsafe.Pointer(nil))
	}
	name_alias.len = C.size_t(len(name))
	C.QSslConfiguration_setBackendConfigurationOption(this.h, name_alias, (*C.QVariant)(value.UnsafePointer()))
}

func (this *QSslConfiguration) SetBackendConfiguration() {
	defer runtime.KeepAlive(this)
	C.QSslConfiguration_setBackendConfiguration(this.h)
}

func QSslConfiguration_DefaultConfiguration() *QSslConfiguration {
	_goptr := newQSslConfiguration(C.QSslConfiguration_defaultConfiguration())
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func QSslConfiguration_SetDefaultConfiguration(configuration *QSslConfiguration) {
	defer runtime.KeepAlive(configuration)
	C.QSslConfiguration_setDefaultConfiguration(configuration.cPointer())
}

func (this *QSslConfiguration) DtlsCookieVerificationEnabled() bool {
	defer runtime.KeepAlive(this)
	return (bool)(C.QSslConfiguration_dtlsCookieVerificationEnabled(this.h))
}

func (this *QSslConfiguration) SetDtlsCookieVerificationEnabled(enable bool) {
	defer runtime.KeepAlive(this)
	C.QSslConfiguration_setDtlsCookieVerificationEnabled(this.h, (C.bool)(enable))
}

func QSslConfiguration_DefaultDtlsConfiguration() *QSslConfiguration {
	_goptr := newQSslConfiguration(C.QSslConfiguration_defaultDtlsConfiguration())
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func QSslConfiguration_SetDefaultDtlsConfiguration(configuration *QSslConfiguration) {
	defer runtime.KeepAlive(configuration)
	C.QSslConfiguration_setDefaultDtlsConfiguration(configuration.cPointer())
}

func (this *QSslConfiguration) HandshakeMustInterruptOnError() bool {
	defer runtime.KeepAlive(this)
	return (bool)(C.QSslConfiguration_handshakeMustInterruptOnError(this.h))
}

func (this *QSslConfiguration) SetHandshakeMustInterruptOnError(interrupt bool) {
	defer runtime.KeepAlive(this)
	C.QSslConfiguration_setHandshakeMustInterruptOnError(this.h, (C.bool)(interrupt))
}

func (this *QSslConfiguration) MissingCertificateIsFatal() bool {
	defer runtime.KeepAlive(this)
	return (bool)(C.QSslConfiguration_missingCertificateIsFatal(this.h))
}

func (this *QSslConfiguration) SetMissingCertificateIsFatal(cannotRecover bool) {
	defer runtime.KeepAlive(this)
	C.QSslConfiguration_setMissingCertificateIsFatal(this.h, (C.bool)(cannotRecover))
}

func (this *QSslConfiguration) SetOcspStaplingEnabled(enable bool) {
	defer runtime.KeepAlive(this)
	C.QSslConfiguration_setOcspStaplingEnabled(this.h, (C.bool)(enable))
}

func (this *QSslConfiguration) OcspStaplingEnabled() bool {
	defer runtime.KeepAlive(this)
	return (bool)(C.QSslConfiguration_ocspStaplingEnabled(this.h))
}

func (this *QSslConfiguration) SetAllowedNextProtocols(protocols [][]byte) {
	defer runtime.KeepAlive(this)
	protocols_CArray_ptr := (*C.struct_miqt_string)(C.malloc(C.size_t(int(unsafe.Sizeof(C.struct_miqt_string{})) * len(protocols))))
	defer C.free(unsafe.Pointer(protocols_CArray_ptr))
	protocols_CArray := unsafe.Slice(protocols_CArray_ptr, len(protocols))
	for i := range protocols {
		protocols_i_alias := C.struct_miqt_string{}
		if len(protocols[i]) > 0 {
			protocols_i_alias.data = (*C.char)(unsafe.Pointer(&protocols[i][0]))
		} else {
			protocols_i_alias.data = (*C.char)(unsafe.Pointer(nil))
		}
		protocols_i_alias.len = C.size_t(len(protocols[i]))
		protocols_CArray[i] = protocols_i_alias
	}
	protocols_ma := C.struct_miqt_array{len: C.size_t(len(protocols)), data: unsafe.Pointer(protocols_CArray_ptr)}
	C.QSslConfiguration_setAllowedNextProtocols(this.h, protocols_ma)
}

func (this *QSslConfiguration) AllowedNextProtocols() [][]byte {
	defer runtime.KeepAlive(this)
	var _ma C.struct_miqt_array = C.QSslConfiguration_allowedNextProtocols(this.h)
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

func (this *QSslConfiguration) NextNegotiatedProtocol() []byte {
	defer runtime.KeepAlive(this)
	var _bytearray C.struct_miqt_string = C.QSslConfiguration_nextNegotiatedProtocol(this.h)
	_ret := C.GoBytes(unsafe.Pointer(_bytearray.data), C.int(int64(_bytearray.len)))
	C.free(unsafe.Pointer(_bytearray.data))
	return _ret
}

func (this *QSslConfiguration) NextProtocolNegotiationStatus() QSslConfiguration__NextProtocolNegotiationStatus {
	defer runtime.KeepAlive(this)
	return (QSslConfiguration__NextProtocolNegotiationStatus)(C.QSslConfiguration_nextProtocolNegotiationStatus(this.h))
}

func (this *QSslConfiguration) AddCaCertificates2(path string, format QSsl__EncodingFormat) bool {
	defer runtime.KeepAlive(this)
	path_ms := C.struct_miqt_string{}
	path_ms.data = C.CString(path)
	path_ms.len = C.size_t(len(path))
	defer C.free(unsafe.Pointer(path_ms.data))
	return (bool)(C.QSslConfiguration_addCaCertificates2(this.h, path_ms, (C.int)(format)))
}

func (this *QSslConfiguration) AddCaCertificates3(path string, format QSsl__EncodingFormat, syntax QSslCertificate__PatternSyntax) bool {
	defer runtime.KeepAlive(this)
	path_ms := C.struct_miqt_string{}
	path_ms.data = C.CString(path)
	path_ms.len = C.size_t(len(path))
	defer C.free(unsafe.Pointer(path_ms.data))
	return (bool)(C.QSslConfiguration_addCaCertificates3(this.h, path_ms, (C.int)(format), (C.int)(syntax)))
}

// Delete this object from C++ memory.
func (this *QSslConfiguration) Delete() {
	C.QSslConfiguration_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
func (this *QSslConfiguration) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QSslConfiguration_delete((*C.QSslConfiguration)(gc[0]))
	})
	this.miqtSetGC(gc)
}
