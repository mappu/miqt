#include <QChildEvent>
#include <QColor>
#include <QEvent>
#include <QFont>
#include <QList>
#include <QMetaMethod>
#include <QMetaObject>
#include <QObject>
#include <QSettings>
#include <QString>
#include <QByteArray>
#include <cstring>
#include <QTimerEvent>
#include <set>
#include <string>
#include <new>
#include <qscilexerfortran77.h>
#include "gen_qscilexerfortran77.h"

#ifdef __cplusplus
extern "C" {
#endif

void miqt_exec_callback_QsciLexerFortran77_setFoldCompact(QsciLexerFortran77*, intptr_t, bool);
const char* miqt_exec_callback_QsciLexerFortran77_language(const QsciLexerFortran77*, intptr_t);
const char* miqt_exec_callback_QsciLexerFortran77_lexer(const QsciLexerFortran77*, intptr_t);
int miqt_exec_callback_QsciLexerFortran77_lexerId(const QsciLexerFortran77*, intptr_t);
const char* miqt_exec_callback_QsciLexerFortran77_autoCompletionFillups(const QsciLexerFortran77*, intptr_t);
struct miqt_array /* of struct miqt_string */  miqt_exec_callback_QsciLexerFortran77_autoCompletionWordSeparators(const QsciLexerFortran77*, intptr_t);
const char* miqt_exec_callback_QsciLexerFortran77_blockEnd(const QsciLexerFortran77*, intptr_t, int*);
int miqt_exec_callback_QsciLexerFortran77_blockLookback(const QsciLexerFortran77*, intptr_t);
const char* miqt_exec_callback_QsciLexerFortran77_blockStart(const QsciLexerFortran77*, intptr_t, int*);
const char* miqt_exec_callback_QsciLexerFortran77_blockStartKeyword(const QsciLexerFortran77*, intptr_t, int*);
int miqt_exec_callback_QsciLexerFortran77_braceStyle(const QsciLexerFortran77*, intptr_t);
bool miqt_exec_callback_QsciLexerFortran77_caseSensitive(const QsciLexerFortran77*, intptr_t);
QColor* miqt_exec_callback_QsciLexerFortran77_color(const QsciLexerFortran77*, intptr_t, int);
bool miqt_exec_callback_QsciLexerFortran77_eolFill(const QsciLexerFortran77*, intptr_t, int);
QFont* miqt_exec_callback_QsciLexerFortran77_font(const QsciLexerFortran77*, intptr_t, int);
int miqt_exec_callback_QsciLexerFortran77_indentationGuideView(const QsciLexerFortran77*, intptr_t);
const char* miqt_exec_callback_QsciLexerFortran77_keywords(const QsciLexerFortran77*, intptr_t, int);
int miqt_exec_callback_QsciLexerFortran77_defaultStyle(const QsciLexerFortran77*, intptr_t);
struct miqt_string miqt_exec_callback_QsciLexerFortran77_description(const QsciLexerFortran77*, intptr_t, int);
QColor* miqt_exec_callback_QsciLexerFortran77_paper(const QsciLexerFortran77*, intptr_t, int);
QColor* miqt_exec_callback_QsciLexerFortran77_defaultColorWithStyle(const QsciLexerFortran77*, intptr_t, int);
bool miqt_exec_callback_QsciLexerFortran77_defaultEolFill(const QsciLexerFortran77*, intptr_t, int);
QFont* miqt_exec_callback_QsciLexerFortran77_defaultFontWithStyle(const QsciLexerFortran77*, intptr_t, int);
QColor* miqt_exec_callback_QsciLexerFortran77_defaultPaperWithStyle(const QsciLexerFortran77*, intptr_t, int);
void miqt_exec_callback_QsciLexerFortran77_setEditor(QsciLexerFortran77*, intptr_t, QsciScintilla*);
void miqt_exec_callback_QsciLexerFortran77_refreshProperties(QsciLexerFortran77*, intptr_t);
int miqt_exec_callback_QsciLexerFortran77_styleBitsNeeded(const QsciLexerFortran77*, intptr_t);
const char* miqt_exec_callback_QsciLexerFortran77_wordCharacters(const QsciLexerFortran77*, intptr_t);
void miqt_exec_callback_QsciLexerFortran77_setAutoIndentStyle(QsciLexerFortran77*, intptr_t, int);
void miqt_exec_callback_QsciLexerFortran77_setColor(QsciLexerFortran77*, intptr_t, QColor*, int);
void miqt_exec_callback_QsciLexerFortran77_setEolFill(QsciLexerFortran77*, intptr_t, bool, int);
void miqt_exec_callback_QsciLexerFortran77_setFont(QsciLexerFortran77*, intptr_t, QFont*, int);
void miqt_exec_callback_QsciLexerFortran77_setPaper(QsciLexerFortran77*, intptr_t, QColor*, int);
bool miqt_exec_callback_QsciLexerFortran77_readProperties(QsciLexerFortran77*, intptr_t, QSettings*, struct miqt_string);
bool miqt_exec_callback_QsciLexerFortran77_writeProperties(const QsciLexerFortran77*, intptr_t, QSettings*, struct miqt_string);
bool miqt_exec_callback_QsciLexerFortran77_event(QsciLexerFortran77*, intptr_t, QEvent*);
bool miqt_exec_callback_QsciLexerFortran77_eventFilter(QsciLexerFortran77*, intptr_t, QObject*, QEvent*);
void miqt_exec_callback_QsciLexerFortran77_timerEvent(QsciLexerFortran77*, intptr_t, QTimerEvent*);
void miqt_exec_callback_QsciLexerFortran77_childEvent(QsciLexerFortran77*, intptr_t, QChildEvent*);
void miqt_exec_callback_QsciLexerFortran77_customEvent(QsciLexerFortran77*, intptr_t, QEvent*);
void miqt_exec_callback_QsciLexerFortran77_connectNotify(QsciLexerFortran77*, intptr_t, QMetaMethod*);
void miqt_exec_callback_QsciLexerFortran77_disconnectNotify(QsciLexerFortran77*, intptr_t, QMetaMethod*);
#ifdef __cplusplus
} /* extern C */
#endif

class MiqtVirtualQsciLexerFortran77 final : public QsciLexerFortran77 {
public:

	MiqtVirtualQsciLexerFortran77(): QsciLexerFortran77() {}
	MiqtVirtualQsciLexerFortran77(QObject* parent): QsciLexerFortran77(parent) {}

	virtual ~MiqtVirtualQsciLexerFortran77() override = default;

	// cgo.Handle value for overwritten implementation
	intptr_t handle__setFoldCompact = 0;

	// Subclass to allow providing a Go implementation
	virtual void setFoldCompact(bool fold) override {
		if (handle__setFoldCompact == 0) {
			QsciLexerFortran77::setFoldCompact(fold);
			return;
		}

		bool sigval1 = fold;
		miqt_exec_callback_QsciLexerFortran77_setFoldCompact(this, handle__setFoldCompact, sigval1);

	}

	friend void QsciLexerFortran77_virtualbase_setFoldCompact(void* self, bool fold);

	// Storage for the strings returned by the Go implementation
	mutable std::set<std::string> cstrings__language;

	// cgo.Handle value for overwritten implementation
	intptr_t handle__language = 0;

	// Subclass to allow providing a Go implementation
	virtual const char* language() const override {
		if (handle__language == 0) {
			return nullptr; // Pure virtual, there is no base we can call
		}

		const char* callback_return_value = miqt_exec_callback_QsciLexerFortran77_language(this, handle__language);
		const char* callback_return_value_stored = cstrings__language.insert(std::string(callback_return_value)).first->c_str();
		free(const_cast<char*>(callback_return_value));
		return callback_return_value_stored;
	}

