#include <QStringTokenizerBaseBase>
#include <new>
#include <qstringtokenizer.h>
#include "gen_qstringtokenizer.h"

#ifdef __cplusplus
extern "C" {
#endif

#ifdef __cplusplus
} /* extern C */
#endif

QStringTokenizerBaseBase* QStringTokenizerBaseBase_new(QStringTokenizerBaseBase* param1) {
	return new (std::nothrow) QStringTokenizerBaseBase(*param1);
}

