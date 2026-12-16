#include <QActionEvent>
#include <QByteArray>
#include <QChildEvent>
#include <QCloseEvent>
#include <QColor>
#include <QContextMenuEvent>
#include <QDragEnterEvent>
#include <QDragLeaveEvent>
#include <QDragMoveEvent>
#include <QDropEvent>
#include <QEnterEvent>
#include <QEvent>
#include <QFocusEvent>
#include <QHideEvent>
#include <QImage>
#include <QInputMethodEvent>
#include <QKeyEvent>
#include <QList>
#include <QMetaMethod>
#include <QMetaObject>
#include <QMouseEvent>
#include <QMoveEvent>
#include <QObject>
#include <QPaintDevice>
#include <QPaintEngine>
#include <QPaintEvent>
#include <QPainter>
#include <QPoint>
#include <QQmlComponent>
#include <QQmlContext>
#include <QQmlEngine>
#include <QQmlError>
#include <QQuickItem>
#include <QQuickWidget>
#include <QQuickWindow>
#include <QResizeEvent>
#include <QShowEvent>
#include <QSize>
#include <QString>
#include <QByteArray>
#include <cstring>
#include <QSurfaceFormat>
#include <QTabletEvent>
#include <QTimerEvent>
#include <QUrl>
#include <QVariant>
#include <QWheelEvent>
#include <QWidget>
#include <new>
#include <qquickwidget.h>
#include "gen_qquickwidget.h"

#ifdef __cplusplus
extern "C" {
#endif

void miqt_exec_callback_QQuickWidget_statusChanged(intptr_t, int);
void miqt_exec_callback_QQuickWidget_sceneGraphError(intptr_t, int, struct miqt_string);
QSize* miqt_exec_callback_QQuickWidget_sizeHint(const QQuickWidget*, intptr_t);
void miqt_exec_callback_QQuickWidget_resizeEvent(QQuickWidget*, intptr_t, QResizeEvent*);
void miqt_exec_callback_QQuickWidget_timerEvent(QQuickWidget*, intptr_t, QTimerEvent*);
void miqt_exec_callback_QQuickWidget_keyPressEvent(QQuickWidget*, intptr_t, QKeyEvent*);
void miqt_exec_callback_QQuickWidget_keyReleaseEvent(QQuickWidget*, intptr_t, QKeyEvent*);
void miqt_exec_callback_QQuickWidget_mousePressEvent(QQuickWidget*, intptr_t, QMouseEvent*);
void miqt_exec_callback_QQuickWidget_mouseReleaseEvent(QQuickWidget*, intptr_t, QMouseEvent*);
void miqt_exec_callback_QQuickWidget_mouseMoveEvent(QQuickWidget*, intptr_t, QMouseEvent*);
void miqt_exec_callback_QQuickWidget_mouseDoubleClickEvent(QQuickWidget*, intptr_t, QMouseEvent*);
void miqt_exec_callback_QQuickWidget_showEvent(QQuickWidget*, intptr_t, QShowEvent*);
void miqt_exec_callback_QQuickWidget_hideEvent(QQuickWidget*, intptr_t, QHideEvent*);
void miqt_exec_callback_QQuickWidget_focusInEvent(QQuickWidget*, intptr_t, QFocusEvent*);
void miqt_exec_callback_QQuickWidget_focusOutEvent(QQuickWidget*, intptr_t, QFocusEvent*);
void miqt_exec_callback_QQuickWidget_wheelEvent(QQuickWidget*, intptr_t, QWheelEvent*);
void miqt_exec_callback_QQuickWidget_dragEnterEvent(QQuickWidget*, intptr_t, QDragEnterEvent*);
void miqt_exec_callback_QQuickWidget_dragMoveEvent(QQuickWidget*, intptr_t, QDragMoveEvent*);
void miqt_exec_callback_QQuickWidget_dragLeaveEvent(QQuickWidget*, intptr_t, QDragLeaveEvent*);
void miqt_exec_callback_QQuickWidget_dropEvent(QQuickWidget*, intptr_t, QDropEvent*);
bool miqt_exec_callback_QQuickWidget_event(QQuickWidget*, intptr_t, QEvent*);
void miqt_exec_callback_QQuickWidget_paintEvent(QQuickWidget*, intptr_t, QPaintEvent*);
bool miqt_exec_callback_QQuickWidget_focusNextPrevChild(QQuickWidget*, intptr_t, bool);
int miqt_exec_callback_QQuickWidget_devType(const QQuickWidget*, intptr_t);
void miqt_exec_callback_QQuickWidget_setVisible(QQuickWidget*, intptr_t, bool);
QSize* miqt_exec_callback_QQuickWidget_minimumSizeHint(const QQuickWidget*, intptr_t);
int miqt_exec_callback_QQuickWidget_heightForWidth(const QQuickWidget*, intptr_t, int);
bool miqt_exec_callback_QQuickWidget_hasHeightForWidth(const QQuickWidget*, intptr_t);
QPaintEngine* miqt_exec_callback_QQuickWidget_paintEngine(const QQuickWidget*, intptr_t);
void miqt_exec_callback_QQuickWidget_enterEvent(QQuickWidget*, intptr_t, QEnterEvent*);
void miqt_exec_callback_QQuickWidget_leaveEvent(QQuickWidget*, intptr_t, QEvent*);
void miqt_exec_callback_QQuickWidget_moveEvent(QQuickWidget*, intptr_t, QMoveEvent*);
void miqt_exec_callback_QQuickWidget_closeEvent(QQuickWidget*, intptr_t, QCloseEvent*);
void miqt_exec_callback_QQuickWidget_contextMenuEvent(QQuickWidget*, intptr_t, QContextMenuEvent*);
void miqt_exec_callback_QQuickWidget_tabletEvent(QQuickWidget*, intptr_t, QTabletEvent*);
void miqt_exec_callback_QQuickWidget_actionEvent(QQuickWidget*, intptr_t, QActionEvent*);
bool miqt_exec_callback_QQuickWidget_nativeEvent(QQuickWidget*, intptr_t, struct miqt_string, void*, intptr_t*);
void miqt_exec_callback_QQuickWidget_changeEvent(QQuickWidget*, intptr_t, QEvent*);
int miqt_exec_callback_QQuickWidget_metric(const QQuickWidget*, intptr_t, int);
void miqt_exec_callback_QQuickWidget_initPainter(const QQuickWidget*, intptr_t, QPainter*);
QPaintDevice* miqt_exec_callback_QQuickWidget_redirected(const QQuickWidget*, intptr_t, QPoint*);
QPainter* miqt_exec_callback_QQuickWidget_sharedPainter(const QQuickWidget*, intptr_t);
void miqt_exec_callback_QQuickWidget_inputMethodEvent(QQuickWidget*, intptr_t, QInputMethodEvent*);
QVariant* miqt_exec_callback_QQuickWidget_inputMethodQuery(const QQuickWidget*, intptr_t, int);
bool miqt_exec_callback_QQuickWidget_eventFilter(QQuickWidget*, intptr_t, QObject*, QEvent*);
void miqt_exec_callback_QQuickWidget_childEvent(QQuickWidget*, intptr_t, QChildEvent*);
void miqt_exec_callback_QQuickWidget_customEvent(QQuickWidget*, intptr_t, QEvent*);
void miqt_exec_callback_QQuickWidget_connectNotify(QQuickWidget*, intptr_t, QMetaMethod*);
void miqt_exec_callback_QQuickWidget_disconnectNotify(QQuickWidget*, intptr_t, QMetaMethod*);
#ifdef __cplusplus
} /* extern C */
#endif

