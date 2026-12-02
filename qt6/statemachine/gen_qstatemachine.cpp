#include <QAbstractAnimation>
#include <QAbstractState>
#include <QChildEvent>
#include <QEvent>
#include <QList>
#include <QMetaMethod>
#include <QMetaObject>
#include <QObject>
#include <QSet>
#include <QState>
#include <QStateMachine>
#define WORKAROUND_INNER_CLASS_DEFINITION_QStateMachine__SignalEvent
#define WORKAROUND_INNER_CLASS_DEFINITION_QStateMachine__WrappedEvent
#include <QString>
#include <QByteArray>
#include <cstring>
#include <QTimerEvent>
#include <QVariant>
#include <new>
#include <qstatemachine.h>
#include "gen_qstatemachine.h"

#ifdef __cplusplus
extern "C" {
#endif

void miqt_exec_callback_QStateMachine_runningChanged(intptr_t, bool);
void miqt_exec_callback_QStateMachine_started(intptr_t);
void miqt_exec_callback_QStateMachine_stopped(intptr_t);
bool miqt_exec_callback_QStateMachine_eventFilter(QStateMachine*, intptr_t, QObject*, QEvent*);
void miqt_exec_callback_QStateMachine_onEntry(QStateMachine*, intptr_t, QEvent*);
void miqt_exec_callback_QStateMachine_onExit(QStateMachine*, intptr_t, QEvent*);
void miqt_exec_callback_QStateMachine_beginSelectTransitions(QStateMachine*, intptr_t, QEvent*);
void miqt_exec_callback_QStateMachine_endSelectTransitions(QStateMachine*, intptr_t, QEvent*);
void miqt_exec_callback_QStateMachine_beginMicrostep(QStateMachine*, intptr_t, QEvent*);
void miqt_exec_callback_QStateMachine_endMicrostep(QStateMachine*, intptr_t, QEvent*);
bool miqt_exec_callback_QStateMachine_event(QStateMachine*, intptr_t, QEvent*);
void miqt_exec_callback_QStateMachine_timerEvent(QStateMachine*, intptr_t, QTimerEvent*);
void miqt_exec_callback_QStateMachine_childEvent(QStateMachine*, intptr_t, QChildEvent*);
void miqt_exec_callback_QStateMachine_customEvent(QStateMachine*, intptr_t, QEvent*);
void miqt_exec_callback_QStateMachine_connectNotify(QStateMachine*, intptr_t, QMetaMethod*);
void miqt_exec_callback_QStateMachine_disconnectNotify(QStateMachine*, intptr_t, QMetaMethod*);
void miqt_exec_callback_QStateMachine__SignalEvent_setAccepted(QStateMachine__SignalEvent*, intptr_t, bool);
QEvent* miqt_exec_callback_QStateMachine__SignalEvent_clone(const QStateMachine__SignalEvent*, intptr_t);
void miqt_exec_callback_QStateMachine__WrappedEvent_setAccepted(QStateMachine__WrappedEvent*, intptr_t, bool);
QEvent* miqt_exec_callback_QStateMachine__WrappedEvent_clone(const QStateMachine__WrappedEvent*, intptr_t);
#ifdef __cplusplus
} /* extern C */
#endif

class MiqtVirtualQStateMachine final : public QStateMachine {
public:

	MiqtVirtualQStateMachine(): QStateMachine() {}
	MiqtVirtualQStateMachine(QState::ChildMode childMode): QStateMachine(childMode) {}
	MiqtVirtualQStateMachine(QObject* parent): QStateMachine(parent) {}
	MiqtVirtualQStateMachine(QState::ChildMode childMode, QObject* parent): QStateMachine(childMode, parent) {}

	virtual ~MiqtVirtualQStateMachine() override = default;

	// cgo.Handle value for overwritten implementation
	intptr_t handle__eventFilter = 0;

	// Subclass to allow providing a Go implementation
	virtual bool eventFilter(QObject* watched, QEvent* event) override {
		if (handle__eventFilter == 0) {
			return QStateMachine::eventFilter(watched, event);
		}

		QObject* sigval1 = watched;
		QEvent* sigval2 = event;
		bool callback_return_value = miqt_exec_callback_QStateMachine_eventFilter(this, handle__eventFilter, sigval1, sigval2);
		return callback_return_value;
	}

	friend bool QStateMachine_virtualbase_eventFilter(void* self, QObject* watched, QEvent* event);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__onEntry = 0;