	// Storage for the strings returned by the Go implementation
	mutable std::set<std::string> cstrings__lexer;

	// cgo.Handle value for overwritten implementation
	intptr_t handle__lexer = 0;

	// Subclass to allow providing a Go implementation
	virtual const char* lexer() const override {
		if (handle__lexer == 0) {
			return QsciLexerFortran77::lexer();
		}

		const char* callback_return_value = miqt_exec_callback_QsciLexerFortran77_lexer(this, handle__lexer);
		const char* callback_return_value_stored = cstrings__lexer.insert(std::string(callback_return_value)).first->c_str();
		free(const_cast<char*>(callback_return_value));
		return callback_return_value_stored;
	}

	friend const char* QsciLexerFortran77_virtualbase_lexer(const void* self);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__lexerId = 0;

	// Subclass to allow providing a Go implementation
	virtual int lexerId() const override {
		if (handle__lexerId == 0) {
			return QsciLexerFortran77::lexerId();
		}

		int callback_return_value = miqt_exec_callback_QsciLexerFortran77_lexerId(this, handle__lexerId);
		return static_cast<int>(callback_return_value);
	}

	friend int QsciLexerFortran77_virtualbase_lexerId(const void* self);

	// Storage for the strings returned by the Go implementation
	mutable std::set<std::string> cstrings__autoCompletionFillups;

	// cgo.Handle value for overwritten implementation
	intptr_t handle__autoCompletionFillups = 0;

	// Subclass to allow providing a Go implementation
	virtual const char* autoCompletionFillups() const override {
		if (handle__autoCompletionFillups == 0) {
			return QsciLexerFortran77::autoCompletionFillups();
		}

		const char* callback_return_value = miqt_exec_callback_QsciLexerFortran77_autoCompletionFillups(this, handle__autoCompletionFillups);
		const char* callback_return_value_stored = cstrings__autoCompletionFillups.insert(std::string(callback_return_value)).first->c_str();
		free(const_cast<char*>(callback_return_value));
		return callback_return_value_stored;
	}

	friend const char* QsciLexerFortran77_virtualbase_autoCompletionFillups(const void* self);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__autoCompletionWordSeparators = 0;

	// Subclass to allow providing a Go implementation
	virtual QStringList autoCompletionWordSeparators() const override {
		if (handle__autoCompletionWordSeparators == 0) {
			return QsciLexerFortran77::autoCompletionWordSeparators();
		}

		struct miqt_array /* of struct miqt_string */  callback_return_value = miqt_exec_callback_QsciLexerFortran77_autoCompletionWordSeparators(this, handle__autoCompletionWordSeparators);
		QStringList callback_return_value_QList;
		callback_return_value_QList.reserve(callback_return_value.len);
		struct miqt_string* callback_return_value_arr = static_cast<struct miqt_string*>(callback_return_value.data);
		for(size_t i = 0; i < callback_return_value.len; ++i) {
			QString callback_return_value_arr_i_QString = QString::fromUtf8(callback_return_value_arr[i].data, callback_return_value_arr[i].len);
			callback_return_value_QList.push_back(callback_return_value_arr_i_QString);
		}
		struct miqt_string* callback_return_value_free_arr = static_cast<struct miqt_string*>(callback_return_value.data);
		for(size_t i = 0; i < callback_return_value.len; ++i) {
			free(callback_return_value_free_arr[i].data);
		}
		free(callback_return_value.data);
		return callback_return_value_QList;
	}

	friend struct miqt_array /* of struct miqt_string */  QsciLexerFortran77_virtualbase_autoCompletionWordSeparators(const void* self);

	// Storage for the strings returned by the Go implementation
	mutable std::set<std::string> cstrings__blockEnd;

	// cgo.Handle value for overwritten implementation
	intptr_t handle__blockEnd = 0;

	// Subclass to allow providing a Go implementation
	virtual const char* blockEnd(int* style) const override {
		if (handle__blockEnd == 0) {
			return QsciLexerFortran77::blockEnd(style);
		}

		int* sigval1 = style;
		const char* callback_return_value = miqt_exec_callback_QsciLexerFortran77_blockEnd(this, handle__blockEnd, sigval1);
		const char* callback_return_value_stored = cstrings__blockEnd.insert(std::string(callback_return_value)).first->c_str();
		free(const_cast<char*>(callback_return_value));
		return callback_return_value_stored;
	}

	friend const char* QsciLexerFortran77_virtualbase_blockEnd(const void* self, int* style);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__blockLookback = 0;

	// Subclass to allow providing a Go implementation
	virtual int blockLookback() const override {
		if (handle__blockLookback == 0) {
			return QsciLexerFortran77::blockLookback();
		}

		int callback_return_value = miqt_exec_callback_QsciLexerFortran77_blockLookback(this, handle__blockLookback);
		return static_cast<int>(callback_return_value);
	}

	friend int QsciLexerFortran77_virtualbase_blockLookback(const void* self);

	// Storage for the strings returned by the Go implementation
	mutable std::set<std::string> cstrings__blockStart;

	// cgo.Handle value for overwritten implementation
	intptr_t handle__blockStart = 0;

	// Subclass to allow providing a Go implementation
	virtual const char* blockStart(int* style) const override {
		if (handle__blockStart == 0) {
			return QsciLexerFortran77::blockStart(style);
		}

		int* sigval1 = style;
		const char* callback_return_value = miqt_exec_callback_QsciLexerFortran77_blockStart(this, handle__blockStart, sigval1);
		const char* callback_return_value_stored = cstrings__blockStart.insert(std::string(callback_return_value)).first->c_str();
		free(const_cast<char*>(callback_return_value));
		return callback_return_value_stored;
	}

	friend const char* QsciLexerFortran77_virtualbase_blockStart(const void* self, int* style);

	// Storage for the strings returned by the Go implementation
	mutable std::set<std::string> cstrings__blockStartKeyword;

	// cgo.Handle value for overwritten implementation
	intptr_t handle__blockStartKeyword = 0;

	// Subclass to allow providing a Go implementation
	virtual const char* blockStartKeyword(int* style) const override {
		if (handle__blockStartKeyword == 0) {
			return QsciLexerFortran77::blockStartKeyword(style);
		}

		int* sigval1 = style;
		const char* callback_return_value = miqt_exec_callback_QsciLexerFortran77_blockStartKeyword(this, handle__blockStartKeyword, sigval1);
		const char* callback_return_value_stored = cstrings__blockStartKeyword.insert(std::string(callback_return_value)).first->c_str();
		free(const_cast<char*>(callback_return_value));
		return callback_return_value_stored;
	}

	friend const char* QsciLexerFortran77_virtualbase_blockStartKeyword(const void* self, int* style);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__braceStyle = 0;

	// Subclass to allow providing a Go implementation
	virtual int braceStyle() const override {
		if (handle__braceStyle == 0) {
			return QsciLexerFortran77::braceStyle();
		}

		int callback_return_value = miqt_exec_callback_QsciLexerFortran77_braceStyle(this, handle__braceStyle);
		return static_cast<int>(callback_return_value);
	}

	friend int QsciLexerFortran77_virtualbase_braceStyle(const void* self);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__caseSensitive = 0;

