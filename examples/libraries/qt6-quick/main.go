package main

import (
	"log"
	"os"

	qt "github.com/mappu/miqt/qt6"
	"github.com/mappu/miqt/qt6/quick"
)

func main() {
	qt.NewQApplication(os.Args)

	widget := qt.NewQWidget2()
	defer widget.Delete()

	layout := qt.NewQVBoxLayout(widget)
	quickWidget := quick.NewQQuickWidget2()
	quickWidget.SetResizeMode(quick.QQuickWidget__SizeRootObjectToView)

	url := qt.QUrl_FromLocalFile("main.qml")
	defer url.Delete()

	quickWidget.SetSource(url)

	if quickWidget.Status() == quick.QQuickWidget__Error {
		for _, err := range quickWidget.Errors() {
			log.Println(err.ToString())
		}
		return
	}

	quickWidget.Engine().OnQuit(func() {
		qt.QCoreApplication_Quit()
	})

	label := qt.NewQLabel3("### Click inside the shaded area above.")
	label.SetTextFormat(qt.MarkdownText)
	button := qt.NewQPushButton3("Reset the counter")

	layout.AddWidget2(quickWidget.QWidget, 1)
	layout.AddWidget(label.QWidget)
	layout.AddWidget(button.QWidget)

	root := quickWidget.RootObject()
	rootMeta := root.MetaObject()
	labelMeta := label.MetaObject()
	rootSignal := "tapped(QString)"
	labelSlot := "setText(QString)"
	signalIndex := rootMeta.IndexOfSignal(rootSignal)
	slotIndex := labelMeta.IndexOfSlot(labelSlot)
	if signalIndex < 0 {
		log.Println("Could not find `" + rootSignal + "` signal")
		return
	}
	if slotIndex < 0 {
		log.Println("Could not find `" + labelSlot + "` slot")
		return
	}

	rootMethod := rootMeta.Method(signalIndex)
	defer rootMethod.Delete()
	labelMethod := labelMeta.Method(slotIndex)
	defer labelMethod.Delete()

	ret := qt.NewQGenericArgument()

	qt.QObject_Connect(root.QObject, rootMethod, label.QObject, labelMethod)
	button.OnClicked(func() {
		qt.QMetaObject_InvokeMethod35(root.QObject, "reset", *ret)
		label.SetText("### Counter reset from Go!")
	})

	widget.SetWindowTitle("Qt 6 Quick Example")
	widget.Resize(450, 400)
	widget.Show()

	qt.QApplication_Exec()
}
