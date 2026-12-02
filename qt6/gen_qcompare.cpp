#include <QPartialOrdering>
#include <new>
#include <qcompare.h>
#include "gen_qcompare.h"

#ifdef __cplusplus
extern "C" {
#endif

#ifdef __cplusplus
} /* extern C */
#endif

QPartialOrdering* QPartialOrdering_new(QPartialOrdering* param1) {
	return new (std::nothrow) QPartialOrdering(*param1);
}

void QPartialOrdering_delete(QPartialOrdering* self) {
	delete self;
}

