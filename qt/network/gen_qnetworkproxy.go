package network

/*

#include "gen_qnetworkproxy.h"
#include <stdlib.h>

*/
import "C"

import (
	"github.com/mappu/miqt/qt"
	"runtime"
	"runtime/cgo"
	"unsafe"
)

type QNetworkProxyQuery__QueryType int

const (
	QNetworkProxyQuery__TcpSocket  QNetworkProxyQuery__QueryType = 0
	QNetworkProxyQuery__UdpSocket  QNetworkProxyQuery__QueryType = 1
	QNetworkProxyQuery__SctpSocket QNetworkProxyQuery__QueryType = 2
	QNetworkProxyQuery__TcpServer  QNetworkProxyQuery__QueryType = 100
	QNetworkProxyQuery__UrlRequest QNetworkProxyQuery__QueryType = 101
	QNetworkProxyQuery__SctpServer QNetworkProxyQuery__QueryType = 102
)

type QNetworkProxy__ProxyType int

const (
	QNetworkProxy__DefaultProxy     QNetworkProxy__ProxyType = 0
	QNetworkProxy__Socks5Proxy      QNetworkProxy__ProxyType = 1
	QNetworkProxy__NoProxy          QNetworkProxy__ProxyType = 2
	QNetworkProxy__HttpProxy        QNetworkProxy__ProxyType = 3
	QNetworkProxy__HttpCachingProxy QNetworkProxy__ProxyType = 4
	QNetworkProxy__FtpCachingProxy  QNetworkProxy__ProxyType = 5
)

type QNetworkProxy__Capability int

const (
	QNetworkProxy__TunnelingCapability      QNetworkProxy__Capability = 1
	QNetworkProxy__ListeningCapability      QNetworkProxy__Capability = 2
	QNetworkProxy__UdpTunnelingCapability   QNetworkProxy__Capability = 4
	QNetworkProxy__CachingCapability        QNetworkProxy__Capability = 8
	QNetworkProxy__HostNameLookupCapability QNetworkProxy__Capability = 16
	QNetworkProxy__SctpTunnelingCapability  QNetworkProxy__Capability = 32
	QNetworkProxy__SctpListeningCapability  QNetworkProxy__Capability = 64
)

type QNetworkProxyQuery struct {
	h  *C.QNetworkProxyQuery
	gc *[1]unsafe.Pointer
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QNetworkProxyQuery) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
}

func (this *QNetworkProxyQuery) cPointer() *C.QNetworkProxyQuery {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QNetworkProxyQuery) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQNetworkProxyQuery constructs the type using only CGO pointers.
func newQNetworkProxyQuery(h *C.QNetworkProxyQuery) *QNetworkProxyQuery {
	if h == nil {
		return nil
	}

	return &QNetworkProxyQuery{h: h}
}

// UnsafeNewQNetworkProxyQuery constructs the type using only unsafe pointers.
func UnsafeNewQNetworkProxyQuery(h unsafe.Pointer) *QNetworkProxyQuery {
	return newQNetworkProxyQuery((*C.QNetworkProxyQuery)(h))
}

// NewQNetworkProxyQuery constructs a new QNetworkProxyQuery object.
func NewQNetworkProxyQuery() *QNetworkProxyQuery {

	return newQNetworkProxyQuery(C.QNetworkProxyQuery_new())
}

// NewQNetworkProxyQuery2 constructs a new QNetworkProxyQuery object.
func NewQNetworkProxyQuery2(requestUrl *qt.QUrl) *QNetworkProxyQuery {
	defer runtime.KeepAlive(requestUrl)

	return newQNetworkProxyQuery(C.QNetworkProxyQuery_new2((*C.QUrl)(requestUrl.UnsafePointer())))
}

// NewQNetworkProxyQuery3 constructs a new QNetworkProxyQuery object.
func NewQNetworkProxyQuery3(hostname string, port int) *QNetworkProxyQuery {
	hostname_ms := C.struct_miqt_string{}
	hostname_ms.data = C.CString(hostname)
	hostname_ms.len = C.size_t(len(hostname))
	defer C.free(unsafe.Pointer(hostname_ms.data))

	return newQNetworkProxyQuery(C.QNetworkProxyQuery_new3(hostname_ms, (C.int)(port)))
}

// NewQNetworkProxyQuery4 constructs a new QNetworkProxyQuery object.
func NewQNetworkProxyQuery4(bindPort uint16) *QNetworkProxyQuery {

	return newQNetworkProxyQuery(C.QNetworkProxyQuery_new4((C.ushort)(bindPort)))
}

// NewQNetworkProxyQuery5 constructs a new QNetworkProxyQuery object.
func NewQNetworkProxyQuery5(networkConfiguration *QNetworkConfiguration, requestUrl *qt.QUrl) *QNetworkProxyQuery {
	defer runtime.KeepAlive(networkConfiguration)
	defer runtime.KeepAlive(requestUrl)

	return newQNetworkProxyQuery(C.QNetworkProxyQuery_new5(networkConfiguration.cPointer(), (*C.QUrl)(requestUrl.UnsafePointer())))
}

