#include <QBindingStatus>
#include <QBindingStorage>
#include <QUntypedPropertyData>
#include <new>
#include <qbindingstorage.h>
#include "gen_qbindingstorage.h"

#ifdef __cplusplus
extern "C" {
#endif

#ifdef __cplusplus
} /* extern C */
#endif

QBindingStatus* QBindingStatus_new() {
	return new (std::nothrow) QBindingStatus();
}

void* QBindingStatus_threadId(const QBindingStatus* self) {
	Qt::HANDLE threadId_ret = self->threadId;
	return static_cast<void*>(threadId_ret);
}

void QBindingStatus_setThreadId(QBindingStatus* self, void* threadId) {
	self->threadId = threadId;
}

void QBindingStatus_delete(QBindingStatus* self) {
	delete self;
}

QBindingStorage* QBindingStorage_new() {
	return new (std::nothrow) QBindingStorage();
}

bool QBindingStorage_isEmpty(QBindingStorage* self) {
	return self->isEmpty();
}

bool QBindingStorage_isValid(const QBindingStorage* self) {
	return self->isValid();
}

void QBindingStorage_registerDependency(const QBindingStorage* self, QUntypedPropertyData* data) {
	self->registerDependency(data);
}

void QBindingStorage_delete(QBindingStorage* self) {
	delete self;
}