class MiqtVirtualQQuickWidget final : public QQuickWidget {
public:

	MiqtVirtualQQuickWidget(QWidget* parent): QQuickWidget(parent) {}
	MiqtVirtualQQuickWidget(): QQuickWidget() {}
	MiqtVirtualQQuickWidget(QQmlEngine* engine, QWidget* parent): QQuickWidget(engine, parent) {}
	MiqtVirtualQQuickWidget(const QUrl& source): QQuickWidget(source) {}
	MiqtVirtualQQuickWidget(const QUrl& source, QWidget* parent): QQuickWidget(source, parent) {}

	virtual ~MiqtVirtualQQuickWidget() override = default;

	// cgo.Handle value for overwritten implementation
	intptr_t handle__sizeHint = 0;

	// Subclass to allow providing a Go implementation
	virtual QSize sizeHint() const override {
		if (handle__sizeHint == 0) {
			return QQuickWidget::sizeHint();
		}

		QSize* callback_return_value = miqt_exec_callback_QQuickWidget_sizeHint(this, handle__sizeHint);
		QSize callback_return_value_ret = *callback_return_value;
		delete callback_return_value;
		return callback_return_value_ret;
	}

	friend QSize* QQuickWidget_virtualbase_sizeHint(const void* self);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__resizeEvent = 0;

	// Subclass to allow providing a Go implementation
	virtual void resizeEvent(QResizeEvent* param1) override {
		if (handle__resizeEvent == 0) {
			QQuickWidget::resizeEvent(param1);
			return;
		}

		QResizeEvent* sigval1 = param1;
		miqt_exec_callback_QQuickWidget_resizeEvent(this, handle__resizeEvent, sigval1);

	}

	friend void QQuickWidget_virtualbase_resizeEvent(void* self, QResizeEvent* param1);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__timerEvent = 0;

	// Subclass to allow providing a Go implementation
	virtual void timerEvent(QTimerEvent* param1) override {
		if (handle__timerEvent == 0) {
			QQuickWidget::timerEvent(param1);
			return;
		}

		QTimerEvent* sigval1 = param1;
		miqt_exec_callback_QQuickWidget_timerEvent(this, handle__timerEvent, sigval1);

	}

	friend void QQuickWidget_virtualbase_timerEvent(void* self, QTimerEvent* param1);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__keyPressEvent = 0;

	// Subclass to allow providing a Go implementation
	virtual void keyPressEvent(QKeyEvent* param1) override {
		if (handle__keyPressEvent == 0) {
			QQuickWidget::keyPressEvent(param1);
			return;
		}

		QKeyEvent* sigval1 = param1;
		miqt_exec_callback_QQuickWidget_keyPressEvent(this, handle__keyPressEvent, sigval1);

	}

	friend void QQuickWidget_virtualbase_keyPressEvent(void* self, QKeyEvent* param1);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__keyReleaseEvent = 0;

	// Subclass to allow providing a Go implementation
	virtual void keyReleaseEvent(QKeyEvent* param1) override {
		if (handle__keyReleaseEvent == 0) {
			QQuickWidget::keyReleaseEvent(param1);
			return;
		}

		QKeyEvent* sigval1 = param1;
		miqt_exec_callback_QQuickWidget_keyReleaseEvent(this, handle__keyReleaseEvent, sigval1);

	}

	friend void QQuickWidget_virtualbase_keyReleaseEvent(void* self, QKeyEvent* param1);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__mousePressEvent = 0;

	// Subclass to allow providing a Go implementation
	virtual void mousePressEvent(QMouseEvent* param1) override {
		if (handle__mousePressEvent == 0) {
			QQuickWidget::mousePressEvent(param1);
			return;
		}

		QMouseEvent* sigval1 = param1;
		miqt_exec_callback_QQuickWidget_mousePressEvent(this, handle__mousePressEvent, sigval1);

	}

	friend void QQuickWidget_virtualbase_mousePressEvent(void* self, QMouseEvent* param1);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__mouseReleaseEvent = 0;

	// Subclass to allow providing a Go implementation
	virtual void mouseReleaseEvent(QMouseEvent* param1) override {
		if (handle__mouseReleaseEvent == 0) {
			QQuickWidget::mouseReleaseEvent(param1);
			return;
		}

		QMouseEvent* sigval1 = param1;
		miqt_exec_callback_QQuickWidget_mouseReleaseEvent(this, handle__mouseReleaseEvent, sigval1);

	}

	friend void QQuickWidget_virtualbase_mouseReleaseEvent(void* self, QMouseEvent* param1);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__mouseMoveEvent = 0;

	// Subclass to allow providing a Go implementation
	virtual void mouseMoveEvent(QMouseEvent* param1) override {
		if (handle__mouseMoveEvent == 0) {
			QQuickWidget::mouseMoveEvent(param1);
			return;
		}

		QMouseEvent* sigval1 = param1;
		miqt_exec_callback_QQuickWidget_mouseMoveEvent(this, handle__mouseMoveEvent, sigval1);

	}

	friend void QQuickWidget_virtualbase_mouseMoveEvent(void* self, QMouseEvent* param1);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__mouseDoubleClickEvent = 0;

	// Subclass to allow providing a Go implementation
	virtual void mouseDoubleClickEvent(QMouseEvent* param1) override {
		if (handle__mouseDoubleClickEvent == 0) {
			QQuickWidget::mouseDoubleClickEvent(param1);
			return;
		}

		QMouseEvent* sigval1 = param1;
		miqt_exec_callback_QQuickWidget_mouseDoubleClickEvent(this, handle__mouseDoubleClickEvent, sigval1);

	}

	friend void QQuickWidget_virtualbase_mouseDoubleClickEvent(void* self, QMouseEvent* param1);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__showEvent = 0;

	// Subclass to allow providing a Go implementation
	virtual void showEvent(QShowEvent* param1) override {
		if (handle__showEvent == 0) {
			QQuickWidget::showEvent(param1);
			return;
		}

		QShowEvent* sigval1 = param1;
		miqt_exec_callback_QQuickWidget_showEvent(this, handle__showEvent, sigval1);

	}

	friend void QQuickWidget_virtualbase_showEvent(void* self, QShowEvent* param1);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__hideEvent = 0;

	// Subclass to allow providing a Go implementation
	virtual void hideEvent(QHideEvent* param1) override {
		if (handle__hideEvent == 0) {
			QQuickWidget::hideEvent(param1);
			return;
		}

		QHideEvent* sigval1 = param1;
		miqt_exec_callback_QQuickWidget_hideEvent(this, handle__hideEvent, sigval1);

	}

	friend void QQuickWidget_virtualbase_hideEvent(void* self, QHideEvent* param1);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__focusInEvent = 0;

	// Subclass to allow providing a Go implementation
	virtual void focusInEvent(QFocusEvent* event) override {
		if (handle__focusInEvent == 0) {
			QQuickWidget::focusInEvent(event);
			return;
		}

		QFocusEvent* sigval1 = event;
		miqt_exec_callback_QQuickWidget_focusInEvent(this, handle__focusInEvent, sigval1);

	}

	friend void QQuickWidget_virtualbase_focusInEvent(void* self, QFocusEvent* event);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__focusOutEvent = 0;

	// Subclass to allow providing a Go implementation
	virtual void focusOutEvent(QFocusEvent* event) override {
		if (handle__focusOutEvent == 0) {
			QQuickWidget::focusOutEvent(event);
			return;
		}

		QFocusEvent* sigval1 = event;
		miqt_exec_callback_QQuickWidget_focusOutEvent(this, handle__focusOutEvent, sigval1);

	}

