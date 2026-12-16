#pragma once
#ifndef MIQT_QT6_QUICK_GEN_QQUICKWIDGET_H
#define MIQT_QT6_QUICK_GEN_QQUICKWIDGET_H

#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>

#pragma GCC diagnostic ignored "-Wdeprecated-declarations"

#include "../../libmiqt/libmiqt.h"

#ifdef __cplusplus
extern "C" {
#endif

#ifdef __cplusplus
class QActionEvent;
class QChildEvent;
class QCloseEvent;
class QColor;
class QContextMenuEvent;
class QDragEnterEvent;
class QDragLeaveEvent;
class QDragMoveEvent;
class QDropEvent;
class QEnterEvent;
class QEvent;
class QFocusEvent;
class QHideEvent;
class QImage;
class QInputMethodEvent;
class QKeyEvent;
class QMetaMethod;
class QMetaObject;
class QMouseEvent;
class QMoveEvent;
class QObject;
class QPaintDevice;
class QPaintEngine;
class QPaintEvent;
class QPainter;
class QPoint;
class QQmlComponent;
class QQmlContext;
class QQmlEngine;
class QQmlError;
class QQuickItem;
class QQuickWidget;
class QQuickWindow;
class QResizeEvent;
class QShowEvent;
class QSize;
class QSurfaceFormat;
class QTabletEvent;
class QTimerEvent;
class QUrl;
class QVariant;
class QWheelEvent;
class QWidget;
#else
typedef struct QActionEvent QActionEvent;
typedef struct QChildEvent QChildEvent;
typedef struct QCloseEvent QCloseEvent;
typedef struct QColor QColor;
typedef struct QContextMenuEvent QContextMenuEvent;
typedef struct QDragEnterEvent QDragEnterEvent;
typedef struct QDragLeaveEvent QDragLeaveEvent;
typedef struct QDragMoveEvent QDragMoveEvent;
typedef struct QDropEvent QDropEvent;
typedef struct QEnterEvent QEnterEvent;
typedef struct QEvent QEvent;
typedef struct QFocusEvent QFocusEvent;
typedef struct QHideEvent QHideEvent;
typedef struct QImage QImage;
typedef struct QInputMethodEvent QInputMethodEvent;
typedef struct QKeyEvent QKeyEvent;
typedef struct QMetaMethod QMetaMethod;
typedef struct QMetaObject QMetaObject;
typedef struct QMouseEvent QMouseEvent;
typedef struct QMoveEvent QMoveEvent;
typedef struct QObject QObject;
typedef struct QPaintDevice QPaintDevice;
typedef struct QPaintEngine QPaintEngine;
typedef struct QPaintEvent QPaintEvent;
typedef struct QPainter QPainter;
typedef struct QPoint QPoint;
typedef struct QQmlComponent QQmlComponent;
typedef struct QQmlContext QQmlContext;
typedef struct QQmlEngine QQmlEngine;
typedef struct QQmlError QQmlError;
typedef struct QQuickItem QQuickItem;
typedef struct QQuickWidget QQuickWidget;
typedef struct QQuickWindow QQuickWindow;
typedef struct QResizeEvent QResizeEvent;
typedef struct QShowEvent QShowEvent;
typedef struct QSize QSize;
typedef struct QSurfaceFormat QSurfaceFormat;
typedef struct QTabletEvent QTabletEvent;
typedef struct QTimerEvent QTimerEvent;
typedef struct QUrl QUrl;
typedef struct QVariant QVariant;
typedef struct QWheelEvent QWheelEvent;
typedef struct QWidget QWidget;
#endif

QQuickWidget* QQuickWidget_new(QWidget* parent);
QQuickWidget* QQuickWidget_new2();
QQuickWidget* QQuickWidget_new3(QQmlEngine* engine, QWidget* parent);
QQuickWidget* QQuickWidget_new4(QUrl* source);
QQuickWidget* QQuickWidget_new5(QUrl* source, QWidget* parent);
void QQuickWidget_virtbase(QQuickWidget* src, QWidget** outptr_QWidget);
QMetaObject* QQuickWidget_metaObject(const QQuickWidget* self);
void* QQuickWidget_metacast(QQuickWidget* self, const char* param1);
struct miqt_string QQuickWidget_tr(const char* s);
QUrl* QQuickWidget_source(const QQuickWidget* self);
QQmlEngine* QQuickWidget_engine(const QQuickWidget* self);
QQmlContext* QQuickWidget_rootContext(const QQuickWidget* self);
QQuickItem* QQuickWidget_rootObject(const QQuickWidget* self);
int QQuickWidget_resizeMode(const QQuickWidget* self);
void QQuickWidget_setResizeMode(QQuickWidget* self, int resizeMode);
int QQuickWidget_status(const QQuickWidget* self);
struct miqt_array /* of QQmlError* */  QQuickWidget_errors(const QQuickWidget* self);
QSize* QQuickWidget_sizeHint(const QQuickWidget* self);
QSize* QQuickWidget_initialSize(const QQuickWidget* self);
void QQuickWidget_setFormat(QQuickWidget* self, QSurfaceFormat* format);
QSurfaceFormat* QQuickWidget_format(const QQuickWidget* self);
QImage* QQuickWidget_grabFramebuffer(const QQuickWidget* self);
void QQuickWidget_setClearColor(QQuickWidget* self, QColor* color);
QQuickWindow* QQuickWidget_quickWindow(const QQuickWidget* self);
void QQuickWidget_setSource(QQuickWidget* self, QUrl* source);
void QQuickWidget_setContent(QQuickWidget* self, QUrl* url, QQmlComponent* component, QObject* item);
void QQuickWidget_statusChanged(QQuickWidget* self, int param1);
void QQuickWidget_connect_statusChanged(QQuickWidget* self, intptr_t slot);
void QQuickWidget_sceneGraphError(QQuickWidget* self, int error, struct miqt_string message);
void QQuickWidget_connect_sceneGraphError(QQuickWidget* self, intptr_t slot);
void QQuickWidget_resizeEvent(QQuickWidget* self, QResizeEvent* param1);
void QQuickWidget_timerEvent(QQuickWidget* self, QTimerEvent* param1);
void QQuickWidget_keyPressEvent(QQuickWidget* self, QKeyEvent* param1);
void QQuickWidget_keyReleaseEvent(QQuickWidget* self, QKeyEvent* param1);
void QQuickWidget_mousePressEvent(QQuickWidget* self, QMouseEvent* param1);
void QQuickWidget_mouseReleaseEvent(QQuickWidget* self, QMouseEvent* param1);
void QQuickWidget_mouseMoveEvent(QQuickWidget* self, QMouseEvent* param1);
void QQuickWidget_mouseDoubleClickEvent(QQuickWidget* self, QMouseEvent* param1);
void QQuickWidget_showEvent(QQuickWidget* self, QShowEvent* param1);
void QQuickWidget_hideEvent(QQuickWidget* self, QHideEvent* param1);
void QQuickWidget_focusInEvent(QQuickWidget* self, QFocusEvent* event);
void QQuickWidget_focusOutEvent(QQuickWidget* self, QFocusEvent* event);
void QQuickWidget_wheelEvent(QQuickWidget* self, QWheelEvent* param1);
void QQuickWidget_dragEnterEvent(QQuickWidget* self, QDragEnterEvent* param1);
void QQuickWidget_dragMoveEvent(QQuickWidget* self, QDragMoveEvent* param1);
void QQuickWidget_dragLeaveEvent(QQuickWidget* self, QDragLeaveEvent* param1);
void QQuickWidget_dropEvent(QQuickWidget* self, QDropEvent* param1);
bool QQuickWidget_event(QQuickWidget* self, QEvent* param1);
void QQuickWidget_paintEvent(QQuickWidget* self, QPaintEvent* event);
bool QQuickWidget_focusNextPrevChild(QQuickWidget* self, bool next);
struct miqt_string QQuickWidget_tr2(const char* s, const char* c);
struct miqt_string QQuickWidget_tr3(const char* s, const char* c, int n);

bool QQuickWidget_override_virtual_sizeHint(void* self, intptr_t slot);
QSize* QQuickWidget_virtualbase_sizeHint(const void* self);
bool QQuickWidget_override_virtual_resizeEvent(void* self, intptr_t slot);
void QQuickWidget_virtualbase_resizeEvent(void* self, QResizeEvent* param1);
bool QQuickWidget_override_virtual_timerEvent(void* self, intptr_t slot);
void QQuickWidget_virtualbase_timerEvent(void* self, QTimerEvent* param1);
bool QQuickWidget_override_virtual_keyPressEvent(void* self, intptr_t slot);
void QQuickWidget_virtualbase_keyPressEvent(void* self, QKeyEvent* param1);
bool QQuickWidget_override_virtual_keyReleaseEvent(void* self, intptr_t slot);
void QQuickWidget_virtualbase_keyReleaseEvent(void* self, QKeyEvent* param1);
bool QQuickWidget_override_virtual_mousePressEvent(void* self, intptr_t slot);
void QQuickWidget_virtualbase_mousePressEvent(void* self, QMouseEvent* param1);
bool QQuickWidget_override_virtual_mouseReleaseEvent(void* self, intptr_t slot);
void QQuickWidget_virtualbase_mouseReleaseEvent(void* self, QMouseEvent* param1);
bool QQuickWidget_override_virtual_mouseMoveEvent(void* self, intptr_t slot);
void QQuickWidget_virtualbase_mouseMoveEvent(void* self, QMouseEvent* param1);
bool QQuickWidget_override_virtual_mouseDoubleClickEvent(void* self, intptr_t slot);
void QQuickWidget_virtualbase_mouseDoubleClickEvent(void* self, QMouseEvent* param1);
bool QQuickWidget_override_virtual_showEvent(void* self, intptr_t slot);
void QQuickWidget_virtualbase_showEvent(void* self, QShowEvent* param1);
bool QQuickWidget_override_virtual_hideEvent(void* self, intptr_t slot);
void QQuickWidget_virtualbase_hideEvent(void* self, QHideEvent* param1);
bool QQuickWidget_override_virtual_focusInEvent(void* self, intptr_t slot);
void QQuickWidget_virtualbase_focusInEvent(void* self, QFocusEvent* event);
bool QQuickWidget_override_virtual_focusOutEvent(void* self, intptr_t slot);
void QQuickWidget_virtualbase_focusOutEvent(void* self, QFocusEvent* event);
bool QQuickWidget_override_virtual_wheelEvent(void* self, intptr_t slot);
void QQuickWidget_virtualbase_wheelEvent(void* self, QWheelEvent* param1);
bool QQuickWidget_override_virtual_dragEnterEvent(void* self, intptr_t slot);
void QQuickWidget_virtualbase_dragEnterEvent(void* self, QDragEnterEvent* param1);
bool QQuickWidget_override_virtual_dragMoveEvent(void* self, intptr_t slot);
void QQuickWidget_virtualbase_dragMoveEvent(void* self, QDragMoveEvent* param1);
bool QQuickWidget_override_virtual_dragLeaveEvent(void* self, intptr_t slot);
void QQuickWidget_virtualbase_dragLeaveEvent(void* self, QDragLeaveEvent* param1);
bool QQuickWidget_override_virtual_dropEvent(void* self, intptr_t slot);
void QQuickWidget_virtualbase_dropEvent(void* self, QDropEvent* param1);
bool QQuickWidget_override_virtual_event(void* self, intptr_t slot);
bool QQuickWidget_virtualbase_event(void* self, QEvent* param1);
bool QQuickWidget_override_virtual_paintEvent(void* self, intptr_t slot);
void QQuickWidget_virtualbase_paintEvent(void* self, QPaintEvent* event);
bool QQuickWidget_override_virtual_focusNextPrevChild(void* self, intptr_t slot);
bool QQuickWidget_virtualbase_focusNextPrevChild(void* self, bool next);
bool QQuickWidget_override_virtual_devType(void* self, intptr_t slot);
int QQuickWidget_virtualbase_devType(const void* self);
bool QQuickWidget_override_virtual_setVisible(void* self, intptr_t slot);
void QQuickWidget_virtualbase_setVisible(void* self, bool visible);
bool QQuickWidget_override_virtual_minimumSizeHint(void* self, intptr_t slot);
QSize* QQuickWidget_virtualbase_minimumSizeHint(const void* self);
bool QQuickWidget_override_virtual_heightForWidth(void* self, intptr_t slot);
int QQuickWidget_virtualbase_heightForWidth(const void* self, int param1);
bool QQuickWidget_override_virtual_hasHeightForWidth(void* self, intptr_t slot);
bool QQuickWidget_virtualbase_hasHeightForWidth(const void* self);
bool QQuickWidget_override_virtual_paintEngine(void* self, intptr_t slot);
QPaintEngine* QQuickWidget_virtualbase_paintEngine(const void* self);
bool QQuickWidget_override_virtual_enterEvent(void* self, intptr_t slot);
void QQuickWidget_virtualbase_enterEvent(void* self, QEnterEvent* event);
bool QQuickWidget_override_virtual_leaveEvent(void* self, intptr_t slot);
void QQuickWidget_virtualbase_leaveEvent(void* self, QEvent* event);
bool QQuickWidget_override_virtual_moveEvent(void* self, intptr_t slot);
void QQuickWidget_virtualbase_moveEvent(void* self, QMoveEvent* event);
bool QQuickWidget_override_virtual_closeEvent(void* self, intptr_t slot);
void QQuickWidget_virtualbase_closeEvent(void* self, QCloseEvent* event);
bool QQuickWidget_override_virtual_contextMenuEvent(void* self, intptr_t slot);
void QQuickWidget_virtualbase_contextMenuEvent(void* self, QContextMenuEvent* event);
bool QQuickWidget_override_virtual_tabletEvent(void* self, intptr_t slot);
void QQuickWidget_virtualbase_tabletEvent(void* self, QTabletEvent* event);
bool QQuickWidget_override_virtual_actionEvent(void* self, intptr_t slot);
void QQuickWidget_virtualbase_actionEvent(void* self, QActionEvent* event);
bool QQuickWidget_override_virtual_nativeEvent(void* self, intptr_t slot);
bool QQuickWidget_virtualbase_nativeEvent(void* self, struct miqt_string eventType, void* message, intptr_t* result);
bool QQuickWidget_override_virtual_changeEvent(void* self, intptr_t slot);
void QQuickWidget_virtualbase_changeEvent(void* self, QEvent* param1);
bool QQuickWidget_override_virtual_metric(void* self, intptr_t slot);
int QQuickWidget_virtualbase_metric(const void* self, int param1);
bool QQuickWidget_override_virtual_initPainter(void* self, intptr_t slot);
void QQuickWidget_virtualbase_initPainter(const void* self, QPainter* painter);
bool QQuickWidget_override_virtual_redirected(void* self, intptr_t slot);
QPaintDevice* QQuickWidget_virtualbase_redirected(const void* self, QPoint* offset);
bool QQuickWidget_override_virtual_sharedPainter(void* self, intptr_t slot);
QPainter* QQuickWidget_virtualbase_sharedPainter(const void* self);
bool QQuickWidget_override_virtual_inputMethodEvent(void* self, intptr_t slot);
void QQuickWidget_virtualbase_inputMethodEvent(void* self, QInputMethodEvent* param1);
bool QQuickWidget_override_virtual_inputMethodQuery(void* self, intptr_t slot);
QVariant* QQuickWidget_virtualbase_inputMethodQuery(const void* self, int param1);
bool QQuickWidget_override_virtual_eventFilter(void* self, intptr_t slot);
bool QQuickWidget_virtualbase_eventFilter(void* self, QObject* watched, QEvent* event);
bool QQuickWidget_override_virtual_childEvent(void* self, intptr_t slot);
void QQuickWidget_virtualbase_childEvent(void* self, QChildEvent* event);
bool QQuickWidget_override_virtual_customEvent(void* self, intptr_t slot);
void QQuickWidget_virtualbase_customEvent(void* self, QEvent* event);
bool QQuickWidget_override_virtual_connectNotify(void* self, intptr_t slot);
void QQuickWidget_virtualbase_connectNotify(void* self, QMetaMethod* signal);
bool QQuickWidget_override_virtual_disconnectNotify(void* self, intptr_t slot);
void QQuickWidget_virtualbase_disconnectNotify(void* self, QMetaMethod* signal);
QSize* QQuickWidget_virtualreturncopy_QSize(QSize* src);
QVariant* QQuickWidget_virtualreturncopy_QVariant(QVariant* src);

void QQuickWidget_protectedbase_updateMicroFocus(bool* _dynamic_cast_ok, void* self);
void QQuickWidget_protectedbase_create(bool* _dynamic_cast_ok, void* self);
void QQuickWidget_protectedbase_destroy(bool* _dynamic_cast_ok, void* self);
bool QQuickWidget_protectedbase_focusNextChild(bool* _dynamic_cast_ok, void* self);
bool QQuickWidget_protectedbase_focusPreviousChild(bool* _dynamic_cast_ok, void* self);
QObject* QQuickWidget_protectedbase_sender(bool* _dynamic_cast_ok, const void* self);
int QQuickWidget_protectedbase_senderSignalIndex(bool* _dynamic_cast_ok, const void* self);
int QQuickWidget_protectedbase_receivers(bool* _dynamic_cast_ok, const void* self, const char* signal);
bool QQuickWidget_protectedbase_isSignalConnected(bool* _dynamic_cast_ok, const void* self, QMetaMethod* signal);

void QQuickWidget_delete(QQuickWidget* self);

#ifdef __cplusplus
} /* extern C */
#endif

#endif
