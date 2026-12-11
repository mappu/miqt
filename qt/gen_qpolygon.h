#pragma once
#ifndef MIQT_QT_GEN_QPOLYGON_H
#define MIQT_QT_GEN_QPOLYGON_H

#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>

#pragma GCC diagnostic ignored "-Wdeprecated-declarations"

#include "../libmiqt/libmiqt.h"

#ifdef __cplusplus
extern "C" {
#endif

#ifdef __cplusplus
class QPoint;
class QPointF;
class QPolygon;
class QPolygonF;
class QRect;
class QRectF;
class QVariant;
#else
typedef struct QPoint QPoint;
typedef struct QPointF QPointF;
typedef struct QPolygon QPolygon;
typedef struct QPolygonF QPolygonF;
typedef struct QRect QRect;
typedef struct QRectF QRectF;
typedef struct QVariant QVariant;
#endif

QPolygon* QPolygon_new();
QPolygon* QPolygon_new2(int size);
QPolygon* QPolygon_new3(struct miqt_array /* of QPoint* */  v);
QPolygon* QPolygon_new4(QRect* r);
QPolygon* QPolygon_new5(int nPoints, const int* points);
QPolygon* QPolygon_new6(QPolygon* other);
QPolygon* QPolygon_new7(QRect* r, bool closed);
void QPolygon_operatorAssign(QPolygon* self, QPolygon* other);
void QPolygon_swap(QPolygon* self, QPolygon* other);
QVariant* QPolygon_ToQVariant(const QPolygon* self);
void QPolygon_translate(QPolygon* self, int dx, int dy);
void QPolygon_translateWithOffset(QPolygon* self, QPoint* offset);
QPolygon* QPolygon_translated(const QPolygon* self, int dx, int dy);
QPolygon* QPolygon_translatedWithOffset(const QPolygon* self, QPoint* offset);
QRect* QPolygon_boundingRect(const QPolygon* self);
void QPolygon_point(const QPolygon* self, int i, int* x, int* y);
QPoint* QPolygon_pointWithInt(const QPolygon* self, int i);
void QPolygon_setPoint(QPolygon* self, int index, int x, int y);
void QPolygon_setPoint2(QPolygon* self, int index, QPoint* p);
void QPolygon_setPoints(QPolygon* self, int nPoints, const int* points);
void QPolygon_putPoints(QPolygon* self, int index, int nPoints, const int* points);
void QPolygon_putPoints2(QPolygon* self, int index, int nPoints, QPolygon* from);
bool QPolygon_containsPoint(const QPolygon* self, QPoint* pt, int fillRule);
QPolygon* QPolygon_united(const QPolygon* self, QPolygon* r);
QPolygon* QPolygon_intersected(const QPolygon* self, QPolygon* r);
QPolygon* QPolygon_subtracted(const QPolygon* self, QPolygon* r);
bool QPolygon_intersects(const QPolygon* self, QPolygon* r);
void QPolygon_putPoints3(QPolygon* self, int index, int nPoints, QPolygon* from, int fromIndex);

void QPolygon_delete(QPolygon* self);

QPolygonF* QPolygonF_new();
QPolygonF* QPolygonF_new2(int size);
QPolygonF* QPolygonF_new3(struct miqt_array /* of QPointF* */  v);
QPolygonF* QPolygonF_new4(QRectF* r);
QPolygonF* QPolygonF_new5(QPolygon* a);
QPolygonF* QPolygonF_new6(QPolygonF* a);
void QPolygonF_operatorAssign(QPolygonF* self, QPolygonF* other);
void QPolygonF_swap(QPolygonF* self, QPolygonF* other);
QVariant* QPolygonF_ToQVariant(const QPolygonF* self);
void QPolygonF_translate(QPolygonF* self, double dx, double dy);
void QPolygonF_translateWithOffset(QPolygonF* self, QPointF* offset);
QPolygonF* QPolygonF_translated(const QPolygonF* self, double dx, double dy);
QPolygonF* QPolygonF_translatedWithOffset(const QPolygonF* self, QPointF* offset);
QPolygon* QPolygonF_toPolygon(const QPolygonF* self);
bool QPolygonF_isClosed(const QPolygonF* self);
QRectF* QPolygonF_boundingRect(const QPolygonF* self);
bool QPolygonF_containsPoint(const QPolygonF* self, QPointF* pt, int fillRule);
QPolygonF* QPolygonF_united(const QPolygonF* self, QPolygonF* r);
QPolygonF* QPolygonF_intersected(const QPolygonF* self, QPolygonF* r);
QPolygonF* QPolygonF_subtracted(const QPolygonF* self, QPolygonF* r);
bool QPolygonF_intersects(const QPolygonF* self, QPolygonF* r);

void QPolygonF_delete(QPolygonF* self);

#ifdef __cplusplus
} /* extern C */
#endif

#endif