	friend void QQuickWidget_virtualbase_focusOutEvent(void* self, QFocusEvent* event);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__wheelEvent = 0;

	// Subclass to allow providing a Go implementation
	virtual void wheelEvent(QWheelEvent* param1) override {
		if (handle__wheelEvent == 0) {
			QQuickWidget::wheelEvent(param1);
			return;
		}

		QWheelEvent* sigval1 = param1;
		miqt_exec_callback_QQuickWidget_wheelEvent(this, handle__wheelEvent, sigval1);

	}

	friend void QQuickWidget_virtualbase_wheelEvent(void* self, QWheelEvent* param1);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__dragEnterEvent = 0;

	// Subclass to allow providing a Go implementation
	virtual void dragEnterEvent(QDragEnterEvent* param1) override {
		if (handle__dragEnterEvent == 0) {
			QQuickWidget::dragEnterEvent(param1);
			return;
		}

		QDragEnterEvent* sigval1 = param1;
		miqt_exec_callback_QQuickWidget_dragEnterEvent(this, handle__dragEnterEvent, sigval1);

	}

	friend void QQuickWidget_virtualbase_dragEnterEvent(void* self, QDragEnterEvent* param1);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__dragMoveEvent = 0;

	// Subclass to allow providing a Go implementation
	virtual void dragMoveEvent(QDragMoveEvent* param1) override {
		if (handle__dragMoveEvent == 0) {
			QQuickWidget::dragMoveEvent(param1);
			return;
		}

		QDragMoveEvent* sigval1 = param1;
		miqt_exec_callback_QQuickWidget_dragMoveEvent(this, handle__dragMoveEvent, sigval1);

	}

	friend void QQuickWidget_virtualbase_dragMoveEvent(void* self, QDragMoveEvent* param1);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__dragLeaveEvent = 0;

	// Subclass to allow providing a Go implementation
	virtual void dragLeaveEvent(QDragLeaveEvent* param1) override {
		if (handle__dragLeaveEvent == 0) {
			QQuickWidget::dragLeaveEvent(param1);
			return;
		}

		QDragLeaveEvent* sigval1 = param1;
		miqt_exec_callback_QQuickWidget_dragLeaveEvent(this, handle__dragLeaveEvent, sigval1);

	}

	friend void QQuickWidget_virtualbase_dragLeaveEvent(void* self, QDragLeaveEvent* param1);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__dropEvent = 0;

	// Subclass to allow providing a Go implementation
	virtual void dropEvent(QDropEvent* param1) override {
		if (handle__dropEvent == 0) {
			QQuickWidget::dropEvent(param1);
			return;
		}

		QDropEvent* sigval1 = param1;
		miqt_exec_callback_QQuickWidget_dropEvent(this, handle__dropEvent, sigval1);

	}

	friend void QQuickWidget_virtualbase_dropEvent(void* self, QDropEvent* param1);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__event = 0;

	// Subclass to allow providing a Go implementation
	virtual bool event(QEvent* param1) override {
		if (handle__event == 0) {
			return QQuickWidget::event(param1);
		}

		QEvent* sigval1 = param1;
		bool callback_return_value = miqt_exec_callback_QQuickWidget_event(this, handle__event, sigval1);
		return callback_return_value;
	}

	friend bool QQuickWidget_virtualbase_event(void* self, QEvent* param1);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__paintEvent = 0;

	// Subclass to allow providing a Go implementation
	virtual void paintEvent(QPaintEvent* event) override {
		if (handle__paintEvent == 0) {
			QQuickWidget::paintEvent(event);
			return;
		}

		QPaintEvent* sigval1 = event;
		miqt_exec_callback_QQuickWidget_paintEvent(this, handle__paintEvent, sigval1);

	}

	friend void QQuickWidget_virtualbase_paintEvent(void* self, QPaintEvent* event);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__focusNextPrevChild = 0;

	// Subclass to allow providing a Go implementation
	virtual bool focusNextPrevChild(bool next) override {
		if (handle__focusNextPrevChild == 0) {
			return QQuickWidget::focusNextPrevChild(next);
		}

		bool sigval1 = next;
		bool callback_return_value = miqt_exec_callback_QQuickWidget_focusNextPrevChild(this, handle__focusNextPrevChild, sigval1);
		return callback_return_value;
	}

	friend bool QQuickWidget_virtualbase_focusNextPrevChild(void* self, bool next);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__devType = 0;

	// Subclass to allow providing a Go implementation
	virtual int devType() const override {
		if (handle__devType == 0) {
			return QQuickWidget::devType();
		}

		int callback_return_value = miqt_exec_callback_QQuickWidget_devType(this, handle__devType);
		return static_cast<int>(callback_return_value);
	}

	friend int QQuickWidget_virtualbase_devType(const void* self);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__setVisible = 0;

	// Subclass to allow providing a Go implementation
	virtual void setVisible(bool visible) override {
		if (handle__setVisible == 0) {
			QQuickWidget::setVisible(visible);
			return;
		}

		bool sigval1 = visible;
		miqt_exec_callback_QQuickWidget_setVisible(this, handle__setVisible, sigval1);

	}

	friend void QQuickWidget_virtualbase_setVisible(void* self, bool visible);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__minimumSizeHint = 0;

	// Subclass to allow providing a Go implementation
	virtual QSize minimumSizeHint() const override {
		if (handle__minimumSizeHint == 0) {
			return QQuickWidget::minimumSizeHint();
		}

		QSize* callback_return_value = miqt_exec_callback_QQuickWidget_minimumSizeHint(this, handle__minimumSizeHint);
		QSize callback_return_value_ret = *callback_return_value;
		delete callback_return_value;
		return callback_return_value_ret;
	}

	friend QSize* QQuickWidget_virtualbase_minimumSizeHint(const void* self);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__heightForWidth = 0;

	// Subclass to allow providing a Go implementation
	virtual int heightForWidth(int param1) const override {
		if (handle__heightForWidth == 0) {
			return QQuickWidget::heightForWidth(param1);
		}

		int sigval1 = param1;
		int callback_return_value = miqt_exec_callback_QQuickWidget_heightForWidth(this, handle__heightForWidth, sigval1);
		return static_cast<int>(callback_return_value);
	}

	friend int QQuickWidget_virtualbase_heightForWidth(const void* self, int param1);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__hasHeightForWidth = 0;

	// Subclass to allow providing a Go implementation
	virtual bool hasHeightForWidth() const override {
		if (handle__hasHeightForWidth == 0) {
			return QQuickWidget::hasHeightForWidth();
		}

		bool callback_return_value = miqt_exec_callback_QQuickWidget_hasHeightForWidth(this, handle__hasHeightForWidth);
		return callback_return_value;
	}

	friend bool QQuickWidget_virtualbase_hasHeightForWidth(const void* self);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__paintEngine = 0;

	// Subclass to allow providing a Go implementation
	virtual QPaintEngine* paintEngine() const override {
		if (handle__paintEngine == 0) {
			return QQuickWidget::paintEngine();
		}

		QPaintEngine* callback_return_value = miqt_exec_callback_QQuickWidget_paintEngine(this, handle__paintEngine);
		return callback_return_value;
	}

	friend QPaintEngine* QQuickWidget_virtualbase_paintEngine(const void* self);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__enterEvent = 0;

	// Subclass to allow providing a Go implementation
	virtual void enterEvent(QEnterEvent* event) override {
		if (handle__enterEvent == 0) {
			QQuickWidget::enterEvent(event);
			return;
		}

		QEnterEvent* sigval1 = event;
		miqt_exec_callback_QQuickWidget_enterEvent(this, handle__enterEvent, sigval1);

	}

