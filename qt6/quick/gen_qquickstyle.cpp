#include <QQuickStyle>
#include <QString>
#include <QByteArray>
#include <cstring>
#include <new>
#include <qquickstyle.h>
#include "gen_qquickstyle.h"

#ifdef __cplusplus
extern "C" {
#endif

#ifdef __cplusplus
} /* extern C */
#endif

struct miqt_string QQuickStyle_name() {
	QString _ret = QQuickStyle::name();
	// Convert QString from UTF-16 in C++ RAII memory to UTF-8 in manually-managed C memory
	QByteArray _b = _ret.toUtf8();
	struct miqt_string _ms;
	_ms.len = _b.length();
	_ms.data = static_cast<char*>(malloc(_ms.len));
	memcpy(_ms.data, _b.data(), _ms.len);
	return _ms;
}

void QQuickStyle_setStyle(struct miqt_string style) {
	QString style_QString = QString::fromUtf8(style.data, style.len);
	QQuickStyle::setStyle(style_QString);
}

void QQuickStyle_setFallbackStyle(struct miqt_string style) {
	QString style_QString = QString::fromUtf8(style.data, style.len);
	QQuickStyle::setFallbackStyle(style_QString);
}

void QQuickStyle_delete(QQuickStyle* self) {
	delete self;
}