	// Subclass to allow providing a Go implementation
	virtual bool caseSensitive() const override {
		if (handle__caseSensitive == 0) {
			return QsciLexerFortran77::caseSensitive();
		}

		bool callback_return_value = miqt_exec_callback_QsciLexerFortran77_caseSensitive(this, handle__caseSensitive);
		return callback_return_value;
	}

	friend bool QsciLexerFortran77_virtualbase_caseSensitive(const void* self);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__color = 0;

	// Subclass to allow providing a Go implementation
	virtual QColor color(int style) const override {
		if (handle__color == 0) {
			return QsciLexerFortran77::color(style);
		}

		int sigval1 = style;
		QColor* callback_return_value = miqt_exec_callback_QsciLexerFortran77_color(this, handle__color, sigval1);
		QColor callback_return_value_ret = *callback_return_value;
		delete callback_return_value;
		return callback_return_value_ret;
	}

	friend QColor* QsciLexerFortran77_virtualbase_color(const void* self, int style);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__eolFill = 0;

	// Subclass to allow providing a Go implementation
	virtual bool eolFill(int style) const override {
		if (handle__eolFill == 0) {
			return QsciLexerFortran77::eolFill(style);
		}

		int sigval1 = style;
		bool callback_return_value = miqt_exec_callback_QsciLexerFortran77_eolFill(this, handle__eolFill, sigval1);
		return callback_return_value;
	}

	friend bool QsciLexerFortran77_virtualbase_eolFill(const void* self, int style);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__font = 0;

	// Subclass to allow providing a Go implementation
	virtual QFont font(int style) const override {
		if (handle__font == 0) {
			return QsciLexerFortran77::font(style);
		}

		int sigval1 = style;
		QFont* callback_return_value = miqt_exec_callback_QsciLexerFortran77_font(this, handle__font, sigval1);
		QFont callback_return_value_ret = *callback_return_value;
		delete callback_return_value;
		return callback_return_value_ret;
	}

	friend QFont* QsciLexerFortran77_virtualbase_font(const void* self, int style);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__indentationGuideView = 0;

	// Subclass to allow providing a Go implementation
	virtual int indentationGuideView() const override {
		if (handle__indentationGuideView == 0) {
			return QsciLexerFortran77::indentationGuideView();
		}

		int callback_return_value = miqt_exec_callback_QsciLexerFortran77_indentationGuideView(this, handle__indentationGuideView);
		return static_cast<int>(callback_return_value);
	}

	friend int QsciLexerFortran77_virtualbase_indentationGuideView(const void* self);

	// Storage for the strings returned by the Go implementation
	mutable std::set<std::string> cstrings__keywords;

	// cgo.Handle value for overwritten implementation
	intptr_t handle__keywords = 0;

	// Subclass to allow providing a Go implementation
	virtual const char* keywords(int set) const override {
		if (handle__keywords == 0) {
			return QsciLexerFortran77::keywords(set);
		}

		int sigval1 = set;
		const char* callback_return_value = miqt_exec_callback_QsciLexerFortran77_keywords(this, handle__keywords, sigval1);
		const char* callback_return_value_stored = cstrings__keywords.insert(std::string(callback_return_value)).first->c_str();
		free(const_cast<char*>(callback_return_value));
		return callback_return_value_stored;
	}

	friend const char* QsciLexerFortran77_virtualbase_keywords(const void* self, int set);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__defaultStyle = 0;

	// Subclass to allow providing a Go implementation
	virtual int defaultStyle() const override {
		if (handle__defaultStyle == 0) {
			return QsciLexerFortran77::defaultStyle();
		}

		int callback_return_value = miqt_exec_callback_QsciLexerFortran77_defaultStyle(this, handle__defaultStyle);
		return static_cast<int>(callback_return_value);
	}

	friend int QsciLexerFortran77_virtualbase_defaultStyle(const void* self);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__description = 0;

	// Subclass to allow providing a Go implementation
	virtual QString description(int style) const override {
		if (handle__description == 0) {
			return QString(); // Pure virtual, there is no base we can call
		}

		int sigval1 = style;
		struct miqt_string callback_return_value = miqt_exec_callback_QsciLexerFortran77_description(this, handle__description, sigval1);
		QString callback_return_value_QString = QString::fromUtf8(callback_return_value.data, callback_return_value.len);
		free(callback_return_value.data);
		return callback_return_value_QString;
	}

	// cgo.Handle value for overwritten implementation
	intptr_t handle__paper = 0;

	// Subclass to allow providing a Go implementation
	virtual QColor paper(int style) const override {
		if (handle__paper == 0) {
			return QsciLexerFortran77::paper(style);
		}

		int sigval1 = style;
		QColor* callback_return_value = miqt_exec_callback_QsciLexerFortran77_paper(this, handle__paper, sigval1);
		QColor callback_return_value_ret = *callback_return_value;
		delete callback_return_value;
		return callback_return_value_ret;
	}

	friend QColor* QsciLexerFortran77_virtualbase_paper(const void* self, int style);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__defaultColorWithStyle = 0;

	// Subclass to allow providing a Go implementation
	virtual QColor defaultColor(int style) const override {
		if (handle__defaultColorWithStyle == 0) {
			return QsciLexerFortran77::defaultColor(style);
		}

		int sigval1 = style;
		QColor* callback_return_value = miqt_exec_callback_QsciLexerFortran77_defaultColorWithStyle(this, handle__defaultColorWithStyle, sigval1);
		QColor callback_return_value_ret = *callback_return_value;
		delete callback_return_value;
		return callback_return_value_ret;
	}

	friend QColor* QsciLexerFortran77_virtualbase_defaultColorWithStyle(const void* self, int style);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__defaultEolFill = 0;

	// Subclass to allow providing a Go implementation
	virtual bool defaultEolFill(int style) const override {
		if (handle__defaultEolFill == 0) {
			return QsciLexerFortran77::defaultEolFill(style);
		}

		int sigval1 = style;
		bool callback_return_value = miqt_exec_callback_QsciLexerFortran77_defaultEolFill(this, handle__defaultEolFill, sigval1);
		return callback_return_value;
	}

	friend bool QsciLexerFortran77_virtualbase_defaultEolFill(const void* self, int style);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__defaultFontWithStyle = 0;

	// Subclass to allow providing a Go implementation
	virtual QFont defaultFont(int style) const override {
		if (handle__defaultFontWithStyle == 0) {
			return QsciLexerFortran77::defaultFont(style);
		}

		int sigval1 = style;
		QFont* callback_return_value = miqt_exec_callback_QsciLexerFortran77_defaultFontWithStyle(this, handle__defaultFontWithStyle, sigval1);
		QFont callback_return_value_ret = *callback_return_value;
		delete callback_return_value;
		return callback_return_value_ret;
	}

	friend QFont* QsciLexerFortran77_virtualbase_defaultFontWithStyle(const void* self, int style);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__defaultPaperWithStyle = 0;

	// Subclass to allow providing a Go implementation
	virtual QColor defaultPaper(int style) const override {
		if (handle__defaultPaperWithStyle == 0) {
			return QsciLexerFortran77::defaultPaper(style);
		}

		int sigval1 = style;
		QColor* callback_return_value = miqt_exec_callback_QsciLexerFortran77_defaultPaperWithStyle(this, handle__defaultPaperWithStyle, sigval1);
		QColor callback_return_value_ret = *callback_return_value;
		delete callback_return_value;
		return callback_return_value_ret;
	}

	friend QColor* QsciLexerFortran77_virtualbase_defaultPaperWithStyle(const void* self, int style);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__setEditor = 0;