	friend void QQuickWidget_virtualbase_enterEvent(void* self, QEnterEvent* event);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__leaveEvent = 0;

	// Subclass to allow providing a Go implementation
	virtual void leaveEvent(QEvent* event) override {
		if (handle__leaveEvent == 0) {
			QQuickWidget::leaveEvent(event);
			return;
		}

		QEvent* sigval1 = event;
		miqt_exec_callback_QQuickWidget_leaveEvent(this, handle__leaveEvent, sigval1);

	}

	friend void QQuickWidget_virtualbase_leaveEvent(void* self, QEvent* event);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__moveEvent = 0;

	// Subclass to allow providing a Go implementation
	virtual void moveEvent(QMoveEvent* event) override {
		if (handle__moveEvent == 0) {
			QQuickWidget::moveEvent(event);
			return;
		}

		QMoveEvent* sigval1 = event;
		miqt_exec_callback_QQuickWidget_moveEvent(this, handle__moveEvent, sigval1);

	}

	friend void QQuickWidget_virtualbase_moveEvent(void* self, QMoveEvent* event);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__closeEvent = 0;

	// Subclass to allow providing a Go implementation
	virtual void closeEvent(QCloseEvent* event) override {
		if (handle__closeEvent == 0) {
			QQuickWidget::closeEvent(event);
			return;
		}

		QCloseEvent* sigval1 = event;
		miqt_exec_callback_QQuickWidget_closeEvent(this, handle__closeEvent, sigval1);

	}

	friend void QQuickWidget_virtualbase_closeEvent(void* self, QCloseEvent* event);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__contextMenuEvent = 0;

	// Subclass to allow providing a Go implementation
	virtual void contextMenuEvent(QContextMenuEvent* event) override {
		if (handle__contextMenuEvent == 0) {
			QQuickWidget::contextMenuEvent(event);
			return;
		}

		QContextMenuEvent* sigval1 = event;
		miqt_exec_callback_QQuickWidget_contextMenuEvent(this, handle__contextMenuEvent, sigval1);

	}

	friend void QQuickWidget_virtualbase_contextMenuEvent(void* self, QContextMenuEvent* event);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__tabletEvent = 0;

	// Subclass to allow providing a Go implementation
	virtual void tabletEvent(QTabletEvent* event) override {
		if (handle__tabletEvent == 0) {
			QQuickWidget::tabletEvent(event);
			return;
		}

		QTabletEvent* sigval1 = event;
		miqt_exec_callback_QQuickWidget_tabletEvent(this, handle__tabletEvent, sigval1);

	}

	friend void QQuickWidget_virtualbase_tabletEvent(void* self, QTabletEvent* event);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__actionEvent = 0;

	// Subclass to allow providing a Go implementation
	virtual void actionEvent(QActionEvent* event) override {
		if (handle__actionEvent == 0) {
			QQuickWidget::actionEvent(event);
			return;
		}

		QActionEvent* sigval1 = event;
		miqt_exec_callback_QQuickWidget_actionEvent(this, handle__actionEvent, sigval1);

	}

	friend void QQuickWidget_virtualbase_actionEvent(void* self, QActionEvent* event);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__nativeEvent = 0;

	// Subclass to allow providing a Go implementation
	virtual bool nativeEvent(const QByteArray& eventType, void* message, qintptr* result) override {
		if (handle__nativeEvent == 0) {
			return QQuickWidget::nativeEvent(eventType, message, result);
		}

		const QByteArray eventType_qb = eventType;
		struct miqt_string eventType_ms;
		eventType_ms.len = eventType_qb.length();
		eventType_ms.data = static_cast<char*>(malloc(eventType_ms.len));
		memcpy(eventType_ms.data, eventType_qb.data(), eventType_ms.len);
		struct miqt_string sigval1 = eventType_ms;
		void* sigval2 = message;
		qintptr* result_ret = result;
		intptr_t* sigval3 = (intptr_t*)(result_ret);
		bool callback_return_value = miqt_exec_callback_QQuickWidget_nativeEvent(this, handle__nativeEvent, sigval1, sigval2, sigval3);
		return callback_return_value;
	}

	friend bool QQuickWidget_virtualbase_nativeEvent(void* self, struct miqt_string eventType, void* message, intptr_t* result);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__changeEvent = 0;

	// Subclass to allow providing a Go implementation
	virtual void changeEvent(QEvent* param1) override {
		if (handle__changeEvent == 0) {
			QQuickWidget::changeEvent(param1);
			return;
		}

		QEvent* sigval1 = param1;
		miqt_exec_callback_QQuickWidget_changeEvent(this, handle__changeEvent, sigval1);

	}

	friend void QQuickWidget_virtualbase_changeEvent(void* self, QEvent* param1);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__metric = 0;

	// Subclass to allow providing a Go implementation
	virtual int metric(QPaintDevice::PaintDeviceMetric param1) const override {
		if (handle__metric == 0) {
			return QQuickWidget::metric(param1);
		}

		QPaintDevice::PaintDeviceMetric param1_ret = param1;
		int sigval1 = static_cast<int>(param1_ret);
		int callback_return_value = miqt_exec_callback_QQuickWidget_metric(this, handle__metric, sigval1);
		return static_cast<int>(callback_return_value);
	}

	friend int QQuickWidget_virtualbase_metric(const void* self, int param1);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__initPainter = 0;

	// Subclass to allow providing a Go implementation
	virtual void initPainter(QPainter* painter) const override {
		if (handle__initPainter == 0) {
			QQuickWidget::initPainter(painter);
			return;
		}

		QPainter* sigval1 = painter;
		miqt_exec_callback_QQuickWidget_initPainter(this, handle__initPainter, sigval1);

	}

	friend void QQuickWidget_virtualbase_initPainter(const void* self, QPainter* painter);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__redirected = 0;

	// Subclass to allow providing a Go implementation
	virtual QPaintDevice* redirected(QPoint* offset) const override {
		if (handle__redirected == 0) {
			return QQuickWidget::redirected(offset);
		}

		QPoint* sigval1 = offset;
		QPaintDevice* callback_return_value = miqt_exec_callback_QQuickWidget_redirected(this, handle__redirected, sigval1);
		return callback_return_value;
	}

	friend QPaintDevice* QQuickWidget_virtualbase_redirected(const void* self, QPoint* offset);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__sharedPainter = 0;

	// Subclass to allow providing a Go implementation
	virtual QPainter* sharedPainter() const override {
		if (handle__sharedPainter == 0) {
			return QQuickWidget::sharedPainter();
		}

		QPainter* callback_return_value = miqt_exec_callback_QQuickWidget_sharedPainter(this, handle__sharedPainter);
		return callback_return_value;
	}

	friend QPainter* QQuickWidget_virtualbase_sharedPainter(const void* self);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__inputMethodEvent = 0;

	// Subclass to allow providing a Go implementation
	virtual void inputMethodEvent(QInputMethodEvent* param1) override {
		if (handle__inputMethodEvent == 0) {
			QQuickWidget::inputMethodEvent(param1);
			return;
		}

		QInputMethodEvent* sigval1 = param1;
		miqt_exec_callback_QQuickWidget_inputMethodEvent(this, handle__inputMethodEvent, sigval1);

	}

	friend void QQuickWidget_virtualbase_inputMethodEvent(void* self, QInputMethodEvent* param1);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__inputMethodQuery = 0;