	// Subclass to allow providing a Go implementation
	virtual void onEntry(QEvent* event) override {
		if (handle__onEntry == 0) {
			QStateMachine::onEntry(event);
			return;
		}

		QEvent* sigval1 = event;
		miqt_exec_callback_QStateMachine_onEntry(this, handle__onEntry, sigval1);

	}

	friend void QStateMachine_virtualbase_onEntry(void* self, QEvent* event);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__onExit = 0;

	// Subclass to allow providing a Go implementation
	virtual void onExit(QEvent* event) override {
		if (handle__onExit == 0) {
			QStateMachine::onExit(event);
			return;
		}

		QEvent* sigval1 = event;
		miqt_exec_callback_QStateMachine_onExit(this, handle__onExit, sigval1);

	}

	friend void QStateMachine_virtualbase_onExit(void* self, QEvent* event);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__beginSelectTransitions = 0;

	// Subclass to allow providing a Go implementation
	virtual void beginSelectTransitions(QEvent* event) override {
		if (handle__beginSelectTransitions == 0) {
			QStateMachine::beginSelectTransitions(event);
			return;
		}

		QEvent* sigval1 = event;
		miqt_exec_callback_QStateMachine_beginSelectTransitions(this, handle__beginSelectTransitions, sigval1);

	}

	friend void QStateMachine_virtualbase_beginSelectTransitions(void* self, QEvent* event);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__endSelectTransitions = 0;

	// Subclass to allow providing a Go implementation
	virtual void endSelectTransitions(QEvent* event) override {
		if (handle__endSelectTransitions == 0) {
			QStateMachine::endSelectTransitions(event);
			return;
		}

		QEvent* sigval1 = event;
		miqt_exec_callback_QStateMachine_endSelectTransitions(this, handle__endSelectTransitions, sigval1);

	}

	friend void QStateMachine_virtualbase_endSelectTransitions(void* self, QEvent* event);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__beginMicrostep = 0;

	// Subclass to allow providing a Go implementation
	virtual void beginMicrostep(QEvent* event) override {
		if (handle__beginMicrostep == 0) {
			QStateMachine::beginMicrostep(event);
			return;
		}

		QEvent* sigval1 = event;
		miqt_exec_callback_QStateMachine_beginMicrostep(this, handle__beginMicrostep, sigval1);

	}

	friend void QStateMachine_virtualbase_beginMicrostep(void* self, QEvent* event);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__endMicrostep = 0;

	// Subclass to allow providing a Go implementation
	virtual void endMicrostep(QEvent* event) override {
		if (handle__endMicrostep == 0) {
			QStateMachine::endMicrostep(event);
			return;
		}

		QEvent* sigval1 = event;
		miqt_exec_callback_QStateMachine_endMicrostep(this, handle__endMicrostep, sigval1);

	}

	friend void QStateMachine_virtualbase_endMicrostep(void* self, QEvent* event);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__event = 0;

	// Subclass to allow providing a Go implementation
	virtual bool event(QEvent* e) override {
		if (handle__event == 0) {
			return QStateMachine::event(e);
		}

		QEvent* sigval1 = e;
		bool callback_return_value = miqt_exec_callback_QStateMachine_event(this, handle__event, sigval1);
		return callback_return_value;
	}

	friend bool QStateMachine_virtualbase_event(void* self, QEvent* e);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__timerEvent = 0;

	// Subclass to allow providing a Go implementation
	virtual void timerEvent(QTimerEvent* event) override {
		if (handle__timerEvent == 0) {
			QStateMachine::timerEvent(event);
			return;
		}

		QTimerEvent* sigval1 = event;
		miqt_exec_callback_QStateMachine_timerEvent(this, handle__timerEvent, sigval1);

	}

	friend void QStateMachine_virtualbase_timerEvent(void* self, QTimerEvent* event);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__childEvent = 0;

	// Subclass to allow providing a Go implementation
	virtual void childEvent(QChildEvent* event) override {
		if (handle__childEvent == 0) {
			QStateMachine::childEvent(event);
			return;
		}

		QChildEvent* sigval1 = event;
		miqt_exec_callback_QStateMachine_childEvent(this, handle__childEvent, sigval1);

	}

	friend void QStateMachine_virtualbase_childEvent(void* self, QChildEvent* event);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__customEvent = 0;

	// Subclass to allow providing a Go implementation
	virtual void customEvent(QEvent* event) override {
		if (handle__customEvent == 0) {
			QStateMachine::customEvent(event);
			return;
		}

		QEvent* sigval1 = event;
		miqt_exec_callback_QStateMachine_customEvent(this, handle__customEvent, sigval1);

	}

