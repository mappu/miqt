package qt

/*

#include "gen_qtestsupport_widgets.h"
#include <stdlib.h>

*/
import "C"

func QTest_QWaitForWindowActive3(widget *QWidget, timeout int) bool {
	return (bool)(C.miqt_QTest_QWaitForWindowActive3(widget.cPointer(), (C.int)(timeout)))
}

func QTest_QWaitForWindowExposed3(widget *QWidget, timeout int) bool {
	return (bool)(C.miqt_QTest_QWaitForWindowExposed3(widget.cPointer(), (C.int)(timeout)))
}