	// Subclass to allow providing a Go implementation
	virtual void setEditor(QsciScintilla* editor) override {
		if (handle__setEditor == 0) {
			QsciLexerFortran77::setEditor(editor);
			return;
		}

		QsciScintilla* sigval1 = editor;
		miqt_exec_callback_QsciLexerFortran77_setEditor(this, handle__setEditor, sigval1);

	}

	friend void QsciLexerFortran77_virtualbase_setEditor(void* self, QsciScintilla* editor);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__refreshProperties = 0;

	// Subclass to allow providing a Go implementation
	virtual void refreshProperties() override {
		if (handle__refreshProperties == 0) {
			QsciLexerFortran77::refreshProperties();
			return;
		}

		miqt_exec_callback_QsciLexerFortran77_refreshProperties(this, handle__refreshProperties);

	}

	friend void QsciLexerFortran77_virtualbase_refreshProperties(void* self);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__styleBitsNeeded = 0;

	// Subclass to allow providing a Go implementation
	virtual int styleBitsNeeded() const override {
		if (handle__styleBitsNeeded == 0) {
			return QsciLexerFortran77::styleBitsNeeded();
		}

		int callback_return_value = miqt_exec_callback_QsciLexerFortran77_styleBitsNeeded(this, handle__styleBitsNeeded);
		return static_cast<int>(callback_return_value);
	}

	friend int QsciLexerFortran77_virtualbase_styleBitsNeeded(const void* self);

	// Storage for the strings returned by the Go implementation
	mutable std::set<std::string> cstrings__wordCharacters;

	// cgo.Handle value for overwritten implementation
	intptr_t handle__wordCharacters = 0;

	// Subclass to allow providing a Go implementation
	virtual const char* wordCharacters() const override {
		if (handle__wordCharacters == 0) {
			return QsciLexerFortran77::wordCharacters();
		}

		const char* callback_return_value = miqt_exec_callback_QsciLexerFortran77_wordCharacters(this, handle__wordCharacters);
		const char* callback_return_value_stored = cstrings__wordCharacters.insert(std::string(callback_return_value)).first->c_str();
		free(const_cast<char*>(callback_return_value));
		return callback_return_value_stored;
	}

	friend const char* QsciLexerFortran77_virtualbase_wordCharacters(const void* self);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__setAutoIndentStyle = 0;

	// Subclass to allow providing a Go implementation
	virtual void setAutoIndentStyle(int autoindentstyle) override {
		if (handle__setAutoIndentStyle == 0) {
			QsciLexerFortran77::setAutoIndentStyle(autoindentstyle);
			return;
		}

		int sigval1 = autoindentstyle;
		miqt_exec_callback_QsciLexerFortran77_setAutoIndentStyle(this, handle__setAutoIndentStyle, sigval1);

	}

	friend void QsciLexerFortran77_virtualbase_setAutoIndentStyle(void* self, int autoindentstyle);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__setColor = 0;

	// Subclass to allow providing a Go implementation
	virtual void setColor(const QColor& c, int style) override {
		if (handle__setColor == 0) {
			QsciLexerFortran77::setColor(c, style);
			return;
		}

		const QColor& c_ret = c;
		// Cast returned reference into pointer
		QColor* sigval1 = const_cast<QColor*>(&c_ret);
		int sigval2 = style;
		miqt_exec_callback_QsciLexerFortran77_setColor(this, handle__setColor, sigval1, sigval2);

	}

	friend void QsciLexerFortran77_virtualbase_setColor(void* self, QColor* c, int style);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__setEolFill = 0;

	// Subclass to allow providing a Go implementation
	virtual void setEolFill(bool eoffill, int style) override {
		if (handle__setEolFill == 0) {
			QsciLexerFortran77::setEolFill(eoffill, style);
			return;
		}

		bool sigval1 = eoffill;
		int sigval2 = style;
		miqt_exec_callback_QsciLexerFortran77_setEolFill(this, handle__setEolFill, sigval1, sigval2);

	}

	friend void QsciLexerFortran77_virtualbase_setEolFill(void* self, bool eoffill, int style);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__setFont = 0;

	// Subclass to allow providing a Go implementation
	virtual void setFont(const QFont& f, int style) override {
		if (handle__setFont == 0) {
			QsciLexerFortran77::setFont(f, style);
			return;
		}

		const QFont& f_ret = f;
		// Cast returned reference into pointer
		QFont* sigval1 = const_cast<QFont*>(&f_ret);
		int sigval2 = style;
		miqt_exec_callback_QsciLexerFortran77_setFont(this, handle__setFont, sigval1, sigval2);

	}

	friend void QsciLexerFortran77_virtualbase_setFont(void* self, QFont* f, int style);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__setPaper = 0;

	// Subclass to allow providing a Go implementation
	virtual void setPaper(const QColor& c, int style) override {
		if (handle__setPaper == 0) {
			QsciLexerFortran77::setPaper(c, style);
			return;
		}

		const QColor& c_ret = c;
		// Cast returned reference into pointer
		QColor* sigval1 = const_cast<QColor*>(&c_ret);
		int sigval2 = style;
		miqt_exec_callback_QsciLexerFortran77_setPaper(this, handle__setPaper, sigval1, sigval2);

	}

	friend void QsciLexerFortran77_virtualbase_setPaper(void* self, QColor* c, int style);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__readProperties = 0;

	// Subclass to allow providing a Go implementation
	virtual bool readProperties(QSettings& qs, const QString& prefix) override {
		if (handle__readProperties == 0) {
			return QsciLexerFortran77::readProperties(qs, prefix);
		}

		QSettings& qs_ret = qs;
		// Cast returned reference into pointer
		QSettings* sigval1 = &qs_ret;
		const QString prefix_ret = prefix;
		// Convert QString from UTF-16 in C++ RAII memory to UTF-8 in manually-managed C memory
		QByteArray prefix_b = prefix_ret.toUtf8();
		struct miqt_string prefix_ms;
		prefix_ms.len = prefix_b.length();
		prefix_ms.data = static_cast<char*>(malloc(prefix_ms.len));
		memcpy(prefix_ms.data, prefix_b.data(), prefix_ms.len);
		struct miqt_string sigval2 = prefix_ms;
		bool callback_return_value = miqt_exec_callback_QsciLexerFortran77_readProperties(this, handle__readProperties, sigval1, sigval2);
		return callback_return_value;
	}

	friend bool QsciLexerFortran77_virtualbase_readProperties(void* self, QSettings* qs, struct miqt_string prefix);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__writeProperties = 0;

	// Subclass to allow providing a Go implementation
	virtual bool writeProperties(QSettings& qs, const QString& prefix) const override {
		if (handle__writeProperties == 0) {
			return QsciLexerFortran77::writeProperties(qs, prefix);
		}

		QSettings& qs_ret = qs;
		// Cast returned reference into pointer
		QSettings* sigval1 = &qs_ret;
		const QString prefix_ret = prefix;
		// Convert QString from UTF-16 in C++ RAII memory to UTF-8 in manually-managed C memory
		QByteArray prefix_b = prefix_ret.toUtf8();
		struct miqt_string prefix_ms;
		prefix_ms.len = prefix_b.length();
		prefix_ms.data = static_cast<char*>(malloc(prefix_ms.len));
		memcpy(prefix_ms.data, prefix_b.data(), prefix_ms.len);
		struct miqt_string sigval2 = prefix_ms;
		bool callback_return_value = miqt_exec_callback_QsciLexerFortran77_writeProperties(this, handle__writeProperties, sigval1, sigval2);
		return callback_return_value;
	}