	friend void QStateMachine_virtualbase_customEvent(void* self, QEvent* event);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__connectNotify = 0;

	// Subclass to allow providing a Go implementation
	virtual void connectNotify(const QMetaMethod& signal) override {
		if (handle__connectNotify == 0) {
			QStateMachine::connectNotify(signal);
			return;
		}

		const QMetaMethod& signal_ret = signal;
		// Cast returned reference into pointer
		QMetaMethod* sigval1 = const_cast<QMetaMethod*>(&signal_ret);
		miqt_exec_callback_QStateMachine_connectNotify(this, handle__connectNotify, sigval1);

	}

	friend void QStateMachine_virtualbase_connectNotify(void* self, QMetaMethod* signal);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__disconnectNotify = 0;

	// Subclass to allow providing a Go implementation
	virtual void disconnectNotify(const QMetaMethod& signal) override {
		if (handle__disconnectNotify == 0) {
			QStateMachine::disconnectNotify(signal);
			return;
		}

		const QMetaMethod& signal_ret = signal;
		// Cast returned reference into pointer
		QMetaMethod* sigval1 = const_cast<QMetaMethod*>(&signal_ret);
		miqt_exec_callback_QStateMachine_disconnectNotify(this, handle__disconnectNotify, sigval1);

	}

	friend void QStateMachine_virtualbase_disconnectNotify(void* self, QMetaMethod* signal);

	// Wrappers to allow calling protected methods:
	friend QObject* QStateMachine_protectedbase_sender(bool* _dynamic_cast_ok, const void* self);
	friend int QStateMachine_protectedbase_senderSignalIndex(bool* _dynamic_cast_ok, const void* self);
	friend int QStateMachine_protectedbase_receivers(bool* _dynamic_cast_ok, const void* self, const char* signal);
	friend bool QStateMachine_protectedbase_isSignalConnected(bool* _dynamic_cast_ok, const void* self, QMetaMethod* signal);
};

QStateMachine* QStateMachine_new() {
	return new (std::nothrow) MiqtVirtualQStateMachine();
}

QStateMachine* QStateMachine_new2(int childMode) {
	return new (std::nothrow) MiqtVirtualQStateMachine(static_cast<QState::ChildMode>(childMode));
}

QStateMachine* QStateMachine_new3(QObject* parent) {
	return new (std::nothrow) MiqtVirtualQStateMachine(parent);
}

QStateMachine* QStateMachine_new4(int childMode, QObject* parent) {
	return new (std::nothrow) MiqtVirtualQStateMachine(static_cast<QState::ChildMode>(childMode), parent);
}

void QStateMachine_virtbase(QStateMachine* src, QState** outptr_QState) {
	*outptr_QState = static_cast<QState*>(src);
}

QMetaObject* QStateMachine_metaObject(const QStateMachine* self) {
	return (QMetaObject*) self->metaObject();
}

void* QStateMachine_metacast(QStateMachine* self, const char* param1) {
	return self->qt_metacast(param1);
}

struct miqt_string QStateMachine_tr(const char* s) {
	QString _ret = QStateMachine::tr(s);
	// Convert QString from UTF-16 in C++ RAII memory to UTF-8 in manually-managed C memory
	QByteArray _b = _ret.toUtf8();
	struct miqt_string _ms;
	_ms.len = _b.length();
	_ms.data = static_cast<char*>(malloc(_ms.len));
	memcpy(_ms.data, _b.data(), _ms.len);
	return _ms;
}

void QStateMachine_addState(QStateMachine* self, QAbstractState* state) {
	self->addState(state);
}

void QStateMachine_removeState(QStateMachine* self, QAbstractState* state) {
	self->removeState(state);
}

int QStateMachine_error(const QStateMachine* self) {
	QStateMachine::Error _ret = self->error();
	return static_cast<int>(_ret);
}

struct miqt_string QStateMachine_errorString(const QStateMachine* self) {
	QString _ret = self->errorString();
	// Convert QString from UTF-16 in C++ RAII memory to UTF-8 in manually-managed C memory
	QByteArray _b = _ret.toUtf8();
	struct miqt_string _ms;
	_ms.len = _b.length();
	_ms.data = static_cast<char*>(malloc(_ms.len));
	memcpy(_ms.data, _b.data(), _ms.len);
	return _ms;
}

void QStateMachine_clearError(QStateMachine* self) {
	self->clearError();
}

