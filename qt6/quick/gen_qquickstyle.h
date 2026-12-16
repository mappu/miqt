#pragma once
#ifndef MIQT_QT6_QUICK_GEN_QQUICKSTYLE_H
#define MIQT_QT6_QUICK_GEN_QQUICKSTYLE_H

#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>

#pragma GCC diagnostic ignored "-Wdeprecated-declarations"

#include "../../libmiqt/libmiqt.h"

#ifdef __cplusplus
extern "C" {
#endif

#ifdef __cplusplus
class QQuickStyle;
#else
typedef struct QQuickStyle QQuickStyle;
#endif

struct miqt_string QQuickStyle_name();
void QQuickStyle_setStyle(struct miqt_string style);
void QQuickStyle_setFallbackStyle(struct miqt_string style);

void QQuickStyle_delete(QQuickStyle* self);

#ifdef __cplusplus
} /* extern C */
#endif

#endif