	friend bool QsciLexerFortran77_virtualbase_writeProperties(const void* self, QSettings* qs, struct miqt_string prefix);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__event = 0;

	// Subclass to allow providing a Go implementation
	virtual bool event(QEvent* event) override {
		if (handle__event == 0) {
			return QsciLexerFortran77::event(event);
		}

		QEvent* sigval1 = event;
		bool callback_return_value = miqt_exec_callback_QsciLexerFortran77_event(this, handle__event, sigval1);
		return callback_return_value;
	}

	friend bool QsciLexerFortran77_virtualbase_event(void* self, QEvent* event);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__eventFilter = 0;

	// Subclass to allow providing a Go implementation
	virtual bool eventFilter(QObject* watched, QEvent* event) override {
		if (handle__eventFilter == 0) {
			return QsciLexerFortran77::eventFilter(watched, event);
		}

		QObject* sigval1 = watched;
		QEvent* sigval2 = event;
		bool callback_return_value = miqt_exec_callback_QsciLexerFortran77_eventFilter(this, handle__eventFilter, sigval1, sigval2);
		return callback_return_value;
	}

	friend bool QsciLexerFortran77_virtualbase_eventFilter(void* self, QObject* watched, QEvent* event);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__timerEvent = 0;

	// Subclass to allow providing a Go implementation
	virtual void timerEvent(QTimerEvent* event) override {
		if (handle__timerEvent == 0) {
			QsciLexerFortran77::timerEvent(event);
			return;
		}

		QTimerEvent* sigval1 = event;
		miqt_exec_callback_QsciLexerFortran77_timerEvent(this, handle__timerEvent, sigval1);

	}

	friend void QsciLexerFortran77_virtualbase_timerEvent(void* self, QTimerEvent* event);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__childEvent = 0;

	// Subclass to allow providing a Go implementation
	virtual void childEvent(QChildEvent* event) override {
		if (handle__childEvent == 0) {
			QsciLexerFortran77::childEvent(event);
			return;
		}

		QChildEvent* sigval1 = event;
		miqt_exec_callback_QsciLexerFortran77_childEvent(this, handle__childEvent, sigval1);

	}

	friend void QsciLexerFortran77_virtualbase_childEvent(void* self, QChildEvent* event);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__customEvent = 0;

	// Subclass to allow providing a Go implementation
	virtual void customEvent(QEvent* event) override {
		if (handle__customEvent == 0) {
			QsciLexerFortran77::customEvent(event);
			return;
		}

		QEvent* sigval1 = event;
		miqt_exec_callback_QsciLexerFortran77_customEvent(this, handle__customEvent, sigval1);

	}

	friend void QsciLexerFortran77_virtualbase_customEvent(void* self, QEvent* event);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__connectNotify = 0;

	// Subclass to allow providing a Go implementation
	virtual void connectNotify(const QMetaMethod& signal) override {
		if (handle__connectNotify == 0) {
			QsciLexerFortran77::connectNotify(signal);
			return;
		}

		const QMetaMethod& signal_ret = signal;
		// Cast returned reference into pointer
		QMetaMethod* sigval1 = const_cast<QMetaMethod*>(&signal_ret);
		miqt_exec_callback_QsciLexerFortran77_connectNotify(this, handle__connectNotify, sigval1);

	}

	friend void QsciLexerFortran77_virtualbase_connectNotify(void* self, QMetaMethod* signal);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__disconnectNotify = 0;

	// Subclass to allow providing a Go implementation
	virtual void disconnectNotify(const QMetaMethod& signal) override {
		if (handle__disconnectNotify == 0) {
			QsciLexerFortran77::disconnectNotify(signal);
			return;
		}

		const QMetaMethod& signal_ret = signal;
		// Cast returned reference into pointer
		QMetaMethod* sigval1 = const_cast<QMetaMethod*>(&signal_ret);
		miqt_exec_callback_QsciLexerFortran77_disconnectNotify(this, handle__disconnectNotify, sigval1);

	}

	friend void QsciLexerFortran77_virtualbase_disconnectNotify(void* self, QMetaMethod* signal);

	// Wrappers to allow calling protected methods:
	friend bool QsciLexerFortran77_protectedbase_readProperties(bool* _dynamic_cast_ok, void* self, QSettings* qs, struct miqt_string prefix);
	friend bool QsciLexerFortran77_protectedbase_writeProperties(bool* _dynamic_cast_ok, const void* self, QSettings* qs, struct miqt_string prefix);
	friend QObject* QsciLexerFortran77_protectedbase_sender(bool* _dynamic_cast_ok, const void* self);
	friend int QsciLexerFortran77_protectedbase_senderSignalIndex(bool* _dynamic_cast_ok, const void* self);
	friend int QsciLexerFortran77_protectedbase_receivers(bool* _dynamic_cast_ok, const void* self, const char* signal);
	friend bool QsciLexerFortran77_protectedbase_isSignalConnected(bool* _dynamic_cast_ok, const void* self, QMetaMethod* signal);
};

QsciLexerFortran77* QsciLexerFortran77_new() {
	return new (std::nothrow) MiqtVirtualQsciLexerFortran77();
}

QsciLexerFortran77* QsciLexerFortran77_new2(QObject* parent) {
	return new (std::nothrow) MiqtVirtualQsciLexerFortran77(parent);
}

void QsciLexerFortran77_virtbase(QsciLexerFortran77* src, QsciLexer** outptr_QsciLexer) {
	*outptr_QsciLexer = static_cast<QsciLexer*>(src);
}

QMetaObject* QsciLexerFortran77_metaObject(const QsciLexerFortran77* self) {
	return (QMetaObject*) self->metaObject();
}

void* QsciLexerFortran77_metacast(QsciLexerFortran77* self, const char* param1) {
	return self->qt_metacast(param1);
}

struct miqt_string QsciLexerFortran77_tr(const char* s) {
	QString _ret = QsciLexerFortran77::tr(s);
	// Convert QString from UTF-16 in C++ RAII memory to UTF-8 in manually-managed C memory
	QByteArray _b = _ret.toUtf8();
	struct miqt_string _ms;
	_ms.len = _b.length();
	_ms.data = static_cast<char*>(malloc(_ms.len));
	memcpy(_ms.data, _b.data(), _ms.len);
	return _ms;
}

struct miqt_string QsciLexerFortran77_trUtf8(const char* s) {
	QString _ret = QsciLexerFortran77::trUtf8(s);
	// Convert QString from UTF-16 in C++ RAII memory to UTF-8 in manually-managed C memory
	QByteArray _b = _ret.toUtf8();
	struct miqt_string _ms;
	_ms.len = _b.length();
	_ms.data = static_cast<char*>(malloc(_ms.len));
	memcpy(_ms.data, _b.data(), _ms.len);
	return _ms;
}

const char* QsciLexerFortran77_language(const QsciLexerFortran77* self) {
	return (const char*) self->language();
}

const char* QsciLexerFortran77_lexer(const QsciLexerFortran77* self) {
	return (const char*) self->lexer();
}

int QsciLexerFortran77_braceStyle(const QsciLexerFortran77* self) {
	return self->braceStyle();
}

QColor* QsciLexerFortran77_defaultColor(const QsciLexerFortran77* self, int style) {
	return new QColor(self->defaultColor(static_cast<int>(style)));
}

bool QsciLexerFortran77_defaultEolFill(const QsciLexerFortran77* self, int style) {
	return self->defaultEolFill(static_cast<int>(style));
}

QFont* QsciLexerFortran77_defaultFont(const QsciLexerFortran77* self, int style) {
	return new QFont(self->defaultFont(static_cast<int>(style)));
}

