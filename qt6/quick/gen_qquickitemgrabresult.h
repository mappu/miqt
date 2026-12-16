#pragma once
#ifndef MIQT_QT6_QUICK_GEN_QQUICKITEMGRABRESULT_H
#define MIQT_QT6_QUICK_GEN_QQUICKITEMGRABRESULT_H

#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>

#pragma GCC diagnostic ignored "-Wdeprecated-declarations"

#include "../../libmiqt/libmiqt.h"

#ifdef __cplusplus
extern "C" {
#endif

#ifdef __cplusplus
class QEvent;
class QImage;
class QMetaMethod;
class QMetaObject;
class QObject;
class QQuickItemGrabResult;
class QUrl;
#else
typedef struct QEvent QEvent;
typedef struct QImage QImage;
typedef struct QMetaMethod QMetaMethod;
typedef struct QMetaObject QMetaObject;
typedef struct QObject QObject;
typedef struct QQuickItemGrabResult QQuickItemGrabResult;
typedef struct QUrl QUrl;
#endif

void QQuickItemGrabResult_virtbase(QQuickItemGrabResult* src, QObject** outptr_QObject);
QMetaObject* QQuickItemGrabResult_metaObject(const QQuickItemGrabResult* self);
void* QQuickItemGrabResult_metacast(QQuickItemGrabResult* self, const char* param1);
struct miqt_string QQuickItemGrabResult_tr(const char* s);
QImage* QQuickItemGrabResult_image(const QQuickItemGrabResult* self);
QUrl* QQuickItemGrabResult_url(const QQuickItemGrabResult* self);
bool QQuickItemGrabResult_saveToFile(const QQuickItemGrabResult* self, struct miqt_string fileName);
bool QQuickItemGrabResult_saveToFileWithFileName(const QQuickItemGrabResult* self, QUrl* fileName);
bool QQuickItemGrabResult_event(QQuickItemGrabResult* self, QEvent* param1);
void QQuickItemGrabResult_ready(QQuickItemGrabResult* self);
void QQuickItemGrabResult_connect_ready(QQuickItemGrabResult* self, intptr_t slot);
struct miqt_string QQuickItemGrabResult_tr2(const char* s, const char* c);
struct miqt_string QQuickItemGrabResult_tr3(const char* s, const char* c, int n);

void QQuickItemGrabResult_delete(QQuickItemGrabResult* self);

#ifdef __cplusplus
} /* extern C */
#endif

#endif