// NewQNetworkProxyQuery6 constructs a new QNetworkProxyQuery object.
func NewQNetworkProxyQuery6(networkConfiguration *QNetworkConfiguration, hostname string, port int) *QNetworkProxyQuery {
	defer runtime.KeepAlive(networkConfiguration)
	hostname_ms := C.struct_miqt_string{}
	hostname_ms.data = C.CString(hostname)
	hostname_ms.len = C.size_t(len(hostname))
	defer C.free(unsafe.Pointer(hostname_ms.data))

	return newQNetworkProxyQuery(C.QNetworkProxyQuery_new6(networkConfiguration.cPointer(), hostname_ms, (C.int)(port)))
}

// NewQNetworkProxyQuery7 constructs a new QNetworkProxyQuery object.
func NewQNetworkProxyQuery7(networkConfiguration *QNetworkConfiguration, bindPort uint16) *QNetworkProxyQuery {
	defer runtime.KeepAlive(networkConfiguration)

	return newQNetworkProxyQuery(C.QNetworkProxyQuery_new7(networkConfiguration.cPointer(), (C.ushort)(bindPort)))
}

// NewQNetworkProxyQuery8 constructs a new QNetworkProxyQuery object.
func NewQNetworkProxyQuery8(other *QNetworkProxyQuery) *QNetworkProxyQuery {
	defer runtime.KeepAlive(other)

	return newQNetworkProxyQuery(C.QNetworkProxyQuery_new8(other.cPointer()))
}

// NewQNetworkProxyQuery9 constructs a new QNetworkProxyQuery object.
func NewQNetworkProxyQuery9(requestUrl *qt.QUrl, queryType QNetworkProxyQuery__QueryType) *QNetworkProxyQuery {
	defer runtime.KeepAlive(requestUrl)

	return newQNetworkProxyQuery(C.QNetworkProxyQuery_new9((*C.QUrl)(requestUrl.UnsafePointer()), (C.int)(queryType)))
}

// NewQNetworkProxyQuery10 constructs a new QNetworkProxyQuery object.
func NewQNetworkProxyQuery10(hostname string, port int, protocolTag string) *QNetworkProxyQuery {
	hostname_ms := C.struct_miqt_string{}
	hostname_ms.data = C.CString(hostname)
	hostname_ms.len = C.size_t(len(hostname))
	defer C.free(unsafe.Pointer(hostname_ms.data))
	protocolTag_ms := C.struct_miqt_string{}
	protocolTag_ms.data = C.CString(protocolTag)
	protocolTag_ms.len = C.size_t(len(protocolTag))
	defer C.free(unsafe.Pointer(protocolTag_ms.data))

	return newQNetworkProxyQuery(C.QNetworkProxyQuery_new10(hostname_ms, (C.int)(port), protocolTag_ms))
}

// NewQNetworkProxyQuery11 constructs a new QNetworkProxyQuery object.
func NewQNetworkProxyQuery11(hostname string, port int, protocolTag string, queryType QNetworkProxyQuery__QueryType) *QNetworkProxyQuery {
	hostname_ms := C.struct_miqt_string{}
	hostname_ms.data = C.CString(hostname)
	hostname_ms.len = C.size_t(len(hostname))
	defer C.free(unsafe.Pointer(hostname_ms.data))
	protocolTag_ms := C.struct_miqt_string{}
	protocolTag_ms.data = C.CString(protocolTag)
	protocolTag_ms.len = C.size_t(len(protocolTag))
	defer C.free(unsafe.Pointer(protocolTag_ms.data))

	return newQNetworkProxyQuery(C.QNetworkProxyQuery_new11(hostname_ms, (C.int)(port), protocolTag_ms, (C.int)(queryType)))
}

// NewQNetworkProxyQuery12 constructs a new QNetworkProxyQuery object.
func NewQNetworkProxyQuery12(bindPort uint16, protocolTag string) *QNetworkProxyQuery {
	protocolTag_ms := C.struct_miqt_string{}
	protocolTag_ms.data = C.CString(protocolTag)
	protocolTag_ms.len = C.size_t(len(protocolTag))
	defer C.free(unsafe.Pointer(protocolTag_ms.data))

	return newQNetworkProxyQuery(C.QNetworkProxyQuery_new12((C.ushort)(bindPort), protocolTag_ms))
}

// NewQNetworkProxyQuery13 constructs a new QNetworkProxyQuery object.
func NewQNetworkProxyQuery13(bindPort uint16, protocolTag string, queryType QNetworkProxyQuery__QueryType) *QNetworkProxyQuery {
	protocolTag_ms := C.struct_miqt_string{}
	protocolTag_ms.data = C.CString(protocolTag)
	protocolTag_ms.len = C.size_t(len(protocolTag))
	defer C.free(unsafe.Pointer(protocolTag_ms.data))

	return newQNetworkProxyQuery(C.QNetworkProxyQuery_new13((C.ushort)(bindPort), protocolTag_ms, (C.int)(queryType)))
}