	// Subclass to allow providing a Go implementation
	virtual QVariant inputMethodQuery(Qt::InputMethodQuery param1) const override {
		if (handle__inputMethodQuery == 0) {
			return QQuickWidget::inputMethodQuery(param1);
		}

		Qt::InputMethodQuery param1_ret = param1;
		int sigval1 = static_cast<int>(param1_ret);
		QVariant* callback_return_value = miqt_exec_callback_QQuickWidget_inputMethodQuery(this, handle__inputMethodQuery, sigval1);
		QVariant callback_return_value_ret = *callback_return_value;
		delete callback_return_value;
		return callback_return_value_ret;
	}

	friend QVariant* QQuickWidget_virtualbase_inputMethodQuery(const void* self, int param1);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__eventFilter = 0;

	// Subclass to allow providing a Go implementation
	virtual bool eventFilter(QObject* watched, QEvent* event) override {
		if (handle__eventFilter == 0) {
			return QQuickWidget::eventFilter(watched, event);
		}

		QObject* sigval1 = watched;
		QEvent* sigval2 = event;
		bool callback_return_value = miqt_exec_callback_QQuickWidget_eventFilter(this, handle__eventFilter, sigval1, sigval2);
		return callback_return_value;
	}

	friend bool QQuickWidget_virtualbase_eventFilter(void* self, QObject* watched, QEvent* event);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__childEvent = 0;

	// Subclass to allow providing a Go implementation
	virtual void childEvent(QChildEvent* event) override {
		if (handle__childEvent == 0) {
			QQuickWidget::childEvent(event);
			return;
		}

		QChildEvent* sigval1 = event;
		miqt_exec_callback_QQuickWidget_childEvent(this, handle__childEvent, sigval1);

	}

	friend void QQuickWidget_virtualbase_childEvent(void* self, QChildEvent* event);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__customEvent = 0;

	// Subclass to allow providing a Go implementation
	virtual void customEvent(QEvent* event) override {
		if (handle__customEvent == 0) {
			QQuickWidget::customEvent(event);
			return;
		}

		QEvent* sigval1 = event;
		miqt_exec_callback_QQuickWidget_customEvent(this, handle__customEvent, sigval1);

	}

	friend void QQuickWidget_virtualbase_customEvent(void* self, QEvent* event);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__connectNotify = 0;

	// Subclass to allow providing a Go implementation
	virtual void connectNotify(const QMetaMethod& signal) override {
		if (handle__connectNotify == 0) {
			QQuickWidget::connectNotify(signal);
			return;
		}

		const QMetaMethod& signal_ret = signal;
		// Cast returned reference into pointer
		QMetaMethod* sigval1 = const_cast<QMetaMethod*>(&signal_ret);
		miqt_exec_callback_QQuickWidget_connectNotify(this, handle__connectNotify, sigval1);

	}

	friend void QQuickWidget_virtualbase_connectNotify(void* self, QMetaMethod* signal);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__disconnectNotify = 0;

	// Subclass to allow providing a Go implementation
	virtual void disconnectNotify(const QMetaMethod& signal) override {
		if (handle__disconnectNotify == 0) {
			QQuickWidget::disconnectNotify(signal);
			return;
		}

		const QMetaMethod& signal_ret = signal;
		// Cast returned reference into pointer
		QMetaMethod* sigval1 = const_cast<QMetaMethod*>(&signal_ret);
		miqt_exec_callback_QQuickWidget_disconnectNotify(this, handle__disconnectNotify, sigval1);

	}

	friend void QQuickWidget_virtualbase_disconnectNotify(void* self, QMetaMethod* signal);

	// Wrappers to allow calling protected methods:
	friend void QQuickWidget_protectedbase_updateMicroFocus(bool* _dynamic_cast_ok, void* self);
	friend void QQuickWidget_protectedbase_create(bool* _dynamic_cast_ok, void* self);
	friend void QQuickWidget_protectedbase_destroy(bool* _dynamic_cast_ok, void* self);
	friend bool QQuickWidget_protectedbase_focusNextChild(bool* _dynamic_cast_ok, void* self);
	friend bool QQuickWidget_protectedbase_focusPreviousChild(bool* _dynamic_cast_ok, void* self);
	friend QObject* QQuickWidget_protectedbase_sender(bool* _dynamic_cast_ok, const void* self);
	friend int QQuickWidget_protectedbase_senderSignalIndex(bool* _dynamic_cast_ok, const void* self);
	friend int QQuickWidget_protectedbase_receivers(bool* _dynamic_cast_ok, const void* self, const char* signal);
	friend bool QQuickWidget_protectedbase_isSignalConnected(bool* _dynamic_cast_ok, const void* self, QMetaMethod* signal);
};

QQuickWidget* QQuickWidget_new(QWidget* parent) {
	return new (std::nothrow) MiqtVirtualQQuickWidget(parent);
}

QQuickWidget* QQuickWidget_new2() {
	return new (std::nothrow) MiqtVirtualQQuickWidget();
}

QQuickWidget* QQuickWidget_new3(QQmlEngine* engine, QWidget* parent) {
	return new (std::nothrow) MiqtVirtualQQuickWidget(engine, parent);
}

QQuickWidget* QQuickWidget_new4(QUrl* source) {
	return new (std::nothrow) MiqtVirtualQQuickWidget(*source);
}

QQuickWidget* QQuickWidget_new5(QUrl* source, QWidget* parent) {
	return new (std::nothrow) MiqtVirtualQQuickWidget(*source, parent);
}

void QQuickWidget_virtbase(QQuickWidget* src, QWidget** outptr_QWidget) {
	*outptr_QWidget = static_cast<QWidget*>(src);
}

QMetaObject* QQuickWidget_metaObject(const QQuickWidget* self) {
	return (QMetaObject*) self->metaObject();
}

void* QQuickWidget_metacast(QQuickWidget* self, const char* param1) {
	return self->qt_metacast(param1);
}

struct miqt_string QQuickWidget_tr(const char* s) {
	QString _ret = QQuickWidget::tr(s);
	// Convert QString from UTF-16 in C++ RAII memory to UTF-8 in manually-managed C memory
	QByteArray _b = _ret.toUtf8();
	struct miqt_string _ms;
	_ms.len = _b.length();
	_ms.data = static_cast<char*>(malloc(_ms.len));
	memcpy(_ms.data, _b.data(), _ms.len);
	return _ms;
}

QUrl* QQuickWidget_source(const QQuickWidget* self) {
	return new QUrl(self->source());
}

QQmlEngine* QQuickWidget_engine(const QQuickWidget* self) {
	return self->engine();
}

QQmlContext* QQuickWidget_rootContext(const QQuickWidget* self) {
	return self->rootContext();
}

QQuickItem* QQuickWidget_rootObject(const QQuickWidget* self) {
	return self->rootObject();
}

int QQuickWidget_resizeMode(const QQuickWidget* self) {
	QQuickWidget::ResizeMode _ret = self->resizeMode();
	return static_cast<int>(_ret);
}

void QQuickWidget_setResizeMode(QQuickWidget* self, int resizeMode) {
	self->setResizeMode(static_cast<QQuickWidget::ResizeMode>(resizeMode));
}

int QQuickWidget_status(const QQuickWidget* self) {
	QQuickWidget::Status _ret = self->status();
	return static_cast<int>(_ret);
}

