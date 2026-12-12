#include <QPolygonF>
#include <new>
#include <qwt_curve_fitter.h>
#include "gen_qwt_curve_fitter.h"

#ifdef __cplusplus
extern "C" {
#endif

QPolygonF* miqt_exec_callback_QwtSplineCurveFitter_fitCurve(const QwtSplineCurveFitter*, intptr_t, QPolygonF*);
QPolygonF* miqt_exec_callback_QwtWeedingCurveFitter_fitCurve(const QwtWeedingCurveFitter*, intptr_t, QPolygonF*);
#ifdef __cplusplus
} /* extern C */
#endif

QPolygonF* QwtCurveFitter_fitCurve(const QwtCurveFitter* self, QPolygonF* polygon) {
	return new QPolygonF(self->fitCurve(*polygon));
}

void QwtCurveFitter_delete(QwtCurveFitter* self) {
	delete self;
}

class MiqtVirtualQwtSplineCurveFitter final : public QwtSplineCurveFitter {
public:

	MiqtVirtualQwtSplineCurveFitter(): QwtSplineCurveFitter() {}

	virtual ~MiqtVirtualQwtSplineCurveFitter() override = default;

	// cgo.Handle value for overwritten implementation
	intptr_t handle__fitCurve = 0;

	// Subclass to allow providing a Go implementation
	virtual QPolygonF fitCurve(const QPolygonF& param1) const override {
		if (handle__fitCurve == 0) {
			return QwtSplineCurveFitter::fitCurve(param1);
		}

		const QPolygonF& param1_ret = param1;
		// Cast returned reference into pointer
		QPolygonF* sigval1 = const_cast<QPolygonF*>(&param1_ret);
		QPolygonF* callback_return_value = miqt_exec_callback_QwtSplineCurveFitter_fitCurve(this, handle__fitCurve, sigval1);
		QPolygonF callback_return_value_ret = *callback_return_value;
		delete callback_return_value;
		return callback_return_value_ret;
	}

	friend QPolygonF* QwtSplineCurveFitter_virtualbase_fitCurve(const void* self, QPolygonF* param1);

};

QwtSplineCurveFitter* QwtSplineCurveFitter_new() {
	return new (std::nothrow) MiqtVirtualQwtSplineCurveFitter();
}

void QwtSplineCurveFitter_virtbase(QwtSplineCurveFitter* src, QwtCurveFitter** outptr_QwtCurveFitter) {
	*outptr_QwtCurveFitter = static_cast<QwtCurveFitter*>(src);
}

void QwtSplineCurveFitter_setFitMode(QwtSplineCurveFitter* self, int fitMode) {
	self->setFitMode(static_cast<QwtSplineCurveFitter::FitMode>(fitMode));
}

int QwtSplineCurveFitter_fitMode(const QwtSplineCurveFitter* self) {
	QwtSplineCurveFitter::FitMode _ret = self->fitMode();
	return static_cast<int>(_ret);
}

void QwtSplineCurveFitter_setSpline(QwtSplineCurveFitter* self, QwtSpline* spline) {
	self->setSpline(*spline);
}

QwtSpline* QwtSplineCurveFitter_spline(const QwtSplineCurveFitter* self) {
	const QwtSpline& _ret = self->spline();
	// Cast returned reference into pointer
	return const_cast<QwtSpline*>(&_ret);
}

QwtSpline* QwtSplineCurveFitter_spline2(QwtSplineCurveFitter* self) {
	QwtSpline& _ret = self->spline();
	// Cast returned reference into pointer
	return &_ret;
}

void QwtSplineCurveFitter_setSplineSize(QwtSplineCurveFitter* self, int splineSize) {
	self->setSplineSize(static_cast<int>(splineSize));
}

int QwtSplineCurveFitter_splineSize(const QwtSplineCurveFitter* self) {
	return self->splineSize();
}

QPolygonF* QwtSplineCurveFitter_fitCurve(const QwtSplineCurveFitter* self, QPolygonF* param1) {
	return new QPolygonF(self->fitCurve(*param1));
}