// NewQNetworkProxyQuery14 constructs a new QNetworkProxyQuery object.
func NewQNetworkProxyQuery14(networkConfiguration *QNetworkConfiguration, requestUrl *qt.QUrl, queryType QNetworkProxyQuery__QueryType) *QNetworkProxyQuery {
	defer runtime.KeepAlive(networkConfiguration)
	defer runtime.KeepAlive(requestUrl)

	return newQNetworkProxyQuery(C.QNetworkProxyQuery_new14(networkConfiguration.cPointer(), (*C.QUrl)(requestUrl.UnsafePointer()), (C.int)(queryType)))
}

// NewQNetworkProxyQuery15 constructs a new QNetworkProxyQuery object.
func NewQNetworkProxyQuery15(networkConfiguration *QNetworkConfiguration, hostname string, port int, protocolTag string) *QNetworkProxyQuery {
	defer runtime.KeepAlive(networkConfiguration)
	hostname_ms := C.struct_miqt_string{}
	hostname_ms.data = C.CString(hostname)
	hostname_ms.len = C.size_t(len(hostname))
	defer C.free(unsafe.Pointer(hostname_ms.data))
	protocolTag_ms := C.struct_miqt_string{}
	protocolTag_ms.data = C.CString(protocolTag)
	protocolTag_ms.len = C.size_t(len(protocolTag))
	defer C.free(unsafe.Pointer(protocolTag_ms.data))

	return newQNetworkProxyQuery(C.QNetworkProxyQuery_new15(networkConfiguration.cPointer(), hostname_ms, (C.int)(port), protocolTag_ms))
}

// NewQNetworkProxyQuery16 constructs a new QNetworkProxyQuery object.
func NewQNetworkProxyQuery16(networkConfiguration *QNetworkConfiguration, hostname string, port int, protocolTag string, queryType QNetworkProxyQuery__QueryType) *QNetworkProxyQuery {
	defer runtime.KeepAlive(networkConfiguration)
	hostname_ms := C.struct_miqt_string{}
	hostname_ms.data = C.CString(hostname)
	hostname_ms.len = C.size_t(len(hostname))
	defer C.free(unsafe.Pointer(hostname_ms.data))
	protocolTag_ms := C.struct_miqt_string{}
	protocolTag_ms.data = C.CString(protocolTag)
	protocolTag_ms.len = C.size_t(len(protocolTag))
	defer C.free(unsafe.Pointer(protocolTag_ms.data))

	return newQNetworkProxyQuery(C.QNetworkProxyQuery_new16(networkConfiguration.cPointer(), hostname_ms, (C.int)(port), protocolTag_ms, (C.int)(queryType)))
}

// NewQNetworkProxyQuery17 constructs a new QNetworkProxyQuery object.
func NewQNetworkProxyQuery17(networkConfiguration *QNetworkConfiguration, bindPort uint16, protocolTag string) *QNetworkProxyQuery {
	defer runtime.KeepAlive(networkConfiguration)
	protocolTag_ms := C.struct_miqt_string{}
	protocolTag_ms.data = C.CString(protocolTag)
	protocolTag_ms.len = C.size_t(len(protocolTag))
	defer C.free(unsafe.Pointer(protocolTag_ms.data))

	return newQNetworkProxyQuery(C.QNetworkProxyQuery_new17(networkConfiguration.cPointer(), (C.ushort)(bindPort), protocolTag_ms))
}

// NewQNetworkProxyQuery18 constructs a new QNetworkProxyQuery object.
func NewQNetworkProxyQuery18(networkConfiguration *QNetworkConfiguration, bindPort uint16, protocolTag string, queryType QNetworkProxyQuery__QueryType) *QNetworkProxyQuery {
	defer runtime.KeepAlive(networkConfiguration)
	protocolTag_ms := C.struct_miqt_string{}
	protocolTag_ms.data = C.CString(protocolTag)
	protocolTag_ms.len = C.size_t(len(protocolTag))
	defer C.free(unsafe.Pointer(protocolTag_ms.data))

	return newQNetworkProxyQuery(C.QNetworkProxyQuery_new18(networkConfiguration.cPointer(), (C.ushort)(bindPort), protocolTag_ms, (C.int)(queryType)))
}

func (this *QNetworkProxyQuery) OperatorAssign(other *QNetworkProxyQuery) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(other)
	C.QNetworkProxyQuery_operatorAssign(this.h, other.cPointer())
}

func (this *QNetworkProxyQuery) Swap(other *QNetworkProxyQuery) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(other)
	C.QNetworkProxyQuery_swap(this.h, other.cPointer())
}

