#include <QPointF>
#include <QPolygon>
#include <QPolygonF>
#include <QRect>
#include <QRectF>
#include <QVector>
#include <new>
#include <qwt_clipper.h>
#include "gen_qwt_clipper.h"

#ifdef __cplusplus
extern "C" {
#endif

#ifdef __cplusplus
} /* extern C */
#endif

QPolygon* QwtClipper_clipPolygon(QRect* param1, QPolygon* param2) {
	return new QPolygon(QwtClipper::clipPolygon(*param1, *param2));
}

QPolygon* QwtClipper_clipPolygon2(QRectF* param1, QPolygon* param2) {
	return new QPolygon(QwtClipper::clipPolygon(*param1, *param2));
}

QPolygonF* QwtClipper_clipPolygonF(QRectF* param1, QPolygonF* param2) {
	return new QPolygonF(QwtClipper::clipPolygonF(*param1, *param2));
}

struct miqt_array /* of QwtInterval* */  QwtClipper_clipCircle(QRectF* param1, QPointF* param2, double radius) {
	QVector<QwtInterval> _ret = QwtClipper::clipCircle(*param1, *param2, static_cast<double>(radius));
	// Convert QList<> from C++ memory to manually-managed C memory
	QwtInterval** _arr = static_cast<QwtInterval**>(malloc(sizeof(QwtInterval*) * _ret.length()));
	for (size_t i = 0, e = _ret.length(); i < e; ++i) {
		_arr[i] = new QwtInterval(_ret[i]);
	}
	struct miqt_array _out;
	_out.len = _ret.length();
	_out.data = static_cast<void*>(_arr);
	return _out;
}

QPolygon* QwtClipper_clipPolygon3(QRect* param1, QPolygon* param2, bool closePolygon) {
	return new QPolygon(QwtClipper::clipPolygon(*param1, *param2, closePolygon));
}

QPolygon* QwtClipper_clipPolygon4(QRectF* param1, QPolygon* param2, bool closePolygon) {
	return new QPolygon(QwtClipper::clipPolygon(*param1, *param2, closePolygon));
}

QPolygonF* QwtClipper_clipPolygonF2(QRectF* param1, QPolygonF* param2, bool closePolygon) {
	return new QPolygonF(QwtClipper::clipPolygonF(*param1, *param2, closePolygon));
}

void QwtClipper_delete(QwtClipper* self) {
	delete self;
}