QColor* QsciLexerFortran77_defaultPaper(const QsciLexerFortran77* self, int style) {
	return new QColor(self->defaultPaper(static_cast<int>(style)));
}

const char* QsciLexerFortran77_keywords(const QsciLexerFortran77* self, int set) {
	return (const char*) self->keywords(static_cast<int>(set));
}

struct miqt_string QsciLexerFortran77_description(const QsciLexerFortran77* self, int style) {
	QString _ret = self->description(static_cast<int>(style));
	// Convert QString from UTF-16 in C++ RAII memory to UTF-8 in manually-managed C memory
	QByteArray _b = _ret.toUtf8();
	struct miqt_string _ms;
	_ms.len = _b.length();
	_ms.data = static_cast<char*>(malloc(_ms.len));
	memcpy(_ms.data, _b.data(), _ms.len);
	return _ms;
}

void QsciLexerFortran77_refreshProperties(QsciLexerFortran77* self) {
	self->refreshProperties();
}

bool QsciLexerFortran77_foldCompact(const QsciLexerFortran77* self) {
	return self->foldCompact();
}

void QsciLexerFortran77_setFoldCompact(QsciLexerFortran77* self, bool fold) {
	self->setFoldCompact(fold);
}

struct miqt_string QsciLexerFortran77_tr2(const char* s, const char* c) {
	QString _ret = QsciLexerFortran77::tr(s, c);
	// Convert QString from UTF-16 in C++ RAII memory to UTF-8 in manually-managed C memory
	QByteArray _b = _ret.toUtf8();
	struct miqt_string _ms;
	_ms.len = _b.length();
	_ms.data = static_cast<char*>(malloc(_ms.len));
	memcpy(_ms.data, _b.data(), _ms.len);
	return _ms;
}

struct miqt_string QsciLexerFortran77_tr3(const char* s, const char* c, int n) {
	QString _ret = QsciLexerFortran77::tr(s, c, static_cast<int>(n));
	// Convert QString from UTF-16 in C++ RAII memory to UTF-8 in manually-managed C memory
	QByteArray _b = _ret.toUtf8();
	struct miqt_string _ms;
	_ms.len = _b.length();
	_ms.data = static_cast<char*>(malloc(_ms.len));
	memcpy(_ms.data, _b.data(), _ms.len);
	return _ms;
}

struct miqt_string QsciLexerFortran77_trUtf82(const char* s, const char* c) {
	QString _ret = QsciLexerFortran77::trUtf8(s, c);
	// Convert QString from UTF-16 in C++ RAII memory to UTF-8 in manually-managed C memory
	QByteArray _b = _ret.toUtf8();
	struct miqt_string _ms;
	_ms.len = _b.length();
	_ms.data = static_cast<char*>(malloc(_ms.len));
	memcpy(_ms.data, _b.data(), _ms.len);
	return _ms;
}

struct miqt_string QsciLexerFortran77_trUtf83(const char* s, const char* c, int n) {
	QString _ret = QsciLexerFortran77::trUtf8(s, c, static_cast<int>(n));
	// Convert QString from UTF-16 in C++ RAII memory to UTF-8 in manually-managed C memory
	QByteArray _b = _ret.toUtf8();
	struct miqt_string _ms;
	_ms.len = _b.length();
	_ms.data = static_cast<char*>(malloc(_ms.len));
	memcpy(_ms.data, _b.data(), _ms.len);
	return _ms;
}

bool QsciLexerFortran77_override_virtual_setFoldCompact(void* self, intptr_t slot) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__setFoldCompact = slot;
	return true;
}

void QsciLexerFortran77_virtualbase_setFoldCompact(void* self, bool fold) {
	static_cast<MiqtVirtualQsciLexerFortran77*>(self)->QsciLexerFortran77::setFoldCompact(fold);
}

bool QsciLexerFortran77_override_virtual_language(void* self, intptr_t slot) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__language = slot;
	return true;
}

bool QsciLexerFortran77_override_virtual_lexer(void* self, intptr_t slot) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__lexer = slot;
	return true;
}

const char* QsciLexerFortran77_virtualbase_lexer(const void* self) {
	return (const char*) static_cast<const MiqtVirtualQsciLexerFortran77*>(self)->QsciLexerFortran77::lexer();
}

bool QsciLexerFortran77_override_virtual_lexerId(void* self, intptr_t slot) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__lexerId = slot;
	return true;
}

int QsciLexerFortran77_virtualbase_lexerId(const void* self) {
	return static_cast<const MiqtVirtualQsciLexerFortran77*>(self)->QsciLexerFortran77::lexerId();
}

bool QsciLexerFortran77_override_virtual_autoCompletionFillups(void* self, intptr_t slot) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__autoCompletionFillups = slot;
	return true;
}

const char* QsciLexerFortran77_virtualbase_autoCompletionFillups(const void* self) {
	return (const char*) static_cast<const MiqtVirtualQsciLexerFortran77*>(self)->QsciLexerFortran77::autoCompletionFillups();
}

bool QsciLexerFortran77_override_virtual_autoCompletionWordSeparators(void* self, intptr_t slot) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__autoCompletionWordSeparators = slot;
	return true;
}

struct miqt_array /* of struct miqt_string */  QsciLexerFortran77_virtualbase_autoCompletionWordSeparators(const void* self) {
	QStringList _ret = static_cast<const MiqtVirtualQsciLexerFortran77*>(self)->QsciLexerFortran77::autoCompletionWordSeparators();
	// Convert QList<> from C++ memory to manually-managed C memory
	struct miqt_string* _arr = static_cast<struct miqt_string*>(malloc(sizeof(struct miqt_string) * _ret.length()));
	for (size_t i = 0, e = _ret.length(); i < e; ++i) {
		QString _lv_ret = _ret[i];
		// Convert QString from UTF-16 in C++ RAII memory to UTF-8 in manually-managed C memory
		QByteArray _lv_b = _lv_ret.toUtf8();
		struct miqt_string _lv_ms;
		_lv_ms.len = _lv_b.length();
		_lv_ms.data = static_cast<char*>(malloc(_lv_ms.len));
		memcpy(_lv_ms.data, _lv_b.data(), _lv_ms.len);
		_arr[i] = _lv_ms;
	}
	struct miqt_array _out;
	_out.len = _ret.length();
	_out.data = static_cast<void*>(_arr);
	return _out;
}

bool QsciLexerFortran77_override_virtual_blockEnd(void* self, intptr_t slot) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__blockEnd = slot;
	return true;
}

const char* QsciLexerFortran77_virtualbase_blockEnd(const void* self, int* style) {
	return (const char*) static_cast<const MiqtVirtualQsciLexerFortran77*>(self)->QsciLexerFortran77::blockEnd(static_cast<int*>(style));
}

bool QsciLexerFortran77_override_virtual_blockLookback(void* self, intptr_t slot) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__blockLookback = slot;
	return true;
}

int QsciLexerFortran77_virtualbase_blockLookback(const void* self) {
	return static_cast<const MiqtVirtualQsciLexerFortran77*>(self)->QsciLexerFortran77::blockLookback();
}

bool QsciLexerFortran77_override_virtual_blockStart(void* self, intptr_t slot) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__blockStart = slot;
	return true;
}

const char* QsciLexerFortran77_virtualbase_blockStart(const void* self, int* style) {
	return (const char*) static_cast<const MiqtVirtualQsciLexerFortran77*>(self)->QsciLexerFortran77::blockStart(static_cast<int*>(style));
}