func (this *QNetworkProxyQuery) OperatorEqual(other *QNetworkProxyQuery) bool {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(other)
	return (bool)(C.QNetworkProxyQuery_operatorEqual(this.h, other.cPointer()))
}

func (this *QNetworkProxyQuery) OperatorNotEqual(other *QNetworkProxyQuery) bool {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(other)
	return (bool)(C.QNetworkProxyQuery_operatorNotEqual(this.h, other.cPointer()))
}

func (this *QNetworkProxyQuery) QueryType() QNetworkProxyQuery__QueryType {
	defer runtime.KeepAlive(this)
	return (QNetworkProxyQuery__QueryType)(C.QNetworkProxyQuery_queryType(this.h))
}

func (this *QNetworkProxyQuery) SetQueryType(typeVal QNetworkProxyQuery__QueryType) {
	defer runtime.KeepAlive(this)
	C.QNetworkProxyQuery_setQueryType(this.h, (C.int)(typeVal))
}

func (this *QNetworkProxyQuery) PeerPort() int {
	defer runtime.KeepAlive(this)
	return (int)(C.QNetworkProxyQuery_peerPort(this.h))
}

func (this *QNetworkProxyQuery) SetPeerPort(port int) {
	defer runtime.KeepAlive(this)
	C.QNetworkProxyQuery_setPeerPort(this.h, (C.int)(port))
}

func (this *QNetworkProxyQuery) PeerHostName() string {
	defer runtime.KeepAlive(this)
	var _ms C.struct_miqt_string = C.QNetworkProxyQuery_peerHostName(this.h)
	_ret := C.GoStringN(_ms.data, C.int(int64(_ms.len)))
	C.free(unsafe.Pointer(_ms.data))
	return _ret
}

func (this *QNetworkProxyQuery) SetPeerHostName(hostname string) {
	defer runtime.KeepAlive(this)
	hostname_ms := C.struct_miqt_string{}
	hostname_ms.data = C.CString(hostname)
	hostname_ms.len = C.size_t(len(hostname))
	defer C.free(unsafe.Pointer(hostname_ms.data))
	C.QNetworkProxyQuery_setPeerHostName(this.h, hostname_ms)
}

func (this *QNetworkProxyQuery) LocalPort() int {
	defer runtime.KeepAlive(this)
	return (int)(C.QNetworkProxyQuery_localPort(this.h))
}

func (this *QNetworkProxyQuery) SetLocalPort(port int) {
	defer runtime.KeepAlive(this)
	C.QNetworkProxyQuery_setLocalPort(this.h, (C.int)(port))
}

func (this *QNetworkProxyQuery) ProtocolTag() string {
	defer runtime.KeepAlive(this)
	var _ms C.struct_miqt_string = C.QNetworkProxyQuery_protocolTag(this.h)
	_ret := C.GoStringN(_ms.data, C.int(int64(_ms.len)))
	C.free(unsafe.Pointer(_ms.data))
	return _ret
}

func (this *QNetworkProxyQuery) SetProtocolTag(protocolTag string) {
	defer runtime.KeepAlive(this)
	protocolTag_ms := C.struct_miqt_string{}
	protocolTag_ms.data = C.CString(protocolTag)
	protocolTag_ms.len = C.size_t(len(protocolTag))
	defer C.free(unsafe.Pointer(protocolTag_ms.data))
	C.QNetworkProxyQuery_setProtocolTag(this.h, protocolTag_ms)
}

func (this *QNetworkProxyQuery) Url() *qt.QUrl {
	defer runtime.KeepAlive(this)
	_goptr := qt.UnsafeNewQUrl(unsafe.Pointer(C.QNetworkProxyQuery_url(this.h)))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QNetworkProxyQuery) SetUrl(url *qt.QUrl) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(url)
	C.QNetworkProxyQuery_setUrl(this.h, (*C.QUrl)(url.UnsafePointer()))
}

func (this *QNetworkProxyQuery) NetworkConfiguration() *QNetworkConfiguration {
	defer runtime.KeepAlive(this)
	_goptr := newQNetworkConfiguration(C.QNetworkProxyQuery_networkConfiguration(this.h))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QNetworkProxyQuery) SetNetworkConfiguration(networkConfiguration *QNetworkConfiguration) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(networkConfiguration)
	C.QNetworkProxyQuery_setNetworkConfiguration(this.h, networkConfiguration.cPointer())
}

// Delete this object from C++ memory.
func (this *QNetworkProxyQuery) Delete() {
	C.QNetworkProxyQuery_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
func (this *QNetworkProxyQuery) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QNetworkProxyQuery_delete((*C.QNetworkProxyQuery)(gc[0]))
	})
	this.miqtSetGC(gc)
}

type QNetworkProxy struct {
	h  *C.QNetworkProxy
	gc *[1]unsafe.Pointer
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QNetworkProxy) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
}

