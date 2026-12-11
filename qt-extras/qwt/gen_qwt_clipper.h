#pragma once
#ifndef MIQT_QT_EXTRAS_QWT_GEN_QWT_CLIPPER_H
#define MIQT_QT_EXTRAS_QWT_GEN_QWT_CLIPPER_H

#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>

#pragma GCC diagnostic ignored "-Wdeprecated-declarations"

#include "../../libmiqt/libmiqt.h"

#ifdef __cplusplus
extern "C" {
#endif

#ifdef __cplusplus
class QPointF;
class QPolygon;
class QPolygonF;
class QRect;
class QRectF;
class QwtClipper;
class QwtInterval;
#else
typedef struct QPointF QPointF;
typedef struct QPolygon QPolygon;
typedef struct QPolygonF QPolygonF;
typedef struct QRect QRect;
typedef struct QRectF QRectF;
typedef struct QwtClipper QwtClipper;
typedef struct QwtInterval QwtInterval;
#endif

QPolygon* QwtClipper_clipPolygon(QRect* param1, QPolygon* param2);
QPolygon* QwtClipper_clipPolygon2(QRectF* param1, QPolygon* param2);
QPolygonF* QwtClipper_clipPolygonF(QRectF* param1, QPolygonF* param2);
struct miqt_array /* of QwtInterval* */  QwtClipper_clipCircle(QRectF* param1, QPointF* param2, double radius);
QPolygon* QwtClipper_clipPolygon3(QRect* param1, QPolygon* param2, bool closePolygon);
QPolygon* QwtClipper_clipPolygon4(QRectF* param1, QPolygon* param2, bool closePolygon);
QPolygonF* QwtClipper_clipPolygonF2(QRectF* param1, QPolygonF* param2, bool closePolygon);

void QwtClipper_delete(QwtClipper* self);

#ifdef __cplusplus
} /* extern C */
#endif

#endif