bool QStateMachine_isRunning(const QStateMachine* self) {
	return self->isRunning();
}

bool QStateMachine_isAnimated(const QStateMachine* self) {
	return self->isAnimated();
}

void QStateMachine_setAnimated(QStateMachine* self, bool enabled) {
	self->setAnimated(enabled);
}

void QStateMachine_addDefaultAnimation(QStateMachine* self, QAbstractAnimation* animation) {
	self->addDefaultAnimation(animation);
}

struct miqt_array /* of QAbstractAnimation* */  QStateMachine_defaultAnimations(const QStateMachine* self) {
	QList<QAbstractAnimation *> _ret = self->defaultAnimations();
	// Convert QList<> from C++ memory to manually-managed C memory
	QAbstractAnimation** _arr = static_cast<QAbstractAnimation**>(malloc(sizeof(QAbstractAnimation*) * _ret.length()));
	for (size_t i = 0, e = _ret.length(); i < e; ++i) {
		_arr[i] = _ret[i];
	}
	struct miqt_array _out;
	_out.len = _ret.length();
	_out.data = static_cast<void*>(_arr);
	return _out;
}

void QStateMachine_removeDefaultAnimation(QStateMachine* self, QAbstractAnimation* animation) {
	self->removeDefaultAnimation(animation);
}

int QStateMachine_globalRestorePolicy(const QStateMachine* self) {
	QState::RestorePolicy _ret = self->globalRestorePolicy();
	return static_cast<int>(_ret);
}

void QStateMachine_setGlobalRestorePolicy(QStateMachine* self, int restorePolicy) {
	self->setGlobalRestorePolicy(static_cast<QState::RestorePolicy>(restorePolicy));
}

void QStateMachine_postEvent(QStateMachine* self, QEvent* event) {
	self->postEvent(event);
}

int QStateMachine_postDelayedEvent(QStateMachine* self, QEvent* event, int delay) {
	return self->postDelayedEvent(event, static_cast<int>(delay));
}

bool QStateMachine_cancelDelayedEvent(QStateMachine* self, int id) {
	return self->cancelDelayedEvent(static_cast<int>(id));
}

struct miqt_array /* set of QAbstractState* */  QStateMachine_configuration(const QStateMachine* self) {
	QSet<QAbstractState *> _ret = self->configuration();
	// Convert QSet<> from C++ memory to manually-managed C memory
	QAbstractState** _arr = static_cast<QAbstractState**>(malloc(sizeof(QAbstractState*) * _ret.size()));
	int _ctr = 0;
	QSetIterator<QAbstractState*> _itr(_ret);
	while (_itr.hasNext()) {
		_arr[_ctr++] = _itr.next();
	}
	struct miqt_array _out;
	_out.len = _ret.size();
	_out.data = static_cast<void*>(_arr);
	return _out;
}

bool QStateMachine_eventFilter(QStateMachine* self, QObject* watched, QEvent* event) {
	return self->eventFilter(watched, event);
}

int QStateMachine_postDelayedEvent2(QStateMachine* self, QEvent* event, int64_t delay) {
	return self->postDelayedEvent(event, static_cast<std::chrono::milliseconds>(delay));
}

void QStateMachine_start(QStateMachine* self) {
	self->start();
}

void QStateMachine_stop(QStateMachine* self) {
	self->stop();
}

void QStateMachine_setRunning(QStateMachine* self, bool running) {
	self->setRunning(running);
}

void QStateMachine_runningChanged(QStateMachine* self, bool running) {
	self->runningChanged(running);
}

void QStateMachine_connect_runningChanged(QStateMachine* self, intptr_t slot) {
	QStateMachine::connect(self, static_cast<void (QStateMachine::*)(bool)>(&QStateMachine::runningChanged), self, [=](bool running) {
		bool sigval1 = running;
		miqt_exec_callback_QStateMachine_runningChanged(slot, sigval1);
	});
}

struct miqt_string QStateMachine_tr2(const char* s, const char* c) {
	QString _ret = QStateMachine::tr(s, c);
	// Convert QString from UTF-16 in C++ RAII memory to UTF-8 in manually-managed C memory
	QByteArray _b = _ret.toUtf8();
	struct miqt_string _ms;
	_ms.len = _b.length();
	_ms.data = static_cast<char*>(malloc(_ms.len));
	memcpy(_ms.data, _b.data(), _ms.len);
	return _ms;
}