func (this *QNetworkProxy) cPointer() *C.QNetworkProxy {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QNetworkProxy) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQNetworkProxy constructs the type using only CGO pointers.
func newQNetworkProxy(h *C.QNetworkProxy) *QNetworkProxy {
	if h == nil {
		return nil
	}

	return &QNetworkProxy{h: h}
}

// UnsafeNewQNetworkProxy constructs the type using only unsafe pointers.
func UnsafeNewQNetworkProxy(h unsafe.Pointer) *QNetworkProxy {
	return newQNetworkProxy((*C.QNetworkProxy)(h))
}

// NewQNetworkProxy constructs a new QNetworkProxy object.
func NewQNetworkProxy() *QNetworkProxy {

	return newQNetworkProxy(C.QNetworkProxy_new())
}

// NewQNetworkProxy2 constructs a new QNetworkProxy object.
func NewQNetworkProxy2(typeVal QNetworkProxy__ProxyType) *QNetworkProxy {

	return newQNetworkProxy(C.QNetworkProxy_new2((C.int)(typeVal)))
}

// NewQNetworkProxy3 constructs a new QNetworkProxy object.
func NewQNetworkProxy3(other *QNetworkProxy) *QNetworkProxy {
	defer runtime.KeepAlive(other)

	return newQNetworkProxy(C.QNetworkProxy_new3(other.cPointer()))
}

// NewQNetworkProxy4 constructs a new QNetworkProxy object.
func NewQNetworkProxy4(typeVal QNetworkProxy__ProxyType, hostName string) *QNetworkProxy {
	hostName_ms := C.struct_miqt_string{}
	hostName_ms.data = C.CString(hostName)
	hostName_ms.len = C.size_t(len(hostName))
	defer C.free(unsafe.Pointer(hostName_ms.data))

	return newQNetworkProxy(C.QNetworkProxy_new4((C.int)(typeVal), hostName_ms))
}

// NewQNetworkProxy5 constructs a new QNetworkProxy object.
func NewQNetworkProxy5(typeVal QNetworkProxy__ProxyType, hostName string, port uint16) *QNetworkProxy {
	hostName_ms := C.struct_miqt_string{}
	hostName_ms.data = C.CString(hostName)
	hostName_ms.len = C.size_t(len(hostName))
	defer C.free(unsafe.Pointer(hostName_ms.data))

	return newQNetworkProxy(C.QNetworkProxy_new5((C.int)(typeVal), hostName_ms, (C.ushort)(port)))
}

// NewQNetworkProxy6 constructs a new QNetworkProxy object.
func NewQNetworkProxy6(typeVal QNetworkProxy__ProxyType, hostName string, port uint16, user string) *QNetworkProxy {
	hostName_ms := C.struct_miqt_string{}
	hostName_ms.data = C.CString(hostName)
	hostName_ms.len = C.size_t(len(hostName))
	defer C.free(unsafe.Pointer(hostName_ms.data))
	user_ms := C.struct_miqt_string{}
	user_ms.data = C.CString(user)
	user_ms.len = C.size_t(len(user))
	defer C.free(unsafe.Pointer(user_ms.data))

	return newQNetworkProxy(C.QNetworkProxy_new6((C.int)(typeVal), hostName_ms, (C.ushort)(port), user_ms))
}

// NewQNetworkProxy7 constructs a new QNetworkProxy object.
func NewQNetworkProxy7(typeVal QNetworkProxy__ProxyType, hostName string, port uint16, user string, password string) *QNetworkProxy {
	hostName_ms := C.struct_miqt_string{}
	hostName_ms.data = C.CString(hostName)
	hostName_ms.len = C.size_t(len(hostName))
	defer C.free(unsafe.Pointer(hostName_ms.data))
	user_ms := C.struct_miqt_string{}
	user_ms.data = C.CString(user)
	user_ms.len = C.size_t(len(user))
	defer C.free(unsafe.Pointer(user_ms.data))
	password_ms := C.struct_miqt_string{}
	password_ms.data = C.CString(password)
	password_ms.len = C.size_t(len(password))
	defer C.free(unsafe.Pointer(password_ms.data))

	return newQNetworkProxy(C.QNetworkProxy_new7((C.int)(typeVal), hostName_ms, (C.ushort)(port), user_ms, password_ms))
}

func (this *QNetworkProxy) OperatorAssign(other *QNetworkProxy) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(other)
	C.QNetworkProxy_operatorAssign(this.h, other.cPointer())
}

func (this *QNetworkProxy) Swap(other *QNetworkProxy) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(other)
	C.QNetworkProxy_swap(this.h, other.cPointer())
}

func (this *QNetworkProxy) OperatorEqual(other *QNetworkProxy) bool {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(other)
	return (bool)(C.QNetworkProxy_operatorEqual(this.h, other.cPointer()))
}