struct miqt_array /* of QQmlError* */  QQuickWidget_errors(const QQuickWidget* self) {
	QList<QQmlError> _ret = self->errors();
	// Convert QList<> from C++ memory to manually-managed C memory
	QQmlError** _arr = static_cast<QQmlError**>(malloc(sizeof(QQmlError*) * _ret.length()));
	for (size_t i = 0, e = _ret.length(); i < e; ++i) {
		_arr[i] = new QQmlError(_ret[i]);
	}
	struct miqt_array _out;
	_out.len = _ret.length();
	_out.data = static_cast<void*>(_arr);
	return _out;
}

QSize* QQuickWidget_sizeHint(const QQuickWidget* self) {
	return new QSize(self->sizeHint());
}

QSize* QQuickWidget_initialSize(const QQuickWidget* self) {
	return new QSize(self->initialSize());
}

void QQuickWidget_setFormat(QQuickWidget* self, QSurfaceFormat* format) {
	self->setFormat(*format);
}

QSurfaceFormat* QQuickWidget_format(const QQuickWidget* self) {
	return new QSurfaceFormat(self->format());
}

QImage* QQuickWidget_grabFramebuffer(const QQuickWidget* self) {
	return new QImage(self->grabFramebuffer());
}

void QQuickWidget_setClearColor(QQuickWidget* self, QColor* color) {
	self->setClearColor(*color);
}

QQuickWindow* QQuickWidget_quickWindow(const QQuickWidget* self) {
	return self->quickWindow();
}

void QQuickWidget_setSource(QQuickWidget* self, QUrl* source) {
	self->setSource(*source);
}

void QQuickWidget_setContent(QQuickWidget* self, QUrl* url, QQmlComponent* component, QObject* item) {
	self->setContent(*url, component, item);
}

void QQuickWidget_statusChanged(QQuickWidget* self, int param1) {
	self->statusChanged(static_cast<QQuickWidget::Status>(param1));
}

void QQuickWidget_connect_statusChanged(QQuickWidget* self, intptr_t slot) {
	QQuickWidget::connect(self, static_cast<void (QQuickWidget::*)(QQuickWidget::Status)>(&QQuickWidget::statusChanged), self, [=](QQuickWidget::Status param1) {
		QQuickWidget::Status param1_ret = param1;
		int sigval1 = static_cast<int>(param1_ret);
		miqt_exec_callback_QQuickWidget_statusChanged(slot, sigval1);
	});
}

void QQuickWidget_sceneGraphError(QQuickWidget* self, int error, struct miqt_string message) {
	QString message_QString = QString::fromUtf8(message.data, message.len);
	self->sceneGraphError(static_cast<QQuickWindow::SceneGraphError>(error), message_QString);
}

void QQuickWidget_connect_sceneGraphError(QQuickWidget* self, intptr_t slot) {
	QQuickWidget::connect(self, static_cast<void (QQuickWidget::*)(QQuickWindow::SceneGraphError, const QString&)>(&QQuickWidget::sceneGraphError), self, [=](QQuickWindow::SceneGraphError error, const QString& message) {
		QQuickWindow::SceneGraphError error_ret = error;
		int sigval1 = static_cast<int>(error_ret);
		const QString message_ret = message;
		// Convert QString from UTF-16 in C++ RAII memory to UTF-8 in manually-managed C memory
		QByteArray message_b = message_ret.toUtf8();
		struct miqt_string message_ms;
		message_ms.len = message_b.length();
		message_ms.data = static_cast<char*>(malloc(message_ms.len));
		memcpy(message_ms.data, message_b.data(), message_ms.len);
		struct miqt_string sigval2 = message_ms;
		miqt_exec_callback_QQuickWidget_sceneGraphError(slot, sigval1, sigval2);
	});
}

struct miqt_string QQuickWidget_tr2(const char* s, const char* c) {
	QString _ret = QQuickWidget::tr(s, c);
	// Convert QString from UTF-16 in C++ RAII memory to UTF-8 in manually-managed C memory
	QByteArray _b = _ret.toUtf8();
	struct miqt_string _ms;
	_ms.len = _b.length();
	_ms.data = static_cast<char*>(malloc(_ms.len));
	memcpy(_ms.data, _b.data(), _ms.len);
	return _ms;
}

struct miqt_string QQuickWidget_tr3(const char* s, const char* c, int n) {
	QString _ret = QQuickWidget::tr(s, c, static_cast<int>(n));
	// Convert QString from UTF-16 in C++ RAII memory to UTF-8 in manually-managed C memory
	QByteArray _b = _ret.toUtf8();
	struct miqt_string _ms;
	_ms.len = _b.length();
	_ms.data = static_cast<char*>(malloc(_ms.len));
	memcpy(_ms.data, _b.data(), _ms.len);
	return _ms;
}

bool QQuickWidget_override_virtual_sizeHint(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__sizeHint = slot;
	return true;
}

QSize* QQuickWidget_virtualbase_sizeHint(const void* self) {
	return new QSize(static_cast<const MiqtVirtualQQuickWidget*>(self)->QQuickWidget::sizeHint());
}

bool QQuickWidget_override_virtual_resizeEvent(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__resizeEvent = slot;
	return true;
}

void QQuickWidget_virtualbase_resizeEvent(void* self, QResizeEvent* param1) {
	static_cast<MiqtVirtualQQuickWidget*>(self)->QQuickWidget::resizeEvent(param1);
}

bool QQuickWidget_override_virtual_timerEvent(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__timerEvent = slot;
	return true;
}

void QQuickWidget_virtualbase_timerEvent(void* self, QTimerEvent* param1) {
	static_cast<MiqtVirtualQQuickWidget*>(self)->QQuickWidget::timerEvent(param1);
}

bool QQuickWidget_override_virtual_keyPressEvent(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__keyPressEvent = slot;
	return true;
}

void QQuickWidget_virtualbase_keyPressEvent(void* self, QKeyEvent* param1) {
	static_cast<MiqtVirtualQQuickWidget*>(self)->QQuickWidget::keyPressEvent(param1);
}

bool QQuickWidget_override_virtual_keyReleaseEvent(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__keyReleaseEvent = slot;
	return true;
}

void QQuickWidget_virtualbase_keyReleaseEvent(void* self, QKeyEvent* param1) {
	static_cast<MiqtVirtualQQuickWidget*>(self)->QQuickWidget::keyReleaseEvent(param1);
}

bool QQuickWidget_override_virtual_mousePressEvent(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__mousePressEvent = slot;
	return true;
}

void QQuickWidget_virtualbase_mousePressEvent(void* self, QMouseEvent* param1) {
	static_cast<MiqtVirtualQQuickWidget*>(self)->QQuickWidget::mousePressEvent(param1);
}

bool QQuickWidget_override_virtual_mouseReleaseEvent(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__mouseReleaseEvent = slot;
	return true;
}

void QQuickWidget_virtualbase_mouseReleaseEvent(void* self, QMouseEvent* param1) {
	static_cast<MiqtVirtualQQuickWidget*>(self)->QQuickWidget::mouseReleaseEvent(param1);
}

bool QQuickWidget_override_virtual_mouseMoveEvent(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__mouseMoveEvent = slot;
	return true;
}

void QQuickWidget_virtualbase_mouseMoveEvent(void* self, QMouseEvent* param1) {
	static_cast<MiqtVirtualQQuickWidget*>(self)->QQuickWidget::mouseMoveEvent(param1);
}

bool QQuickWidget_override_virtual_mouseDoubleClickEvent(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__mouseDoubleClickEvent = slot;
	return true;
}

void QQuickWidget_virtualbase_mouseDoubleClickEvent(void* self, QMouseEvent* param1) {
	static_cast<MiqtVirtualQQuickWidget*>(self)->QQuickWidget::mouseDoubleClickEvent(param1);
}