bool QsciLexerFortran77_override_virtual_blockStartKeyword(void* self, intptr_t slot) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__blockStartKeyword = slot;
	return true;
}

const char* QsciLexerFortran77_virtualbase_blockStartKeyword(const void* self, int* style) {
	return (const char*) static_cast<const MiqtVirtualQsciLexerFortran77*>(self)->QsciLexerFortran77::blockStartKeyword(static_cast<int*>(style));
}

bool QsciLexerFortran77_override_virtual_braceStyle(void* self, intptr_t slot) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__braceStyle = slot;
	return true;
}

int QsciLexerFortran77_virtualbase_braceStyle(const void* self) {
	return static_cast<const MiqtVirtualQsciLexerFortran77*>(self)->QsciLexerFortran77::braceStyle();
}

bool QsciLexerFortran77_override_virtual_caseSensitive(void* self, intptr_t slot) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__caseSensitive = slot;
	return true;
}

bool QsciLexerFortran77_virtualbase_caseSensitive(const void* self) {
	return static_cast<const MiqtVirtualQsciLexerFortran77*>(self)->QsciLexerFortran77::caseSensitive();
}

bool QsciLexerFortran77_override_virtual_color(void* self, intptr_t slot) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__color = slot;
	return true;
}

QColor* QsciLexerFortran77_virtualbase_color(const void* self, int style) {
	return new QColor(static_cast<const MiqtVirtualQsciLexerFortran77*>(self)->QsciLexerFortran77::color(static_cast<int>(style)));
}

bool QsciLexerFortran77_override_virtual_eolFill(void* self, intptr_t slot) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__eolFill = slot;
	return true;
}

bool QsciLexerFortran77_virtualbase_eolFill(const void* self, int style) {
	return static_cast<const MiqtVirtualQsciLexerFortran77*>(self)->QsciLexerFortran77::eolFill(static_cast<int>(style));
}

bool QsciLexerFortran77_override_virtual_font(void* self, intptr_t slot) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__font = slot;
	return true;
}

QFont* QsciLexerFortran77_virtualbase_font(const void* self, int style) {
	return new QFont(static_cast<const MiqtVirtualQsciLexerFortran77*>(self)->QsciLexerFortran77::font(static_cast<int>(style)));
}

bool QsciLexerFortran77_override_virtual_indentationGuideView(void* self, intptr_t slot) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__indentationGuideView = slot;
	return true;
}

int QsciLexerFortran77_virtualbase_indentationGuideView(const void* self) {
	return static_cast<const MiqtVirtualQsciLexerFortran77*>(self)->QsciLexerFortran77::indentationGuideView();
}

bool QsciLexerFortran77_override_virtual_keywords(void* self, intptr_t slot) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__keywords = slot;
	return true;
}

const char* QsciLexerFortran77_virtualbase_keywords(const void* self, int set) {
	return (const char*) static_cast<const MiqtVirtualQsciLexerFortran77*>(self)->QsciLexerFortran77::keywords(static_cast<int>(set));
}

bool QsciLexerFortran77_override_virtual_defaultStyle(void* self, intptr_t slot) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__defaultStyle = slot;
	return true;
}

int QsciLexerFortran77_virtualbase_defaultStyle(const void* self) {
	return static_cast<const MiqtVirtualQsciLexerFortran77*>(self)->QsciLexerFortran77::defaultStyle();
}

bool QsciLexerFortran77_override_virtual_description(void* self, intptr_t slot) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__description = slot;
	return true;
}

bool QsciLexerFortran77_override_virtual_paper(void* self, intptr_t slot) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__paper = slot;
	return true;
}

QColor* QsciLexerFortran77_virtualbase_paper(const void* self, int style) {
	return new QColor(static_cast<const MiqtVirtualQsciLexerFortran77*>(self)->QsciLexerFortran77::paper(static_cast<int>(style)));
}

bool QsciLexerFortran77_override_virtual_defaultColorWithStyle(void* self, intptr_t slot) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__defaultColorWithStyle = slot;
	return true;
}

QColor* QsciLexerFortran77_virtualbase_defaultColorWithStyle(const void* self, int style) {
	return new QColor(static_cast<const MiqtVirtualQsciLexerFortran77*>(self)->QsciLexerFortran77::defaultColor(static_cast<int>(style)));
}

bool QsciLexerFortran77_override_virtual_defaultEolFill(void* self, intptr_t slot) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__defaultEolFill = slot;
	return true;
}

bool QsciLexerFortran77_virtualbase_defaultEolFill(const void* self, int style) {
	return static_cast<const MiqtVirtualQsciLexerFortran77*>(self)->QsciLexerFortran77::defaultEolFill(static_cast<int>(style));
}

bool QsciLexerFortran77_override_virtual_defaultFontWithStyle(void* self, intptr_t slot) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__defaultFontWithStyle = slot;
	return true;
}

QFont* QsciLexerFortran77_virtualbase_defaultFontWithStyle(const void* self, int style) {
	return new QFont(static_cast<const MiqtVirtualQsciLexerFortran77*>(self)->QsciLexerFortran77::defaultFont(static_cast<int>(style)));
}

bool QsciLexerFortran77_override_virtual_defaultPaperWithStyle(void* self, intptr_t slot) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__defaultPaperWithStyle = slot;
	return true;
}

QColor* QsciLexerFortran77_virtualbase_defaultPaperWithStyle(const void* self, int style) {
	return new QColor(static_cast<const MiqtVirtualQsciLexerFortran77*>(self)->QsciLexerFortran77::defaultPaper(static_cast<int>(style)));
}

bool QsciLexerFortran77_override_virtual_setEditor(void* self, intptr_t slot) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__setEditor = slot;
	return true;
}

void QsciLexerFortran77_virtualbase_setEditor(void* self, QsciScintilla* editor) {
	static_cast<MiqtVirtualQsciLexerFortran77*>(self)->QsciLexerFortran77::setEditor(editor);
}

bool QsciLexerFortran77_override_virtual_refreshProperties(void* self, intptr_t slot) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__refreshProperties = slot;
	return true;
}

void QsciLexerFortran77_virtualbase_refreshProperties(void* self) {
	static_cast<MiqtVirtualQsciLexerFortran77*>(self)->QsciLexerFortran77::refreshProperties();
}

bool QsciLexerFortran77_override_virtual_styleBitsNeeded(void* self, intptr_t slot) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__styleBitsNeeded = slot;
	return true;
}

int QsciLexerFortran77_virtualbase_styleBitsNeeded(const void* self) {
	return static_cast<const MiqtVirtualQsciLexerFortran77*>(self)->QsciLexerFortran77::styleBitsNeeded();
}

bool QsciLexerFortran77_override_virtual_wordCharacters(void* self, intptr_t slot) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__wordCharacters = slot;
	return true;
}

const char* QsciLexerFortran77_virtualbase_wordCharacters(const void* self) {
	return (const char*) static_cast<const MiqtVirtualQsciLexerFortran77*>(self)->QsciLexerFortran77::wordCharacters();
}

bool QsciLexerFortran77_override_virtual_setAutoIndentStyle(void* self, intptr_t slot) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__setAutoIndentStyle = slot;
	return true;
}

void QsciLexerFortran77_virtualbase_setAutoIndentStyle(void* self, int autoindentstyle) {
	static_cast<MiqtVirtualQsciLexerFortran77*>(self)->QsciLexerFortran77::setAutoIndentStyle(static_cast<int>(autoindentstyle));
}

