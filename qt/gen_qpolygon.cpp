#include <QPoint>
#include <QPointF>
#include <QPolygon>
#include <QPolygonF>
#include <QRect>
#include <QRectF>
#include <QVariant>
#include <QVector>
#include <new>
#include <qpolygon.h>
#include "gen_qpolygon.h"

#ifdef __cplusplus
extern "C" {
#endif

#ifdef __cplusplus
} /* extern C */
#endif

QPolygon* QPolygon_new() {
	return new (std::nothrow) QPolygon();
}

QPolygon* QPolygon_new2(int size) {
	return new (std::nothrow) QPolygon(static_cast<int>(size));
}

QPolygon* QPolygon_new3(struct miqt_array /* of QPoint* */  v) {
	QVector<QPoint> v_QList;
	v_QList.reserve(v.len);
	QPoint** v_arr = static_cast<QPoint**>(v.data);
	for(size_t i = 0; i < v.len; ++i) {
		v_QList.push_back(*(v_arr[i]));
	}
	return new (std::nothrow) QPolygon(v_QList);
}

QPolygon* QPolygon_new4(QRect* r) {
	return new (std::nothrow) QPolygon(*r);
}

QPolygon* QPolygon_new5(int nPoints, const int* points) {
	return new (std::nothrow) QPolygon(static_cast<int>(nPoints), static_cast<const int*>(points));
}

QPolygon* QPolygon_new6(QPolygon* other) {
	return new (std::nothrow) QPolygon(*other);
}

QPolygon* QPolygon_new7(QRect* r, bool closed) {
	return new (std::nothrow) QPolygon(*r, closed);
}

void QPolygon_operatorAssign(QPolygon* self, QPolygon* other) {
	self->operator=(*other);
}

void QPolygon_swap(QPolygon* self, QPolygon* other) {
	self->swap(*other);
}

QVariant* QPolygon_ToQVariant(const QPolygon* self) {
	return new QVariant(self->operator QVariant());
}

void QPolygon_translate(QPolygon* self, int dx, int dy) {
	self->translate(static_cast<int>(dx), static_cast<int>(dy));
}

void QPolygon_translateWithOffset(QPolygon* self, QPoint* offset) {
	self->translate(*offset);
}

QPolygon* QPolygon_translated(const QPolygon* self, int dx, int dy) {
	return new QPolygon(self->translated(static_cast<int>(dx), static_cast<int>(dy)));
}

QPolygon* QPolygon_translatedWithOffset(const QPolygon* self, QPoint* offset) {
	return new QPolygon(self->translated(*offset));
}

QRect* QPolygon_boundingRect(const QPolygon* self) {
	return new QRect(self->boundingRect());
}

void QPolygon_point(const QPolygon* self, int i, int* x, int* y) {
	self->point(static_cast<int>(i), static_cast<int*>(x), static_cast<int*>(y));
}

QPoint* QPolygon_pointWithInt(const QPolygon* self, int i) {
	return new QPoint(self->point(static_cast<int>(i)));
}

void QPolygon_setPoint(QPolygon* self, int index, int x, int y) {
	self->setPoint(static_cast<int>(index), static_cast<int>(x), static_cast<int>(y));
}

void QPolygon_setPoint2(QPolygon* self, int index, QPoint* p) {
	self->setPoint(static_cast<int>(index), *p);
}

void QPolygon_setPoints(QPolygon* self, int nPoints, const int* points) {
	self->setPoints(static_cast<int>(nPoints), static_cast<const int*>(points));
}

void QPolygon_putPoints(QPolygon* self, int index, int nPoints, const int* points) {
	self->putPoints(static_cast<int>(index), static_cast<int>(nPoints), static_cast<const int*>(points));
}

void QPolygon_putPoints2(QPolygon* self, int index, int nPoints, QPolygon* from) {
	self->putPoints(static_cast<int>(index), static_cast<int>(nPoints), *from);
}

bool QPolygon_containsPoint(const QPolygon* self, QPoint* pt, int fillRule) {
	return self->containsPoint(*pt, static_cast<Qt::FillRule>(fillRule));
}