bool QQuickWidget_override_virtual_showEvent(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__showEvent = slot;
	return true;
}

void QQuickWidget_virtualbase_showEvent(void* self, QShowEvent* param1) {
	static_cast<MiqtVirtualQQuickWidget*>(self)->QQuickWidget::showEvent(param1);
}

bool QQuickWidget_override_virtual_hideEvent(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__hideEvent = slot;
	return true;
}

void QQuickWidget_virtualbase_hideEvent(void* self, QHideEvent* param1) {
	static_cast<MiqtVirtualQQuickWidget*>(self)->QQuickWidget::hideEvent(param1);
}

bool QQuickWidget_override_virtual_focusInEvent(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__focusInEvent = slot;
	return true;
}

void QQuickWidget_virtualbase_focusInEvent(void* self, QFocusEvent* event) {
	static_cast<MiqtVirtualQQuickWidget*>(self)->QQuickWidget::focusInEvent(event);
}

bool QQuickWidget_override_virtual_focusOutEvent(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__focusOutEvent = slot;
	return true;
}

void QQuickWidget_virtualbase_focusOutEvent(void* self, QFocusEvent* event) {
	static_cast<MiqtVirtualQQuickWidget*>(self)->QQuickWidget::focusOutEvent(event);
}

bool QQuickWidget_override_virtual_wheelEvent(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__wheelEvent = slot;
	return true;
}

void QQuickWidget_virtualbase_wheelEvent(void* self, QWheelEvent* param1) {
	static_cast<MiqtVirtualQQuickWidget*>(self)->QQuickWidget::wheelEvent(param1);
}

bool QQuickWidget_override_virtual_dragEnterEvent(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__dragEnterEvent = slot;
	return true;
}

void QQuickWidget_virtualbase_dragEnterEvent(void* self, QDragEnterEvent* param1) {
	static_cast<MiqtVirtualQQuickWidget*>(self)->QQuickWidget::dragEnterEvent(param1);
}

bool QQuickWidget_override_virtual_dragMoveEvent(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__dragMoveEvent = slot;
	return true;
}

void QQuickWidget_virtualbase_dragMoveEvent(void* self, QDragMoveEvent* param1) {
	static_cast<MiqtVirtualQQuickWidget*>(self)->QQuickWidget::dragMoveEvent(param1);
}

bool QQuickWidget_override_virtual_dragLeaveEvent(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__dragLeaveEvent = slot;
	return true;
}

void QQuickWidget_virtualbase_dragLeaveEvent(void* self, QDragLeaveEvent* param1) {
	static_cast<MiqtVirtualQQuickWidget*>(self)->QQuickWidget::dragLeaveEvent(param1);
}

bool QQuickWidget_override_virtual_dropEvent(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__dropEvent = slot;
	return true;
}

void QQuickWidget_virtualbase_dropEvent(void* self, QDropEvent* param1) {
	static_cast<MiqtVirtualQQuickWidget*>(self)->QQuickWidget::dropEvent(param1);
}

bool QQuickWidget_override_virtual_event(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__event = slot;
	return true;
}

bool QQuickWidget_virtualbase_event(void* self, QEvent* param1) {
	return static_cast<MiqtVirtualQQuickWidget*>(self)->QQuickWidget::event(param1);
}

bool QQuickWidget_override_virtual_paintEvent(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__paintEvent = slot;
	return true;
}

void QQuickWidget_virtualbase_paintEvent(void* self, QPaintEvent* event) {
	static_cast<MiqtVirtualQQuickWidget*>(self)->QQuickWidget::paintEvent(event);
}

bool QQuickWidget_override_virtual_focusNextPrevChild(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__focusNextPrevChild = slot;
	return true;
}

bool QQuickWidget_virtualbase_focusNextPrevChild(void* self, bool next) {
	return static_cast<MiqtVirtualQQuickWidget*>(self)->QQuickWidget::focusNextPrevChild(next);
}

bool QQuickWidget_override_virtual_devType(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__devType = slot;
	return true;
}

int QQuickWidget_virtualbase_devType(const void* self) {
	return static_cast<const MiqtVirtualQQuickWidget*>(self)->QQuickWidget::devType();
}

bool QQuickWidget_override_virtual_setVisible(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__setVisible = slot;
	return true;
}

void QQuickWidget_virtualbase_setVisible(void* self, bool visible) {
	static_cast<MiqtVirtualQQuickWidget*>(self)->QQuickWidget::setVisible(visible);
}

bool QQuickWidget_override_virtual_minimumSizeHint(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__minimumSizeHint = slot;
	return true;
}

QSize* QQuickWidget_virtualbase_minimumSizeHint(const void* self) {
	return new QSize(static_cast<const MiqtVirtualQQuickWidget*>(self)->QQuickWidget::minimumSizeHint());
}

bool QQuickWidget_override_virtual_heightForWidth(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__heightForWidth = slot;
	return true;
}

int QQuickWidget_virtualbase_heightForWidth(const void* self, int param1) {
	return static_cast<const MiqtVirtualQQuickWidget*>(self)->QQuickWidget::heightForWidth(static_cast<int>(param1));
}

bool QQuickWidget_override_virtual_hasHeightForWidth(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__hasHeightForWidth = slot;
	return true;
}

bool QQuickWidget_virtualbase_hasHeightForWidth(const void* self) {
	return static_cast<const MiqtVirtualQQuickWidget*>(self)->QQuickWidget::hasHeightForWidth();
}

bool QQuickWidget_override_virtual_paintEngine(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__paintEngine = slot;
	return true;
}

QPaintEngine* QQuickWidget_virtualbase_paintEngine(const void* self) {
	return static_cast<const MiqtVirtualQQuickWidget*>(self)->QQuickWidget::paintEngine();
}

bool QQuickWidget_override_virtual_enterEvent(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__enterEvent = slot;
	return true;
}

void QQuickWidget_virtualbase_enterEvent(void* self, QEnterEvent* event) {
	static_cast<MiqtVirtualQQuickWidget*>(self)->QQuickWidget::enterEvent(event);
}

bool QQuickWidget_override_virtual_leaveEvent(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__leaveEvent = slot;
	return true;
}

void QQuickWidget_virtualbase_leaveEvent(void* self, QEvent* event) {
	static_cast<MiqtVirtualQQuickWidget*>(self)->QQuickWidget::leaveEvent(event);
}

bool QQuickWidget_override_virtual_moveEvent(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__moveEvent = slot;
	return true;
}

void QQuickWidget_virtualbase_moveEvent(void* self, QMoveEvent* event) {
	static_cast<MiqtVirtualQQuickWidget*>(self)->QQuickWidget::moveEvent(event);
}

bool QQuickWidget_override_virtual_closeEvent(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__closeEvent = slot;
	return true;
}

void QQuickWidget_virtualbase_closeEvent(void* self, QCloseEvent* event) {
	static_cast<MiqtVirtualQQuickWidget*>(self)->QQuickWidget::closeEvent(event);
}

bool QQuickWidget_override_virtual_contextMenuEvent(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__contextMenuEvent = slot;
	return true;
}

void QQuickWidget_virtualbase_contextMenuEvent(void* self, QContextMenuEvent* event) {
	static_cast<MiqtVirtualQQuickWidget*>(self)->QQuickWidget::contextMenuEvent(event);
}

bool QQuickWidget_override_virtual_tabletEvent(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__tabletEvent = slot;
	return true;
}

void QQuickWidget_virtualbase_tabletEvent(void* self, QTabletEvent* event) {
	static_cast<MiqtVirtualQQuickWidget*>(self)->QQuickWidget::tabletEvent(event);
}