bool QsciLexerFortran77_override_virtual_setColor(void* self, intptr_t slot) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__setColor = slot;
	return true;
}

void QsciLexerFortran77_virtualbase_setColor(void* self, QColor* c, int style) {
	static_cast<MiqtVirtualQsciLexerFortran77*>(self)->QsciLexerFortran77::setColor(*c, static_cast<int>(style));
}

bool QsciLexerFortran77_override_virtual_setEolFill(void* self, intptr_t slot) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__setEolFill = slot;
	return true;
}

void QsciLexerFortran77_virtualbase_setEolFill(void* self, bool eoffill, int style) {
	static_cast<MiqtVirtualQsciLexerFortran77*>(self)->QsciLexerFortran77::setEolFill(eoffill, static_cast<int>(style));
}

bool QsciLexerFortran77_override_virtual_setFont(void* self, intptr_t slot) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__setFont = slot;
	return true;
}

void QsciLexerFortran77_virtualbase_setFont(void* self, QFont* f, int style) {
	static_cast<MiqtVirtualQsciLexerFortran77*>(self)->QsciLexerFortran77::setFont(*f, static_cast<int>(style));
}

bool QsciLexerFortran77_override_virtual_setPaper(void* self, intptr_t slot) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__setPaper = slot;
	return true;
}

void QsciLexerFortran77_virtualbase_setPaper(void* self, QColor* c, int style) {
	static_cast<MiqtVirtualQsciLexerFortran77*>(self)->QsciLexerFortran77::setPaper(*c, static_cast<int>(style));
}

bool QsciLexerFortran77_override_virtual_readProperties(void* self, intptr_t slot) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__readProperties = slot;
	return true;
}

bool QsciLexerFortran77_virtualbase_readProperties(void* self, QSettings* qs, struct miqt_string prefix) {
	QString prefix_QString = QString::fromUtf8(prefix.data, prefix.len);
	return static_cast<MiqtVirtualQsciLexerFortran77*>(self)->QsciLexerFortran77::readProperties(*qs, prefix_QString);
}

bool QsciLexerFortran77_override_virtual_writeProperties(void* self, intptr_t slot) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__writeProperties = slot;
	return true;
}

bool QsciLexerFortran77_virtualbase_writeProperties(const void* self, QSettings* qs, struct miqt_string prefix) {
	QString prefix_QString = QString::fromUtf8(prefix.data, prefix.len);
	return static_cast<const MiqtVirtualQsciLexerFortran77*>(self)->QsciLexerFortran77::writeProperties(*qs, prefix_QString);
}

bool QsciLexerFortran77_override_virtual_event(void* self, intptr_t slot) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__event = slot;
	return true;
}

bool QsciLexerFortran77_virtualbase_event(void* self, QEvent* event) {
	return static_cast<MiqtVirtualQsciLexerFortran77*>(self)->QsciLexerFortran77::event(event);
}

bool QsciLexerFortran77_override_virtual_eventFilter(void* self, intptr_t slot) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__eventFilter = slot;
	return true;
}

bool QsciLexerFortran77_virtualbase_eventFilter(void* self, QObject* watched, QEvent* event) {
	return static_cast<MiqtVirtualQsciLexerFortran77*>(self)->QsciLexerFortran77::eventFilter(watched, event);
}

bool QsciLexerFortran77_override_virtual_timerEvent(void* self, intptr_t slot) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__timerEvent = slot;
	return true;
}

void QsciLexerFortran77_virtualbase_timerEvent(void* self, QTimerEvent* event) {
	static_cast<MiqtVirtualQsciLexerFortran77*>(self)->QsciLexerFortran77::timerEvent(event);
}

bool QsciLexerFortran77_override_virtual_childEvent(void* self, intptr_t slot) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__childEvent = slot;
	return true;
}

void QsciLexerFortran77_virtualbase_childEvent(void* self, QChildEvent* event) {
	static_cast<MiqtVirtualQsciLexerFortran77*>(self)->QsciLexerFortran77::childEvent(event);
}

bool QsciLexerFortran77_override_virtual_customEvent(void* self, intptr_t slot) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__customEvent = slot;
	return true;
}

void QsciLexerFortran77_virtualbase_customEvent(void* self, QEvent* event) {
	static_cast<MiqtVirtualQsciLexerFortran77*>(self)->QsciLexerFortran77::customEvent(event);
}

bool QsciLexerFortran77_override_virtual_connectNotify(void* self, intptr_t slot) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__connectNotify = slot;
	return true;
}

void QsciLexerFortran77_virtualbase_connectNotify(void* self, QMetaMethod* signal) {
	static_cast<MiqtVirtualQsciLexerFortran77*>(self)->QsciLexerFortran77::connectNotify(*signal);
}

bool QsciLexerFortran77_override_virtual_disconnectNotify(void* self, intptr_t slot) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__disconnectNotify = slot;
	return true;
}

void QsciLexerFortran77_virtualbase_disconnectNotify(void* self, QMetaMethod* signal) {
	static_cast<MiqtVirtualQsciLexerFortran77*>(self)->QsciLexerFortran77::disconnectNotify(*signal);
}

QColor* QsciLexerFortran77_virtualreturncopy_QColor(QColor* src) {
	return new QColor(*src);
}

QFont* QsciLexerFortran77_virtualreturncopy_QFont(QFont* src) {
	return new QFont(*src);
}

bool QsciLexerFortran77_protectedbase_readProperties(bool* _dynamic_cast_ok, void* self, QSettings* qs, struct miqt_string prefix) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		*_dynamic_cast_ok = false;
		return false;
	}

	*_dynamic_cast_ok = true;
		QString prefix_QString = QString::fromUtf8(prefix.data, prefix.len);
	return self_cast->readProperties(*qs, prefix_QString);
}

bool QsciLexerFortran77_protectedbase_writeProperties(bool* _dynamic_cast_ok, const void* self, QSettings* qs, struct miqt_string prefix) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		*_dynamic_cast_ok = false;
		return false;
	}

	*_dynamic_cast_ok = true;
		QString prefix_QString = QString::fromUtf8(prefix.data, prefix.len);
	return self_cast->writeProperties(*qs, prefix_QString);
}

QObject* QsciLexerFortran77_protectedbase_sender(bool* _dynamic_cast_ok, const void* self) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		*_dynamic_cast_ok = false;
		return nullptr;
	}

	*_dynamic_cast_ok = true;
	return self_cast->sender();
}

int QsciLexerFortran77_protectedbase_senderSignalIndex(bool* _dynamic_cast_ok, const void* self) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		*_dynamic_cast_ok = false;
		return 0;
	}

	*_dynamic_cast_ok = true;
	return self_cast->senderSignalIndex();
}

int QsciLexerFortran77_protectedbase_receivers(bool* _dynamic_cast_ok, const void* self, const char* signal) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		*_dynamic_cast_ok = false;
		return 0;
	}

	*_dynamic_cast_ok = true;
	return self_cast->receivers(signal);
}

bool QsciLexerFortran77_protectedbase_isSignalConnected(bool* _dynamic_cast_ok, const void* self, QMetaMethod* signal) {
	MiqtVirtualQsciLexerFortran77* self_cast = dynamic_cast<MiqtVirtualQsciLexerFortran77*>( (QsciLexerFortran77*)(self) );
	if (self_cast == nullptr) {
		*_dynamic_cast_ok = false;
		return false;
	}

	*_dynamic_cast_ok = true;
	return self_cast->isSignalConnected(*signal);
}

void QsciLexerFortran77_delete(QsciLexerFortran77* self) {
	delete self;
}