func (this *QNetworkProxy) OperatorNotEqual(other *QNetworkProxy) bool {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(other)
	return (bool)(C.QNetworkProxy_operatorNotEqual(this.h, other.cPointer()))
}

func (this *QNetworkProxy) SetType(typeVal QNetworkProxy__ProxyType) {
	defer runtime.KeepAlive(this)
	C.QNetworkProxy_setType(this.h, (C.int)(typeVal))
}

func (this *QNetworkProxy) Type() QNetworkProxy__ProxyType {
	defer runtime.KeepAlive(this)
	return (QNetworkProxy__ProxyType)(C.QNetworkProxy_type(this.h))
}

func (this *QNetworkProxy) SetCapabilities(capab QNetworkProxy__Capability) {
	defer runtime.KeepAlive(this)
	C.QNetworkProxy_setCapabilities(this.h, (C.int)(capab))
}

func (this *QNetworkProxy) Capabilities() QNetworkProxy__Capability {
	defer runtime.KeepAlive(this)
	return (QNetworkProxy__Capability)(C.QNetworkProxy_capabilities(this.h))
}

func (this *QNetworkProxy) IsCachingProxy() bool {
	defer runtime.KeepAlive(this)
	return (bool)(C.QNetworkProxy_isCachingProxy(this.h))
}

func (this *QNetworkProxy) IsTransparentProxy() bool {
	defer runtime.KeepAlive(this)
	return (bool)(C.QNetworkProxy_isTransparentProxy(this.h))
}

func (this *QNetworkProxy) SetUser(userName string) {
	defer runtime.KeepAlive(this)
	userName_ms := C.struct_miqt_string{}
	userName_ms.data = C.CString(userName)
	userName_ms.len = C.size_t(len(userName))
	defer C.free(unsafe.Pointer(userName_ms.data))
	C.QNetworkProxy_setUser(this.h, userName_ms)
}

func (this *QNetworkProxy) User() string {
	defer runtime.KeepAlive(this)
	var _ms C.struct_miqt_string = C.QNetworkProxy_user(this.h)
	_ret := C.GoStringN(_ms.data, C.int(int64(_ms.len)))
	C.free(unsafe.Pointer(_ms.data))
	return _ret
}

func (this *QNetworkProxy) SetPassword(password string) {
	defer runtime.KeepAlive(this)
	password_ms := C.struct_miqt_string{}
	password_ms.data = C.CString(password)
	password_ms.len = C.size_t(len(password))
	defer C.free(unsafe.Pointer(password_ms.data))
	C.QNetworkProxy_setPassword(this.h, password_ms)
}

func (this *QNetworkProxy) Password() string {
	defer runtime.KeepAlive(this)
	var _ms C.struct_miqt_string = C.QNetworkProxy_password(this.h)
	_ret := C.GoStringN(_ms.data, C.int(int64(_ms.len)))
	C.free(unsafe.Pointer(_ms.data))
	return _ret
}

func (this *QNetworkProxy) SetHostName(hostName string) {
	defer runtime.KeepAlive(this)
	hostName_ms := C.struct_miqt_string{}
	hostName_ms.data = C.CString(hostName)
	hostName_ms.len = C.size_t(len(hostName))
	defer C.free(unsafe.Pointer(hostName_ms.data))
	C.QNetworkProxy_setHostName(this.h, hostName_ms)
}

func (this *QNetworkProxy) HostName() string {
	defer runtime.KeepAlive(this)
	var _ms C.struct_miqt_string = C.QNetworkProxy_hostName(this.h)
	_ret := C.GoStringN(_ms.data, C.int(int64(_ms.len)))
	C.free(unsafe.Pointer(_ms.data))
	return _ret
}

func (this *QNetworkProxy) SetPort(port uint16) {
	defer runtime.KeepAlive(this)
	C.QNetworkProxy_setPort(this.h, (C.ushort)(port))
}

func (this *QNetworkProxy) Port() uint16 {
	defer runtime.KeepAlive(this)
	return (uint16)(C.QNetworkProxy_port(this.h))
}

func QNetworkProxy_SetApplicationProxy(proxy *QNetworkProxy) {
	defer runtime.KeepAlive(proxy)
	C.QNetworkProxy_setApplicationProxy(proxy.cPointer())
}

func QNetworkProxy_ApplicationProxy() *QNetworkProxy {
	_goptr := newQNetworkProxy(C.QNetworkProxy_applicationProxy())
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QNetworkProxy) Header(header QNetworkRequest__KnownHeaders) *qt.QVariant {
	defer runtime.KeepAlive(this)
	_goptr := qt.UnsafeNewQVariant(unsafe.Pointer(C.QNetworkProxy_header(this.h, (C.int)(header))))
	_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
	return _goptr
}

func (this *QNetworkProxy) SetHeader(header QNetworkRequest__KnownHeaders, value *qt.QVariant) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(value)
	C.QNetworkProxy_setHeader(this.h, (C.int)(header), (*C.QVariant)(value.UnsafePointer()))
}