QPolygon* QPolygon_united(const QPolygon* self, QPolygon* r) {
	return new QPolygon(self->united(*r));
}

QPolygon* QPolygon_intersected(const QPolygon* self, QPolygon* r) {
	return new QPolygon(self->intersected(*r));
}

QPolygon* QPolygon_subtracted(const QPolygon* self, QPolygon* r) {
	return new QPolygon(self->subtracted(*r));
}

bool QPolygon_intersects(const QPolygon* self, QPolygon* r) {
	return self->intersects(*r);
}

void QPolygon_putPoints3(QPolygon* self, int index, int nPoints, QPolygon* from, int fromIndex) {
	self->putPoints(static_cast<int>(index), static_cast<int>(nPoints), *from, static_cast<int>(fromIndex));
}

void QPolygon_delete(QPolygon* self) {
	delete self;
}

QPolygonF* QPolygonF_new() {
	return new (std::nothrow) QPolygonF();
}

QPolygonF* QPolygonF_new2(int size) {
	return new (std::nothrow) QPolygonF(static_cast<int>(size));
}

QPolygonF* QPolygonF_new3(struct miqt_array /* of QPointF* */  v) {
	QVector<QPointF> v_QList;
	v_QList.reserve(v.len);
	QPointF** v_arr = static_cast<QPointF**>(v.data);
	for(size_t i = 0; i < v.len; ++i) {
		v_QList.push_back(*(v_arr[i]));
	}
	return new (std::nothrow) QPolygonF(v_QList);
}

QPolygonF* QPolygonF_new4(QRectF* r) {
	return new (std::nothrow) QPolygonF(*r);
}

QPolygonF* QPolygonF_new5(QPolygon* a) {
	return new (std::nothrow) QPolygonF(*a);
}

QPolygonF* QPolygonF_new6(QPolygonF* a) {
	return new (std::nothrow) QPolygonF(*a);
}

void QPolygonF_operatorAssign(QPolygonF* self, QPolygonF* other) {
	self->operator=(*other);
}

void QPolygonF_swap(QPolygonF* self, QPolygonF* other) {
	self->swap(*other);
}

QVariant* QPolygonF_ToQVariant(const QPolygonF* self) {
	return new QVariant(self->operator QVariant());
}

void QPolygonF_translate(QPolygonF* self, double dx, double dy) {
	self->translate(static_cast<qreal>(dx), static_cast<qreal>(dy));
}

void QPolygonF_translateWithOffset(QPolygonF* self, QPointF* offset) {
	self->translate(*offset);
}

QPolygonF* QPolygonF_translated(const QPolygonF* self, double dx, double dy) {
	return new QPolygonF(self->translated(static_cast<qreal>(dx), static_cast<qreal>(dy)));
}

QPolygonF* QPolygonF_translatedWithOffset(const QPolygonF* self, QPointF* offset) {
	return new QPolygonF(self->translated(*offset));
}

QPolygon* QPolygonF_toPolygon(const QPolygonF* self) {
	return new QPolygon(self->toPolygon());
}

bool QPolygonF_isClosed(const QPolygonF* self) {
	return self->isClosed();
}

QRectF* QPolygonF_boundingRect(const QPolygonF* self) {
	return new QRectF(self->boundingRect());
}

bool QPolygonF_containsPoint(const QPolygonF* self, QPointF* pt, int fillRule) {
	return self->containsPoint(*pt, static_cast<Qt::FillRule>(fillRule));
}

QPolygonF* QPolygonF_united(const QPolygonF* self, QPolygonF* r) {
	return new QPolygonF(self->united(*r));
}

QPolygonF* QPolygonF_intersected(const QPolygonF* self, QPolygonF* r) {
	return new QPolygonF(self->intersected(*r));
}

QPolygonF* QPolygonF_subtracted(const QPolygonF* self, QPolygonF* r) {
	return new QPolygonF(self->subtracted(*r));
}

bool QPolygonF_intersects(const QPolygonF* self, QPolygonF* r) {
	return self->intersects(*r);
}

void QPolygonF_delete(QPolygonF* self) {
	delete self;
}