bool QQuickWidget_override_virtual_actionEvent(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__actionEvent = slot;
	return true;
}

void QQuickWidget_virtualbase_actionEvent(void* self, QActionEvent* event) {
	static_cast<MiqtVirtualQQuickWidget*>(self)->QQuickWidget::actionEvent(event);
}

bool QQuickWidget_override_virtual_nativeEvent(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__nativeEvent = slot;
	return true;
}

bool QQuickWidget_virtualbase_nativeEvent(void* self, struct miqt_string eventType, void* message, intptr_t* result) {
	QByteArray eventType_QByteArray(eventType.data, eventType.len);
	return static_cast<MiqtVirtualQQuickWidget*>(self)->QQuickWidget::nativeEvent(eventType_QByteArray, message, (qintptr*)(result));
}

bool QQuickWidget_override_virtual_changeEvent(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__changeEvent = slot;
	return true;
}

void QQuickWidget_virtualbase_changeEvent(void* self, QEvent* param1) {
	static_cast<MiqtVirtualQQuickWidget*>(self)->QQuickWidget::changeEvent(param1);
}

bool QQuickWidget_override_virtual_metric(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__metric = slot;
	return true;
}

int QQuickWidget_virtualbase_metric(const void* self, int param1) {
	return static_cast<const MiqtVirtualQQuickWidget*>(self)->QQuickWidget::metric(static_cast<MiqtVirtualQQuickWidget::PaintDeviceMetric>(param1));
}

bool QQuickWidget_override_virtual_initPainter(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__initPainter = slot;
	return true;
}

void QQuickWidget_virtualbase_initPainter(const void* self, QPainter* painter) {
	static_cast<const MiqtVirtualQQuickWidget*>(self)->QQuickWidget::initPainter(painter);
}

bool QQuickWidget_override_virtual_redirected(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__redirected = slot;
	return true;
}

QPaintDevice* QQuickWidget_virtualbase_redirected(const void* self, QPoint* offset) {
	return static_cast<const MiqtVirtualQQuickWidget*>(self)->QQuickWidget::redirected(offset);
}

bool QQuickWidget_override_virtual_sharedPainter(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__sharedPainter = slot;
	return true;
}

QPainter* QQuickWidget_virtualbase_sharedPainter(const void* self) {
	return static_cast<const MiqtVirtualQQuickWidget*>(self)->QQuickWidget::sharedPainter();
}

bool QQuickWidget_override_virtual_inputMethodEvent(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__inputMethodEvent = slot;
	return true;
}

void QQuickWidget_virtualbase_inputMethodEvent(void* self, QInputMethodEvent* param1) {
	static_cast<MiqtVirtualQQuickWidget*>(self)->QQuickWidget::inputMethodEvent(param1);
}

bool QQuickWidget_override_virtual_inputMethodQuery(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__inputMethodQuery = slot;
	return true;
}

QVariant* QQuickWidget_virtualbase_inputMethodQuery(const void* self, int param1) {
	return new QVariant(static_cast<const MiqtVirtualQQuickWidget*>(self)->QQuickWidget::inputMethodQuery(static_cast<Qt::InputMethodQuery>(param1)));
}

bool QQuickWidget_override_virtual_eventFilter(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__eventFilter = slot;
	return true;
}

bool QQuickWidget_virtualbase_eventFilter(void* self, QObject* watched, QEvent* event) {
	return static_cast<MiqtVirtualQQuickWidget*>(self)->QQuickWidget::eventFilter(watched, event);
}

bool QQuickWidget_override_virtual_childEvent(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__childEvent = slot;
	return true;
}

void QQuickWidget_virtualbase_childEvent(void* self, QChildEvent* event) {
	static_cast<MiqtVirtualQQuickWidget*>(self)->QQuickWidget::childEvent(event);
}

bool QQuickWidget_override_virtual_customEvent(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__customEvent = slot;
	return true;
}

void QQuickWidget_virtualbase_customEvent(void* self, QEvent* event) {
	static_cast<MiqtVirtualQQuickWidget*>(self)->QQuickWidget::customEvent(event);
}

bool QQuickWidget_override_virtual_connectNotify(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__connectNotify = slot;
	return true;
}

void QQuickWidget_virtualbase_connectNotify(void* self, QMetaMethod* signal) {
	static_cast<MiqtVirtualQQuickWidget*>(self)->QQuickWidget::connectNotify(*signal);
}

bool QQuickWidget_override_virtual_disconnectNotify(void* self, intptr_t slot) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__disconnectNotify = slot;
	return true;
}

void QQuickWidget_virtualbase_disconnectNotify(void* self, QMetaMethod* signal) {
	static_cast<MiqtVirtualQQuickWidget*>(self)->QQuickWidget::disconnectNotify(*signal);
}

QSize* QQuickWidget_virtualreturncopy_QSize(QSize* src) {
	return new QSize(*src);
}

QVariant* QQuickWidget_virtualreturncopy_QVariant(QVariant* src) {
	return new QVariant(*src);
}

void QQuickWidget_protectedbase_updateMicroFocus(bool* _dynamic_cast_ok, void* self) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		*_dynamic_cast_ok = false;
		return ;
	}

	*_dynamic_cast_ok = true;
	self_cast->updateMicroFocus();
}

void QQuickWidget_protectedbase_create(bool* _dynamic_cast_ok, void* self) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		*_dynamic_cast_ok = false;
		return ;
	}

	*_dynamic_cast_ok = true;
	self_cast->create();
}

void QQuickWidget_protectedbase_destroy(bool* _dynamic_cast_ok, void* self) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		*_dynamic_cast_ok = false;
		return ;
	}

	*_dynamic_cast_ok = true;
	self_cast->destroy();
}

bool QQuickWidget_protectedbase_focusNextChild(bool* _dynamic_cast_ok, void* self) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		*_dynamic_cast_ok = false;
		return false;
	}

	*_dynamic_cast_ok = true;
	return self_cast->focusNextChild();
}

bool QQuickWidget_protectedbase_focusPreviousChild(bool* _dynamic_cast_ok, void* self) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		*_dynamic_cast_ok = false;
		return false;
	}

	*_dynamic_cast_ok = true;
	return self_cast->focusPreviousChild();
}

QObject* QQuickWidget_protectedbase_sender(bool* _dynamic_cast_ok, const void* self) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		*_dynamic_cast_ok = false;
		return nullptr;
	}

	*_dynamic_cast_ok = true;
	return self_cast->sender();
}

int QQuickWidget_protectedbase_senderSignalIndex(bool* _dynamic_cast_ok, const void* self) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		*_dynamic_cast_ok = false;
		return 0;
	}

	*_dynamic_cast_ok = true;
	return self_cast->senderSignalIndex();
}

int QQuickWidget_protectedbase_receivers(bool* _dynamic_cast_ok, const void* self, const char* signal) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		*_dynamic_cast_ok = false;
		return 0;
	}

	*_dynamic_cast_ok = true;
	return self_cast->receivers(signal);
}

bool QQuickWidget_protectedbase_isSignalConnected(bool* _dynamic_cast_ok, const void* self, QMetaMethod* signal) {
	MiqtVirtualQQuickWidget* self_cast = dynamic_cast<MiqtVirtualQQuickWidget*>( (QQuickWidget*)(self) );
	if (self_cast == nullptr) {
		*_dynamic_cast_ok = false;
		return false;
	}

	*_dynamic_cast_ok = true;
	return self_cast->isSignalConnected(*signal);
}

void QQuickWidget_delete(QQuickWidget* self) {
	delete self;
}