func (this *QNetworkProxy) HasRawHeader(headerName []byte) bool {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(headerName)
	headerName_alias := C.struct_miqt_string{}
	if len(headerName) > 0 {
		headerName_alias.data = (*C.char)(unsafe.Pointer(&headerName[0]))
	} else {
		headerName_alias.data = (*C.char)(unsafe.Pointer(nil))
	}
	headerName_alias.len = C.size_t(len(headerName))
	return (bool)(C.QNetworkProxy_hasRawHeader(this.h, headerName_alias))
}

func (this *QNetworkProxy) RawHeaderList() [][]byte {
	defer runtime.KeepAlive(this)
	var _ma C.struct_miqt_array = C.QNetworkProxy_rawHeaderList(this.h)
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

func (this *QNetworkProxy) RawHeader(headerName []byte) []byte {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(headerName)
	headerName_alias := C.struct_miqt_string{}
	if len(headerName) > 0 {
		headerName_alias.data = (*C.char)(unsafe.Pointer(&headerName[0]))
	} else {
		headerName_alias.data = (*C.char)(unsafe.Pointer(nil))
	}
	headerName_alias.len = C.size_t(len(headerName))
	var _bytearray C.struct_miqt_string = C.QNetworkProxy_rawHeader(this.h, headerName_alias)
	_ret := C.GoBytes(unsafe.Pointer(_bytearray.data), C.int(int64(_bytearray.len)))
	C.free(unsafe.Pointer(_bytearray.data))
	return _ret
}

func (this *QNetworkProxy) SetRawHeader(headerName []byte, value []byte) {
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
	C.QNetworkProxy_setRawHeader(this.h, headerName_alias, value_alias)
}

// Delete this object from C++ memory.
func (this *QNetworkProxy) Delete() {
	C.QNetworkProxy_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
func (this *QNetworkProxy) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QNetworkProxy_delete((*C.QNetworkProxy)(gc[0]))
	})
	this.miqtSetGC(gc)
}

type QNetworkProxyFactory struct {
	h  *C.QNetworkProxyFactory
	gc *[1]unsafe.Pointer
}

// miqtSetGC shares the GoGC() finalizer object gc with this wrapper
// and its base class wrappers, so that they all keep it alive.
func (this *QNetworkProxyFactory) miqtSetGC(gc *[1]unsafe.Pointer) {
	this.gc = gc
}

func (this *QNetworkProxyFactory) cPointer() *C.QNetworkProxyFactory {
	if this == nil {
		return nil
	}
	return this.h
}

func (this *QNetworkProxyFactory) UnsafePointer() unsafe.Pointer {
	if this == nil {
		return nil
	}
	return unsafe.Pointer(this.h)
}

// newQNetworkProxyFactory constructs the type using only CGO pointers.
func newQNetworkProxyFactory(h *C.QNetworkProxyFactory) *QNetworkProxyFactory {
	if h == nil {
		return nil
	}

	return &QNetworkProxyFactory{h: h}
}

// UnsafeNewQNetworkProxyFactory constructs the type using only unsafe pointers.
func UnsafeNewQNetworkProxyFactory(h unsafe.Pointer) *QNetworkProxyFactory {
	return newQNetworkProxyFactory((*C.QNetworkProxyFactory)(h))
}

// NewQNetworkProxyFactory constructs a new QNetworkProxyFactory object.
func NewQNetworkProxyFactory() *QNetworkProxyFactory {

	return newQNetworkProxyFactory(C.QNetworkProxyFactory_new())
}

func (this *QNetworkProxyFactory) QueryProxy(query *QNetworkProxyQuery) []QNetworkProxy {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(query)
	var _ma C.struct_miqt_array = C.QNetworkProxyFactory_queryProxy(this.h, query.cPointer())
	_ret := make([]QNetworkProxy, int(_ma.len))
	_outCast := unsafe.Slice((**C.QNetworkProxy)(unsafe.Pointer(_ma.data)), int(_ma.len))
	for i := 0; i < int(_ma.len); i++ {
		_lv_goptr := newQNetworkProxy(_outCast[i])
		_lv_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
		_ret[i] = *_lv_goptr
	}
	return _ret
}

func QNetworkProxyFactory_UsesSystemConfiguration() bool {
	return (bool)(C.QNetworkProxyFactory_usesSystemConfiguration())
}

func QNetworkProxyFactory_SetUseSystemConfiguration(enable bool) {
	C.QNetworkProxyFactory_setUseSystemConfiguration((C.bool)(enable))
}

func QNetworkProxyFactory_SetApplicationProxyFactory(factory *QNetworkProxyFactory) {
	defer runtime.KeepAlive(factory)
	C.QNetworkProxyFactory_setApplicationProxyFactory(factory.cPointer())
}