struct miqt_string QStateMachine_tr3(const char* s, const char* c, int n) {
	QString _ret = QStateMachine::tr(s, c, static_cast<int>(n));
	// Convert QString from UTF-16 in C++ RAII memory to UTF-8 in manually-managed C memory
	QByteArray _b = _ret.toUtf8();
	struct miqt_string _ms;
	_ms.len = _b.length();
	_ms.data = static_cast<char*>(malloc(_ms.len));
	memcpy(_ms.data, _b.data(), _ms.len);
	return _ms;
}

void QStateMachine_postEvent2(QStateMachine* self, QEvent* event, int priority) {
	self->postEvent(event, static_cast<QStateMachine::EventPriority>(priority));
}

bool QStateMachine_override_virtual_eventFilter(void* self, intptr_t slot) {
	MiqtVirtualQStateMachine* self_cast = dynamic_cast<MiqtVirtualQStateMachine*>( (QStateMachine*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__eventFilter = slot;
	return true;
}

bool QStateMachine_virtualbase_eventFilter(void* self, QObject* watched, QEvent* event) {
	return static_cast<MiqtVirtualQStateMachine*>(self)->QStateMachine::eventFilter(watched, event);
}

bool QStateMachine_override_virtual_onEntry(void* self, intptr_t slot) {
	MiqtVirtualQStateMachine* self_cast = dynamic_cast<MiqtVirtualQStateMachine*>( (QStateMachine*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__onEntry = slot;
	return true;
}

void QStateMachine_virtualbase_onEntry(void* self, QEvent* event) {
	static_cast<MiqtVirtualQStateMachine*>(self)->QStateMachine::onEntry(event);
}

bool QStateMachine_override_virtual_onExit(void* self, intptr_t slot) {
	MiqtVirtualQStateMachine* self_cast = dynamic_cast<MiqtVirtualQStateMachine*>( (QStateMachine*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__onExit = slot;
	return true;
}

void QStateMachine_virtualbase_onExit(void* self, QEvent* event) {
	static_cast<MiqtVirtualQStateMachine*>(self)->QStateMachine::onExit(event);
}

bool QStateMachine_override_virtual_beginSelectTransitions(void* self, intptr_t slot) {
	MiqtVirtualQStateMachine* self_cast = dynamic_cast<MiqtVirtualQStateMachine*>( (QStateMachine*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__beginSelectTransitions = slot;
	return true;
}

void QStateMachine_virtualbase_beginSelectTransitions(void* self, QEvent* event) {
	static_cast<MiqtVirtualQStateMachine*>(self)->QStateMachine::beginSelectTransitions(event);
}

bool QStateMachine_override_virtual_endSelectTransitions(void* self, intptr_t slot) {
	MiqtVirtualQStateMachine* self_cast = dynamic_cast<MiqtVirtualQStateMachine*>( (QStateMachine*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__endSelectTransitions = slot;
	return true;
}

void QStateMachine_virtualbase_endSelectTransitions(void* self, QEvent* event) {
	static_cast<MiqtVirtualQStateMachine*>(self)->QStateMachine::endSelectTransitions(event);
}

bool QStateMachine_override_virtual_beginMicrostep(void* self, intptr_t slot) {
	MiqtVirtualQStateMachine* self_cast = dynamic_cast<MiqtVirtualQStateMachine*>( (QStateMachine*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__beginMicrostep = slot;
	return true;
}

void QStateMachine_virtualbase_beginMicrostep(void* self, QEvent* event) {
	static_cast<MiqtVirtualQStateMachine*>(self)->QStateMachine::beginMicrostep(event);
}

bool QStateMachine_override_virtual_endMicrostep(void* self, intptr_t slot) {
	MiqtVirtualQStateMachine* self_cast = dynamic_cast<MiqtVirtualQStateMachine*>( (QStateMachine*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__endMicrostep = slot;
	return true;
}

void QStateMachine_virtualbase_endMicrostep(void* self, QEvent* event) {
	static_cast<MiqtVirtualQStateMachine*>(self)->QStateMachine::endMicrostep(event);
}

bool QStateMachine_override_virtual_event(void* self, intptr_t slot) {
	MiqtVirtualQStateMachine* self_cast = dynamic_cast<MiqtVirtualQStateMachine*>( (QStateMachine*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__event = slot;
	return true;
}

bool QStateMachine_virtualbase_event(void* self, QEvent* e) {
	return static_cast<MiqtVirtualQStateMachine*>(self)->QStateMachine::event(e);
}

bool QStateMachine_override_virtual_timerEvent(void* self, intptr_t slot) {
	MiqtVirtualQStateMachine* self_cast = dynamic_cast<MiqtVirtualQStateMachine*>( (QStateMachine*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__timerEvent = slot;
	return true;
}

void QStateMachine_virtualbase_timerEvent(void* self, QTimerEvent* event) {
	static_cast<MiqtVirtualQStateMachine*>(self)->QStateMachine::timerEvent(event);
}

bool QStateMachine_override_virtual_childEvent(void* self, intptr_t slot) {
	MiqtVirtualQStateMachine* self_cast = dynamic_cast<MiqtVirtualQStateMachine*>( (QStateMachine*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__childEvent = slot;
	return true;
}

void QStateMachine_virtualbase_childEvent(void* self, QChildEvent* event) {
	static_cast<MiqtVirtualQStateMachine*>(self)->QStateMachine::childEvent(event);
}

bool QStateMachine_override_virtual_customEvent(void* self, intptr_t slot) {
	MiqtVirtualQStateMachine* self_cast = dynamic_cast<MiqtVirtualQStateMachine*>( (QStateMachine*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__customEvent = slot;
	return true;
}

void QStateMachine_virtualbase_customEvent(void* self, QEvent* event) {
	static_cast<MiqtVirtualQStateMachine*>(self)->QStateMachine::customEvent(event);
}

bool QStateMachine_override_virtual_connectNotify(void* self, intptr_t slot) {
	MiqtVirtualQStateMachine* self_cast = dynamic_cast<MiqtVirtualQStateMachine*>( (QStateMachine*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__connectNotify = slot;
	return true;
}

void QStateMachine_virtualbase_connectNotify(void* self, QMetaMethod* signal) {
	static_cast<MiqtVirtualQStateMachine*>(self)->QStateMachine::connectNotify(*signal);
}

bool QStateMachine_override_virtual_disconnectNotify(void* self, intptr_t slot) {
	MiqtVirtualQStateMachine* self_cast = dynamic_cast<MiqtVirtualQStateMachine*>( (QStateMachine*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__disconnectNotify = slot;
	return true;
}

void QStateMachine_virtualbase_disconnectNotify(void* self, QMetaMethod* signal) {
	static_cast<MiqtVirtualQStateMachine*>(self)->QStateMachine::disconnectNotify(*signal);
}

QObject* QStateMachine_protectedbase_sender(bool* _dynamic_cast_ok, const void* self) {
	MiqtVirtualQStateMachine* self_cast = dynamic_cast<MiqtVirtualQStateMachine*>( (QStateMachine*)(self) );
	if (self_cast == nullptr) {
		*_dynamic_cast_ok = false;
		return nullptr;
	}

	*_dynamic_cast_ok = true;
	return self_cast->sender();
}

int QStateMachine_protectedbase_senderSignalIndex(bool* _dynamic_cast_ok, const void* self) {
	MiqtVirtualQStateMachine* self_cast = dynamic_cast<MiqtVirtualQStateMachine*>( (QStateMachine*)(self) );
	if (self_cast == nullptr) {
		*_dynamic_cast_ok = false;
		return 0;
	}

	*_dynamic_cast_ok = true;
	return self_cast->senderSignalIndex();
}

int QStateMachine_protectedbase_receivers(bool* _dynamic_cast_ok, const void* self, const char* signal) {
	MiqtVirtualQStateMachine* self_cast = dynamic_cast<MiqtVirtualQStateMachine*>( (QStateMachine*)(self) );
	if (self_cast == nullptr) {
		*_dynamic_cast_ok = false;
		return 0;
	}

	*_dynamic_cast_ok = true;
	return self_cast->receivers(signal);
}

bool QStateMachine_protectedbase_isSignalConnected(bool* _dynamic_cast_ok, const void* self, QMetaMethod* signal) {
	MiqtVirtualQStateMachine* self_cast = dynamic_cast<MiqtVirtualQStateMachine*>( (QStateMachine*)(self) );
	if (self_cast == nullptr) {
		*_dynamic_cast_ok = false;
		return false;
	}

	*_dynamic_cast_ok = true;
	return self_cast->isSignalConnected(*signal);
}

void QStateMachine_connect_started(QStateMachine* self, intptr_t slot) {
	QStateMachine::connect(self, &QStateMachine::started, self, [=]() {
		miqt_exec_callback_QStateMachine_started(slot);
	});
}

void QStateMachine_connect_stopped(QStateMachine* self, intptr_t slot) {
	QStateMachine::connect(self, &QStateMachine::stopped, self, [=]() {
		miqt_exec_callback_QStateMachine_stopped(slot);
	});
}

void QStateMachine_delete(QStateMachine* self) {
	delete self;
}

class MiqtVirtualQStateMachineSignalEvent final : public QStateMachine::SignalEvent {
public:

	MiqtVirtualQStateMachineSignalEvent(QObject* sender, int signalIndex, const QList<QVariant>& arguments): QStateMachine::SignalEvent(sender, signalIndex, arguments) {}
	MiqtVirtualQStateMachineSignalEvent(const QStateMachine::SignalEvent& param1): QStateMachine::SignalEvent(param1) {}

	virtual ~MiqtVirtualQStateMachineSignalEvent() override = default;

	// cgo.Handle value for overwritten implementation
	intptr_t handle__setAccepted = 0;

	// Subclass to allow providing a Go implementation
	virtual void setAccepted(bool accepted) override {
		if (handle__setAccepted == 0) {
			QStateMachine::SignalEvent::setAccepted(accepted);
			return;
		}

		bool sigval1 = accepted;
		miqt_exec_callback_QStateMachine__SignalEvent_setAccepted(this, handle__setAccepted, sigval1);

	}

	friend void QStateMachine__SignalEvent_virtualbase_setAccepted(void* self, bool accepted);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__clone = 0;

	// Subclass to allow providing a Go implementation
	virtual QEvent* clone() const override {
		if (handle__clone == 0) {
			return QStateMachine::SignalEvent::clone();
		}

		QEvent* callback_return_value = miqt_exec_callback_QStateMachine__SignalEvent_clone(this, handle__clone);
		return callback_return_value;
	}

	friend QEvent* QStateMachine__SignalEvent_virtualbase_clone(const void* self);

};

QStateMachine__SignalEvent* QStateMachine__SignalEvent_new(QObject* sender, int signalIndex, struct miqt_array /* of QVariant* */  arguments) {
	QList<QVariant> arguments_QList;
	arguments_QList.reserve(arguments.len);
	QVariant** arguments_arr = static_cast<QVariant**>(arguments.data);
	for(size_t i = 0; i < arguments.len; ++i) {
		arguments_QList.push_back(*(arguments_arr[i]));
	}
	return new (std::nothrow) MiqtVirtualQStateMachineSignalEvent(sender, static_cast<int>(signalIndex), arguments_QList);
}

QStateMachine__SignalEvent* QStateMachine__SignalEvent_new2(QStateMachine__SignalEvent* param1) {
	return new (std::nothrow) MiqtVirtualQStateMachineSignalEvent(*param1);
}

void QStateMachine__SignalEvent_virtbase(QStateMachine__SignalEvent* src, QEvent** outptr_QEvent) {
	*outptr_QEvent = static_cast<QEvent*>(src);
}

QObject* QStateMachine__SignalEvent_sender(const QStateMachine__SignalEvent* self) {
	return self->sender();
}

int QStateMachine__SignalEvent_signalIndex(const QStateMachine__SignalEvent* self) {
	return self->signalIndex();
}

struct miqt_array /* of QVariant* */  QStateMachine__SignalEvent_arguments(const QStateMachine__SignalEvent* self) {
	QList<QVariant> _ret = self->arguments();
	// Convert QList<> from C++ memory to manually-managed C memory
	QVariant** _arr = static_cast<QVariant**>(malloc(sizeof(QVariant*) * _ret.length()));
	for (size_t i = 0, e = _ret.length(); i < e; ++i) {
		_arr[i] = new QVariant(_ret[i]);
	}
	struct miqt_array _out;
	_out.len = _ret.length();
	_out.data = static_cast<void*>(_arr);
	return _out;
}

void QStateMachine__SignalEvent_operatorAssign(QStateMachine__SignalEvent* self, QStateMachine__SignalEvent* param1) {
	self->operator=(*param1);
}

bool QStateMachine__SignalEvent_override_virtual_setAccepted(void* self, intptr_t slot) {
	MiqtVirtualQStateMachineSignalEvent* self_cast = dynamic_cast<MiqtVirtualQStateMachineSignalEvent*>( (QStateMachine::SignalEvent*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__setAccepted = slot;
	return true;
}

void QStateMachine__SignalEvent_virtualbase_setAccepted(void* self, bool accepted) {
	static_cast<MiqtVirtualQStateMachineSignalEvent*>(self)->QStateMachine::SignalEvent::setAccepted(accepted);
}

bool QStateMachine__SignalEvent_override_virtual_clone(void* self, intptr_t slot) {
	MiqtVirtualQStateMachineSignalEvent* self_cast = dynamic_cast<MiqtVirtualQStateMachineSignalEvent*>( (QStateMachine::SignalEvent*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__clone = slot;
	return true;
}

QEvent* QStateMachine__SignalEvent_virtualbase_clone(const void* self) {
	return static_cast<const MiqtVirtualQStateMachineSignalEvent*>(self)->QStateMachine::SignalEvent::clone();
}

void QStateMachine__SignalEvent_delete(QStateMachine__SignalEvent* self) {
	delete self;
}

class MiqtVirtualQStateMachineWrappedEvent final : public QStateMachine::WrappedEvent {
public:

	MiqtVirtualQStateMachineWrappedEvent(QObject* object, QEvent* event): QStateMachine::WrappedEvent(object, event) {}
	MiqtVirtualQStateMachineWrappedEvent(const QStateMachine::WrappedEvent& param1): QStateMachine::WrappedEvent(param1) {}

	virtual ~MiqtVirtualQStateMachineWrappedEvent() override = default;

	// cgo.Handle value for overwritten implementation
	intptr_t handle__setAccepted = 0;

	// Subclass to allow providing a Go implementation
	virtual void setAccepted(bool accepted) override {
		if (handle__setAccepted == 0) {
			QStateMachine::WrappedEvent::setAccepted(accepted);
			return;
		}

		bool sigval1 = accepted;
		miqt_exec_callback_QStateMachine__WrappedEvent_setAccepted(this, handle__setAccepted, sigval1);

	}

	friend void QStateMachine__WrappedEvent_virtualbase_setAccepted(void* self, bool accepted);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__clone = 0;

	// Subclass to allow providing a Go implementation
	virtual QEvent* clone() const override {
		if (handle__clone == 0) {
			return QStateMachine::WrappedEvent::clone();
		}

		QEvent* callback_return_value = miqt_exec_callback_QStateMachine__WrappedEvent_clone(this, handle__clone);
		return callback_return_value;
	}

	friend QEvent* QStateMachine__WrappedEvent_virtualbase_clone(const void* self);

};

QStateMachine__WrappedEvent* QStateMachine__WrappedEvent_new(QObject* object, QEvent* event) {
	return new (std::nothrow) MiqtVirtualQStateMachineWrappedEvent(object, event);
}

QStateMachine__WrappedEvent* QStateMachine__WrappedEvent_new2(QStateMachine__WrappedEvent* param1) {
	return new (std::nothrow) MiqtVirtualQStateMachineWrappedEvent(*param1);
}

void QStateMachine__WrappedEvent_virtbase(QStateMachine__WrappedEvent* src, QEvent** outptr_QEvent) {
	*outptr_QEvent = static_cast<QEvent*>(src);
}

QObject* QStateMachine__WrappedEvent_object(const QStateMachine__WrappedEvent* self) {
	return self->object();
}

QEvent* QStateMachine__WrappedEvent_event(const QStateMachine__WrappedEvent* self) {
	return self->event();
}

void QStateMachine__WrappedEvent_operatorAssign(QStateMachine__WrappedEvent* self, QStateMachine__WrappedEvent* param1) {
	self->operator=(*param1);
}

bool QStateMachine__WrappedEvent_override_virtual_setAccepted(void* self, intptr_t slot) {
	MiqtVirtualQStateMachineWrappedEvent* self_cast = dynamic_cast<MiqtVirtualQStateMachineWrappedEvent*>( (QStateMachine::WrappedEvent*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__setAccepted = slot;
	return true;
}

void QStateMachine__WrappedEvent_virtualbase_setAccepted(void* self, bool accepted) {
	static_cast<MiqtVirtualQStateMachineWrappedEvent*>(self)->QStateMachine::WrappedEvent::setAccepted(accepted);
}

bool QStateMachine__WrappedEvent_override_virtual_clone(void* self, intptr_t slot) {
	MiqtVirtualQStateMachineWrappedEvent* self_cast = dynamic_cast<MiqtVirtualQStateMachineWrappedEvent*>( (QStateMachine::WrappedEvent*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__clone = slot;
	return true;
}

QEvent* QStateMachine__WrappedEvent_virtualbase_clone(const void* self) {
	return static_cast<const MiqtVirtualQStateMachineWrappedEvent*>(self)->QStateMachine::WrappedEvent::clone();
}

void QStateMachine__WrappedEvent_delete(QStateMachine__WrappedEvent* self) {
	delete self;
}