bool QwtSplineCurveFitter_override_virtual_fitCurve(void* self, intptr_t slot) {
	MiqtVirtualQwtSplineCurveFitter* self_cast = dynamic_cast<MiqtVirtualQwtSplineCurveFitter*>( (QwtSplineCurveFitter*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__fitCurve = slot;
	return true;
}

QPolygonF* QwtSplineCurveFitter_virtualbase_fitCurve(const void* self, QPolygonF* param1) {
	return new QPolygonF(static_cast<const MiqtVirtualQwtSplineCurveFitter*>(self)->QwtSplineCurveFitter::fitCurve(*param1));
}

QPolygonF* QwtSplineCurveFitter_virtualreturncopy_QPolygonF(QPolygonF* src) {
	return new QPolygonF(*src);
}

void QwtSplineCurveFitter_delete(QwtSplineCurveFitter* self) {
	delete self;
}

class MiqtVirtualQwtWeedingCurveFitter final : public QwtWeedingCurveFitter {
public:

	MiqtVirtualQwtWeedingCurveFitter(): QwtWeedingCurveFitter() {}
	MiqtVirtualQwtWeedingCurveFitter(double tolerance): QwtWeedingCurveFitter(tolerance) {}

	virtual ~MiqtVirtualQwtWeedingCurveFitter() override = default;

	// cgo.Handle value for overwritten implementation
	intptr_t handle__fitCurve = 0;

	// Subclass to allow providing a Go implementation
	virtual QPolygonF fitCurve(const QPolygonF& param1) const override {
		if (handle__fitCurve == 0) {
			return QwtWeedingCurveFitter::fitCurve(param1);
		}

		const QPolygonF& param1_ret = param1;
		// Cast returned reference into pointer
		QPolygonF* sigval1 = const_cast<QPolygonF*>(&param1_ret);
		QPolygonF* callback_return_value = miqt_exec_callback_QwtWeedingCurveFitter_fitCurve(this, handle__fitCurve, sigval1);
		QPolygonF callback_return_value_ret = *callback_return_value;
		delete callback_return_value;
		return callback_return_value_ret;
	}

	friend QPolygonF* QwtWeedingCurveFitter_virtualbase_fitCurve(const void* self, QPolygonF* param1);

};

QwtWeedingCurveFitter* QwtWeedingCurveFitter_new() {
	return new (std::nothrow) MiqtVirtualQwtWeedingCurveFitter();
}

QwtWeedingCurveFitter* QwtWeedingCurveFitter_new2(double tolerance) {
	return new (std::nothrow) MiqtVirtualQwtWeedingCurveFitter(static_cast<double>(tolerance));
}

void QwtWeedingCurveFitter_virtbase(QwtWeedingCurveFitter* src, QwtCurveFitter** outptr_QwtCurveFitter) {
	*outptr_QwtCurveFitter = static_cast<QwtCurveFitter*>(src);
}

void QwtWeedingCurveFitter_setTolerance(QwtWeedingCurveFitter* self, double tolerance) {
	self->setTolerance(static_cast<double>(tolerance));
}

double QwtWeedingCurveFitter_tolerance(const QwtWeedingCurveFitter* self) {
	return self->tolerance();
}

void QwtWeedingCurveFitter_setChunkSize(QwtWeedingCurveFitter* self, unsigned int chunkSize) {
	self->setChunkSize(static_cast<uint>(chunkSize));
}

unsigned int QwtWeedingCurveFitter_chunkSize(const QwtWeedingCurveFitter* self) {
	uint _ret = self->chunkSize();
	return static_cast<unsigned int>(_ret);
}

QPolygonF* QwtWeedingCurveFitter_fitCurve(const QwtWeedingCurveFitter* self, QPolygonF* param1) {
	return new QPolygonF(self->fitCurve(*param1));
}

bool QwtWeedingCurveFitter_override_virtual_fitCurve(void* self, intptr_t slot) {
	MiqtVirtualQwtWeedingCurveFitter* self_cast = dynamic_cast<MiqtVirtualQwtWeedingCurveFitter*>( (QwtWeedingCurveFitter*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__fitCurve = slot;
	return true;
}

QPolygonF* QwtWeedingCurveFitter_virtualbase_fitCurve(const void* self, QPolygonF* param1) {
	return new QPolygonF(static_cast<const MiqtVirtualQwtWeedingCurveFitter*>(self)->QwtWeedingCurveFitter::fitCurve(*param1));
}

QPolygonF* QwtWeedingCurveFitter_virtualreturncopy_QPolygonF(QPolygonF* src) {
	return new QPolygonF(*src);
}

void QwtWeedingCurveFitter_delete(QwtWeedingCurveFitter* self) {
	delete self;
}