func QNetworkProxyFactory_ProxyForQuery(query *QNetworkProxyQuery) []QNetworkProxy {
	defer runtime.KeepAlive(query)
	var _ma C.struct_miqt_array = C.QNetworkProxyFactory_proxyForQuery(query.cPointer())
	_ret := make([]QNetworkProxy, int(_ma.len))
	_outCast := unsafe.Slice((**C.QNetworkProxy)(unsafe.Pointer(_ma.data)), int(_ma.len))
	for i := 0; i < int(_ma.len); i++ {
		_lv_goptr := newQNetworkProxy(_outCast[i])
		_lv_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
		_ret[i] = *_lv_goptr
	}
	return _ret
}

func QNetworkProxyFactory_SystemProxyForQuery() []QNetworkProxy {
	var _ma C.struct_miqt_array = C.QNetworkProxyFactory_systemProxyForQuery()
	_ret := make([]QNetworkProxy, int(_ma.len))
	_outCast := unsafe.Slice((**C.QNetworkProxy)(unsafe.Pointer(_ma.data)), int(_ma.len))
	for i := 0; i < int(_ma.len); i++ {
		_lv_goptr := newQNetworkProxy(_outCast[i])
		_lv_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
		_ret[i] = *_lv_goptr
	}
	return _ret
}

func (this *QNetworkProxyFactory) OperatorAssign(param1 *QNetworkProxyFactory) {
	defer runtime.KeepAlive(this)
	defer runtime.KeepAlive(param1)
	C.QNetworkProxyFactory_operatorAssign(this.h, param1.cPointer())
}

func QNetworkProxyFactory_SystemProxyForQueryWithQuery(query *QNetworkProxyQuery) []QNetworkProxy {
	defer runtime.KeepAlive(query)
	var _ma C.struct_miqt_array = C.QNetworkProxyFactory_systemProxyForQueryWithQuery(query.cPointer())
	_ret := make([]QNetworkProxy, int(_ma.len))
	_outCast := unsafe.Slice((**C.QNetworkProxy)(unsafe.Pointer(_ma.data)), int(_ma.len))
	for i := 0; i < int(_ma.len); i++ {
		_lv_goptr := newQNetworkProxy(_outCast[i])
		_lv_goptr.GoGC() // Qt uses pass-by-value semantics for this type. Mimic with finalizer
		_ret[i] = *_lv_goptr
	}
	return _ret
}
func (this *QNetworkProxyFactory) OnQueryProxy(slot func(query *QNetworkProxyQuery) []QNetworkProxy) {
	ok := C.QNetworkProxyFactory_override_virtual_queryProxy(unsafe.Pointer(this.h), C.intptr_t(cgo.NewHandle(slot)))
	if !ok {
		panic("miqt: can only override virtual methods for directly constructed types")
	}
}

//export miqt_exec_callback_QNetworkProxyFactory_queryProxy
func miqt_exec_callback_QNetworkProxyFactory_queryProxy(self *C.QNetworkProxyFactory, cb C.intptr_t, query *C.QNetworkProxyQuery) C.struct_miqt_array {
	gofunc, ok := cgo.Handle(cb).Value().(func(query *QNetworkProxyQuery) []QNetworkProxy)
	if !ok {
		panic("miqt: callback of non-callback type (heap corruption?)")
	}

	// Convert all CABI parameters to Go parameters
	slotval1 := newQNetworkProxyQuery(query)

	virtualReturn := gofunc(slotval1)
	defer runtime.KeepAlive(virtualReturn)
	virtualReturn_CArray_ptr := (**C.QNetworkProxy)(C.malloc(C.size_t(8 * len(virtualReturn))))
	virtualReturn_CArray := unsafe.Slice(virtualReturn_CArray_ptr, len(virtualReturn))
	for i := range virtualReturn {
		virtualReturn_CArray[i] = C.QNetworkProxyFactory_virtualreturncopy_QNetworkProxy(virtualReturn[i].cPointer())
	}
	virtualReturn_ma := C.struct_miqt_array{len: C.size_t(len(virtualReturn)), data: unsafe.Pointer(virtualReturn_CArray_ptr)}

	return virtualReturn_ma

}

// Delete this object from C++ memory.
func (this *QNetworkProxyFactory) Delete() {
	C.QNetworkProxyFactory_delete(this.h)
}

// GoGC adds a Go Finalizer to this object, so that it will be deleted
// from C++ memory once it (and every value copy of it) is unreachable
// from Go memory.
func (this *QNetworkProxyFactory) GoGC() {
	if this.gc != nil {
		return
	}
	gc := &[1]unsafe.Pointer{unsafe.Pointer(this.h)}
	runtime.SetFinalizer(gc, func(gc *[1]unsafe.Pointer) {
		C.QNetworkProxyFactory_delete((*C.QNetworkProxyFactory)(gc[0]))
	})
	this.miqtSetGC(gc)
}
