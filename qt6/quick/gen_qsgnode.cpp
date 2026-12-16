#include <QMatrix4x4>
#include <QRectF>
#include <QSGBasicGeometryNode>
#include <QSGClipNode>
#include <QSGGeometry>
#include <QSGGeometryNode>
#include <QSGMaterial>
#include <QSGNode>
#include <QSGNodeVisitor>
#include <QSGOpacityNode>
#include <QSGRootNode>
#include <QSGTransformNode>
#include <new>
#include <qsgnode.h>
#include "gen_qsgnode.h"

#ifdef __cplusplus
extern "C" {
#endif

bool miqt_exec_callback_QSGNode_isSubtreeBlocked(const QSGNode*, intptr_t);
void miqt_exec_callback_QSGNode_preprocess(QSGNode*, intptr_t);
bool miqt_exec_callback_QSGGeometryNode_isSubtreeBlocked(const QSGGeometryNode*, intptr_t);
void miqt_exec_callback_QSGGeometryNode_preprocess(QSGGeometryNode*, intptr_t);
bool miqt_exec_callback_QSGClipNode_isSubtreeBlocked(const QSGClipNode*, intptr_t);
void miqt_exec_callback_QSGClipNode_preprocess(QSGClipNode*, intptr_t);
bool miqt_exec_callback_QSGTransformNode_isSubtreeBlocked(const QSGTransformNode*, intptr_t);
void miqt_exec_callback_QSGTransformNode_preprocess(QSGTransformNode*, intptr_t);
bool miqt_exec_callback_QSGRootNode_isSubtreeBlocked(const QSGRootNode*, intptr_t);
void miqt_exec_callback_QSGRootNode_preprocess(QSGRootNode*, intptr_t);
bool miqt_exec_callback_QSGOpacityNode_isSubtreeBlocked(const QSGOpacityNode*, intptr_t);
void miqt_exec_callback_QSGOpacityNode_preprocess(QSGOpacityNode*, intptr_t);
void miqt_exec_callback_QSGNodeVisitor_enterTransformNode(QSGNodeVisitor*, intptr_t, QSGTransformNode*);
void miqt_exec_callback_QSGNodeVisitor_leaveTransformNode(QSGNodeVisitor*, intptr_t, QSGTransformNode*);
void miqt_exec_callback_QSGNodeVisitor_enterClipNode(QSGNodeVisitor*, intptr_t, QSGClipNode*);
void miqt_exec_callback_QSGNodeVisitor_leaveClipNode(QSGNodeVisitor*, intptr_t, QSGClipNode*);
void miqt_exec_callback_QSGNodeVisitor_enterGeometryNode(QSGNodeVisitor*, intptr_t, QSGGeometryNode*);
void miqt_exec_callback_QSGNodeVisitor_leaveGeometryNode(QSGNodeVisitor*, intptr_t, QSGGeometryNode*);
void miqt_exec_callback_QSGNodeVisitor_enterOpacityNode(QSGNodeVisitor*, intptr_t, QSGOpacityNode*);
void miqt_exec_callback_QSGNodeVisitor_leaveOpacityNode(QSGNodeVisitor*, intptr_t, QSGOpacityNode*);
void miqt_exec_callback_QSGNodeVisitor_visitNode(QSGNodeVisitor*, intptr_t, QSGNode*);
void miqt_exec_callback_QSGNodeVisitor_visitChildren(QSGNodeVisitor*, intptr_t, QSGNode*);
#ifdef __cplusplus
} /* extern C */
#endif

class MiqtVirtualQSGNode final : public QSGNode {
public:

	MiqtVirtualQSGNode(): QSGNode() {}

	virtual ~MiqtVirtualQSGNode() override = default;

	// cgo.Handle value for overwritten implementation
	intptr_t handle__isSubtreeBlocked = 0;

	// Subclass to allow providing a Go implementation
	virtual bool isSubtreeBlocked() const override {
		if (handle__isSubtreeBlocked == 0) {
			return QSGNode::isSubtreeBlocked();
		}

		bool callback_return_value = miqt_exec_callback_QSGNode_isSubtreeBlocked(this, handle__isSubtreeBlocked);
		return callback_return_value;
	}

	friend bool QSGNode_virtualbase_isSubtreeBlocked(const void* self);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__preprocess = 0;

	// Subclass to allow providing a Go implementation
	virtual void preprocess() override {
		if (handle__preprocess == 0) {
			QSGNode::preprocess();
			return;
		}

		miqt_exec_callback_QSGNode_preprocess(this, handle__preprocess);

	}

	friend void QSGNode_virtualbase_preprocess(void* self);

};

QSGNode* QSGNode_new() {
	return new (std::nothrow) MiqtVirtualQSGNode();
}

QSGNode* QSGNode_parent(const QSGNode* self) {
	return self->parent();
}

void QSGNode_removeChildNode(QSGNode* self, QSGNode* node) {
	self->removeChildNode(node);
}

void QSGNode_removeAllChildNodes(QSGNode* self) {
	self->removeAllChildNodes();
}

void QSGNode_prependChildNode(QSGNode* self, QSGNode* node) {
	self->prependChildNode(node);
}

void QSGNode_appendChildNode(QSGNode* self, QSGNode* node) {
	self->appendChildNode(node);
}

void QSGNode_insertChildNodeBefore(QSGNode* self, QSGNode* node, QSGNode* before) {
	self->insertChildNodeBefore(node, before);
}

void QSGNode_insertChildNodeAfter(QSGNode* self, QSGNode* node, QSGNode* after) {
	self->insertChildNodeAfter(node, after);
}

void QSGNode_reparentChildNodesTo(QSGNode* self, QSGNode* newParent) {
	self->reparentChildNodesTo(newParent);
}

int QSGNode_childCount(const QSGNode* self) {
	return self->childCount();
}

QSGNode* QSGNode_childAtIndex(const QSGNode* self, int i) {
	return self->childAtIndex(static_cast<int>(i));
}

QSGNode* QSGNode_firstChild(const QSGNode* self) {
	return self->firstChild();
}

QSGNode* QSGNode_lastChild(const QSGNode* self) {
	return self->lastChild();
}

QSGNode* QSGNode_nextSibling(const QSGNode* self) {
	return self->nextSibling();
}

QSGNode* QSGNode_previousSibling(const QSGNode* self) {
	return self->previousSibling();
}

int QSGNode_type(const QSGNode* self) {
	QSGNode::NodeType _ret = self->type();
	return static_cast<int>(_ret);
}

void QSGNode_clearDirty(QSGNode* self) {
	self->clearDirty();
}

void QSGNode_markDirty(QSGNode* self, int bits) {
	self->markDirty(static_cast<QSGNode::DirtyState>(bits));
}

int QSGNode_dirtyState(const QSGNode* self) {
	QSGNode::DirtyState _ret = self->dirtyState();
	return static_cast<int>(_ret);
}

bool QSGNode_isSubtreeBlocked(const QSGNode* self) {
	return self->isSubtreeBlocked();
}

int QSGNode_flags(const QSGNode* self) {
	QSGNode::Flags _ret = self->flags();
	return static_cast<int>(_ret);
}

void QSGNode_setFlag(QSGNode* self, int param1) {
	self->setFlag(static_cast<QSGNode::Flag>(param1));
}

void QSGNode_setFlags(QSGNode* self, int param1) {
	self->setFlags(static_cast<QSGNode::Flags>(param1));
}

void QSGNode_preprocess(QSGNode* self) {
	self->preprocess();
}

void QSGNode_setFlag2(QSGNode* self, int param1, bool param2) {
	self->setFlag(static_cast<QSGNode::Flag>(param1), param2);
}

void QSGNode_setFlags2(QSGNode* self, int param1, bool param2) {
	self->setFlags(static_cast<QSGNode::Flags>(param1), param2);
}

bool QSGNode_override_virtual_isSubtreeBlocked(void* self, intptr_t slot) {
	MiqtVirtualQSGNode* self_cast = dynamic_cast<MiqtVirtualQSGNode*>( (QSGNode*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__isSubtreeBlocked = slot;
	return true;
}

bool QSGNode_virtualbase_isSubtreeBlocked(const void* self) {
	return static_cast<const MiqtVirtualQSGNode*>(self)->QSGNode::isSubtreeBlocked();
}

bool QSGNode_override_virtual_preprocess(void* self, intptr_t slot) {
	MiqtVirtualQSGNode* self_cast = dynamic_cast<MiqtVirtualQSGNode*>( (QSGNode*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__preprocess = slot;
	return true;
}

void QSGNode_virtualbase_preprocess(void* self) {
	static_cast<MiqtVirtualQSGNode*>(self)->QSGNode::preprocess();
}

void QSGNode_delete(QSGNode* self) {
	delete self;
}

void QSGBasicGeometryNode_virtbase(QSGBasicGeometryNode* src, QSGNode** outptr_QSGNode) {
	*outptr_QSGNode = static_cast<QSGNode*>(src);
}

void QSGBasicGeometryNode_setGeometry(QSGBasicGeometryNode* self, QSGGeometry* geometry) {
	self->setGeometry(geometry);
}

QSGGeometry* QSGBasicGeometryNode_geometry(const QSGBasicGeometryNode* self) {
	return (QSGGeometry*) self->geometry();
}

QSGGeometry* QSGBasicGeometryNode_geometry2(QSGBasicGeometryNode* self) {
	return self->geometry();
}

QMatrix4x4* QSGBasicGeometryNode_matrix(const QSGBasicGeometryNode* self) {
	return (QMatrix4x4*) self->matrix();
}

QSGClipNode* QSGBasicGeometryNode_clipList(const QSGBasicGeometryNode* self) {
	return (QSGClipNode*) self->clipList();
}

void QSGBasicGeometryNode_setRendererMatrix(QSGBasicGeometryNode* self, QMatrix4x4* m) {
	self->setRendererMatrix(m);
}

void QSGBasicGeometryNode_setRendererClipList(QSGBasicGeometryNode* self, QSGClipNode* c) {
	self->setRendererClipList(c);
}

void QSGBasicGeometryNode_delete(QSGBasicGeometryNode* self) {
	delete self;
}

class MiqtVirtualQSGGeometryNode final : public QSGGeometryNode {
public:

	MiqtVirtualQSGGeometryNode(): QSGGeometryNode() {}

	virtual ~MiqtVirtualQSGGeometryNode() override = default;

	// cgo.Handle value for overwritten implementation
	intptr_t handle__isSubtreeBlocked = 0;

	// Subclass to allow providing a Go implementation
	virtual bool isSubtreeBlocked() const override {
		if (handle__isSubtreeBlocked == 0) {
			return QSGGeometryNode::isSubtreeBlocked();
		}

		bool callback_return_value = miqt_exec_callback_QSGGeometryNode_isSubtreeBlocked(this, handle__isSubtreeBlocked);
		return callback_return_value;
	}

	friend bool QSGGeometryNode_virtualbase_isSubtreeBlocked(const void* self);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__preprocess = 0;

	// Subclass to allow providing a Go implementation
	virtual void preprocess() override {
		if (handle__preprocess == 0) {
			QSGGeometryNode::preprocess();
			return;
		}

		miqt_exec_callback_QSGGeometryNode_preprocess(this, handle__preprocess);

	}

	friend void QSGGeometryNode_virtualbase_preprocess(void* self);

};

QSGGeometryNode* QSGGeometryNode_new() {
	return new (std::nothrow) MiqtVirtualQSGGeometryNode();
}

void QSGGeometryNode_virtbase(QSGGeometryNode* src, QSGBasicGeometryNode** outptr_QSGBasicGeometryNode) {
	*outptr_QSGBasicGeometryNode = static_cast<QSGBasicGeometryNode*>(src);
}

void QSGGeometryNode_setMaterial(QSGGeometryNode* self, QSGMaterial* material) {
	self->setMaterial(material);
}

QSGMaterial* QSGGeometryNode_material(const QSGGeometryNode* self) {
	return self->material();
}

void QSGGeometryNode_setOpaqueMaterial(QSGGeometryNode* self, QSGMaterial* material) {
	self->setOpaqueMaterial(material);
}

QSGMaterial* QSGGeometryNode_opaqueMaterial(const QSGGeometryNode* self) {
	return self->opaqueMaterial();
}

QSGMaterial* QSGGeometryNode_activeMaterial(const QSGGeometryNode* self) {
	return self->activeMaterial();
}

void QSGGeometryNode_setRenderOrder(QSGGeometryNode* self, int order) {
	self->setRenderOrder(static_cast<int>(order));
}

int QSGGeometryNode_renderOrder(const QSGGeometryNode* self) {
	return self->renderOrder();
}

void QSGGeometryNode_setInheritedOpacity(QSGGeometryNode* self, double opacity) {
	self->setInheritedOpacity(static_cast<qreal>(opacity));
}

double QSGGeometryNode_inheritedOpacity(const QSGGeometryNode* self) {
	qreal _ret = self->inheritedOpacity();
	return static_cast<double>(_ret);
}

bool QSGGeometryNode_override_virtual_isSubtreeBlocked(void* self, intptr_t slot) {
	MiqtVirtualQSGGeometryNode* self_cast = dynamic_cast<MiqtVirtualQSGGeometryNode*>( (QSGGeometryNode*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__isSubtreeBlocked = slot;
	return true;
}

bool QSGGeometryNode_virtualbase_isSubtreeBlocked(const void* self) {
	return static_cast<const MiqtVirtualQSGGeometryNode*>(self)->QSGGeometryNode::isSubtreeBlocked();
}

bool QSGGeometryNode_override_virtual_preprocess(void* self, intptr_t slot) {
	MiqtVirtualQSGGeometryNode* self_cast = dynamic_cast<MiqtVirtualQSGGeometryNode*>( (QSGGeometryNode*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__preprocess = slot;
	return true;
}

void QSGGeometryNode_virtualbase_preprocess(void* self) {
	static_cast<MiqtVirtualQSGGeometryNode*>(self)->QSGGeometryNode::preprocess();
}

void QSGGeometryNode_delete(QSGGeometryNode* self) {
	delete self;
}

class MiqtVirtualQSGClipNode final : public QSGClipNode {
public:

	MiqtVirtualQSGClipNode(): QSGClipNode() {}

	virtual ~MiqtVirtualQSGClipNode() override = default;

	// cgo.Handle value for overwritten implementation
	intptr_t handle__isSubtreeBlocked = 0;

	// Subclass to allow providing a Go implementation
	virtual bool isSubtreeBlocked() const override {
		if (handle__isSubtreeBlocked == 0) {
			return QSGClipNode::isSubtreeBlocked();
		}

		bool callback_return_value = miqt_exec_callback_QSGClipNode_isSubtreeBlocked(this, handle__isSubtreeBlocked);
		return callback_return_value;
	}

	friend bool QSGClipNode_virtualbase_isSubtreeBlocked(const void* self);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__preprocess = 0;

	// Subclass to allow providing a Go implementation
	virtual void preprocess() override {
		if (handle__preprocess == 0) {
			QSGClipNode::preprocess();
			return;
		}

		miqt_exec_callback_QSGClipNode_preprocess(this, handle__preprocess);

	}

	friend void QSGClipNode_virtualbase_preprocess(void* self);

};

QSGClipNode* QSGClipNode_new() {
	return new (std::nothrow) MiqtVirtualQSGClipNode();
}

void QSGClipNode_virtbase(QSGClipNode* src, QSGBasicGeometryNode** outptr_QSGBasicGeometryNode) {
	*outptr_QSGBasicGeometryNode = static_cast<QSGBasicGeometryNode*>(src);
}

void QSGClipNode_setIsRectangular(QSGClipNode* self, bool rectHint) {
	self->setIsRectangular(rectHint);
}

bool QSGClipNode_isRectangular(const QSGClipNode* self) {
	return self->isRectangular();
}

void QSGClipNode_setClipRect(QSGClipNode* self, QRectF* clipRect) {
	self->setClipRect(*clipRect);
}

QRectF* QSGClipNode_clipRect(const QSGClipNode* self) {
	return new QRectF(self->clipRect());
}

bool QSGClipNode_override_virtual_isSubtreeBlocked(void* self, intptr_t slot) {
	MiqtVirtualQSGClipNode* self_cast = dynamic_cast<MiqtVirtualQSGClipNode*>( (QSGClipNode*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__isSubtreeBlocked = slot;
	return true;
}

bool QSGClipNode_virtualbase_isSubtreeBlocked(const void* self) {
	return static_cast<const MiqtVirtualQSGClipNode*>(self)->QSGClipNode::isSubtreeBlocked();
}

bool QSGClipNode_override_virtual_preprocess(void* self, intptr_t slot) {
	MiqtVirtualQSGClipNode* self_cast = dynamic_cast<MiqtVirtualQSGClipNode*>( (QSGClipNode*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__preprocess = slot;
	return true;
}

void QSGClipNode_virtualbase_preprocess(void* self) {
	static_cast<MiqtVirtualQSGClipNode*>(self)->QSGClipNode::preprocess();
}

void QSGClipNode_delete(QSGClipNode* self) {
	delete self;
}

class MiqtVirtualQSGTransformNode final : public QSGTransformNode {
public:

	MiqtVirtualQSGTransformNode(): QSGTransformNode() {}

	virtual ~MiqtVirtualQSGTransformNode() override = default;

	// cgo.Handle value for overwritten implementation
	intptr_t handle__isSubtreeBlocked = 0;

	// Subclass to allow providing a Go implementation
	virtual bool isSubtreeBlocked() const override {
		if (handle__isSubtreeBlocked == 0) {
			return QSGTransformNode::isSubtreeBlocked();
		}

		bool callback_return_value = miqt_exec_callback_QSGTransformNode_isSubtreeBlocked(this, handle__isSubtreeBlocked);
		return callback_return_value;
	}

	friend bool QSGTransformNode_virtualbase_isSubtreeBlocked(const void* self);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__preprocess = 0;

	// Subclass to allow providing a Go implementation
	virtual void preprocess() override {
		if (handle__preprocess == 0) {
			QSGTransformNode::preprocess();
			return;
		}

		miqt_exec_callback_QSGTransformNode_preprocess(this, handle__preprocess);

	}

	friend void QSGTransformNode_virtualbase_preprocess(void* self);

};

QSGTransformNode* QSGTransformNode_new() {
	return new (std::nothrow) MiqtVirtualQSGTransformNode();
}

void QSGTransformNode_virtbase(QSGTransformNode* src, QSGNode** outptr_QSGNode) {
	*outptr_QSGNode = static_cast<QSGNode*>(src);
}

void QSGTransformNode_setMatrix(QSGTransformNode* self, QMatrix4x4* matrix) {
	self->setMatrix(*matrix);
}

QMatrix4x4* QSGTransformNode_matrix(const QSGTransformNode* self) {
	const QMatrix4x4& _ret = self->matrix();
	// Cast returned reference into pointer
	return const_cast<QMatrix4x4*>(&_ret);
}

void QSGTransformNode_setCombinedMatrix(QSGTransformNode* self, QMatrix4x4* matrix) {
	self->setCombinedMatrix(*matrix);
}

QMatrix4x4* QSGTransformNode_combinedMatrix(const QSGTransformNode* self) {
	const QMatrix4x4& _ret = self->combinedMatrix();
	// Cast returned reference into pointer
	return const_cast<QMatrix4x4*>(&_ret);
}

bool QSGTransformNode_override_virtual_isSubtreeBlocked(void* self, intptr_t slot) {
	MiqtVirtualQSGTransformNode* self_cast = dynamic_cast<MiqtVirtualQSGTransformNode*>( (QSGTransformNode*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__isSubtreeBlocked = slot;
	return true;
}

bool QSGTransformNode_virtualbase_isSubtreeBlocked(const void* self) {
	return static_cast<const MiqtVirtualQSGTransformNode*>(self)->QSGTransformNode::isSubtreeBlocked();
}

bool QSGTransformNode_override_virtual_preprocess(void* self, intptr_t slot) {
	MiqtVirtualQSGTransformNode* self_cast = dynamic_cast<MiqtVirtualQSGTransformNode*>( (QSGTransformNode*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__preprocess = slot;
	return true;
}

void QSGTransformNode_virtualbase_preprocess(void* self) {
	static_cast<MiqtVirtualQSGTransformNode*>(self)->QSGTransformNode::preprocess();
}

void QSGTransformNode_delete(QSGTransformNode* self) {
	delete self;
}

class MiqtVirtualQSGRootNode final : public QSGRootNode {
public:

	MiqtVirtualQSGRootNode(): QSGRootNode() {}

	virtual ~MiqtVirtualQSGRootNode() override = default;

	// cgo.Handle value for overwritten implementation
	intptr_t handle__isSubtreeBlocked = 0;

	// Subclass to allow providing a Go implementation
	virtual bool isSubtreeBlocked() const override {
		if (handle__isSubtreeBlocked == 0) {
			return QSGRootNode::isSubtreeBlocked();
		}

		bool callback_return_value = miqt_exec_callback_QSGRootNode_isSubtreeBlocked(this, handle__isSubtreeBlocked);
		return callback_return_value;
	}

	friend bool QSGRootNode_virtualbase_isSubtreeBlocked(const void* self);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__preprocess = 0;

	// Subclass to allow providing a Go implementation
	virtual void preprocess() override {
		if (handle__preprocess == 0) {
			QSGRootNode::preprocess();
			return;
		}

		miqt_exec_callback_QSGRootNode_preprocess(this, handle__preprocess);

	}

	friend void QSGRootNode_virtualbase_preprocess(void* self);

};

QSGRootNode* QSGRootNode_new() {
	return new (std::nothrow) MiqtVirtualQSGRootNode();
}

void QSGRootNode_virtbase(QSGRootNode* src, QSGNode** outptr_QSGNode) {
	*outptr_QSGNode = static_cast<QSGNode*>(src);
}

bool QSGRootNode_override_virtual_isSubtreeBlocked(void* self, intptr_t slot) {
	MiqtVirtualQSGRootNode* self_cast = dynamic_cast<MiqtVirtualQSGRootNode*>( (QSGRootNode*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__isSubtreeBlocked = slot;
	return true;
}

bool QSGRootNode_virtualbase_isSubtreeBlocked(const void* self) {
	return static_cast<const MiqtVirtualQSGRootNode*>(self)->QSGRootNode::isSubtreeBlocked();
}

bool QSGRootNode_override_virtual_preprocess(void* self, intptr_t slot) {
	MiqtVirtualQSGRootNode* self_cast = dynamic_cast<MiqtVirtualQSGRootNode*>( (QSGRootNode*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__preprocess = slot;
	return true;
}

void QSGRootNode_virtualbase_preprocess(void* self) {
	static_cast<MiqtVirtualQSGRootNode*>(self)->QSGRootNode::preprocess();
}

void QSGRootNode_delete(QSGRootNode* self) {
	delete self;
}

class MiqtVirtualQSGOpacityNode final : public QSGOpacityNode {
public:

	MiqtVirtualQSGOpacityNode(): QSGOpacityNode() {}

	virtual ~MiqtVirtualQSGOpacityNode() override = default;

	// cgo.Handle value for overwritten implementation
	intptr_t handle__isSubtreeBlocked = 0;

	// Subclass to allow providing a Go implementation
	virtual bool isSubtreeBlocked() const override {
		if (handle__isSubtreeBlocked == 0) {
			return QSGOpacityNode::isSubtreeBlocked();
		}

		bool callback_return_value = miqt_exec_callback_QSGOpacityNode_isSubtreeBlocked(this, handle__isSubtreeBlocked);
		return callback_return_value;
	}

	friend bool QSGOpacityNode_virtualbase_isSubtreeBlocked(const void* self);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__preprocess = 0;

	// Subclass to allow providing a Go implementation
	virtual void preprocess() override {
		if (handle__preprocess == 0) {
			QSGOpacityNode::preprocess();
			return;
		}

		miqt_exec_callback_QSGOpacityNode_preprocess(this, handle__preprocess);

	}

	friend void QSGOpacityNode_virtualbase_preprocess(void* self);

};

QSGOpacityNode* QSGOpacityNode_new() {
	return new (std::nothrow) MiqtVirtualQSGOpacityNode();
}

void QSGOpacityNode_virtbase(QSGOpacityNode* src, QSGNode** outptr_QSGNode) {
	*outptr_QSGNode = static_cast<QSGNode*>(src);
}

void QSGOpacityNode_setOpacity(QSGOpacityNode* self, double opacity) {
	self->setOpacity(static_cast<qreal>(opacity));
}

double QSGOpacityNode_opacity(const QSGOpacityNode* self) {
	qreal _ret = self->opacity();
	return static_cast<double>(_ret);
}

void QSGOpacityNode_setCombinedOpacity(QSGOpacityNode* self, double opacity) {
	self->setCombinedOpacity(static_cast<qreal>(opacity));
}

double QSGOpacityNode_combinedOpacity(const QSGOpacityNode* self) {
	qreal _ret = self->combinedOpacity();
	return static_cast<double>(_ret);
}

bool QSGOpacityNode_isSubtreeBlocked(const QSGOpacityNode* self) {
	return self->isSubtreeBlocked();
}

bool QSGOpacityNode_override_virtual_isSubtreeBlocked(void* self, intptr_t slot) {
	MiqtVirtualQSGOpacityNode* self_cast = dynamic_cast<MiqtVirtualQSGOpacityNode*>( (QSGOpacityNode*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__isSubtreeBlocked = slot;
	return true;
}

bool QSGOpacityNode_virtualbase_isSubtreeBlocked(const void* self) {
	return static_cast<const MiqtVirtualQSGOpacityNode*>(self)->QSGOpacityNode::isSubtreeBlocked();
}

bool QSGOpacityNode_override_virtual_preprocess(void* self, intptr_t slot) {
	MiqtVirtualQSGOpacityNode* self_cast = dynamic_cast<MiqtVirtualQSGOpacityNode*>( (QSGOpacityNode*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__preprocess = slot;
	return true;
}

void QSGOpacityNode_virtualbase_preprocess(void* self) {
	static_cast<MiqtVirtualQSGOpacityNode*>(self)->QSGOpacityNode::preprocess();
}

void QSGOpacityNode_delete(QSGOpacityNode* self) {
	delete self;
}

class MiqtVirtualQSGNodeVisitor final : public QSGNodeVisitor {
public:

	MiqtVirtualQSGNodeVisitor(): QSGNodeVisitor() {}

	virtual ~MiqtVirtualQSGNodeVisitor() override = default;

	// cgo.Handle value for overwritten implementation
	intptr_t handle__enterTransformNode = 0;

	// Subclass to allow providing a Go implementation
	virtual void enterTransformNode(QSGTransformNode* param1) override {
		if (handle__enterTransformNode == 0) {
			QSGNodeVisitor::enterTransformNode(param1);
			return;
		}

		QSGTransformNode* sigval1 = param1;
		miqt_exec_callback_QSGNodeVisitor_enterTransformNode(this, handle__enterTransformNode, sigval1);

	}

	friend void QSGNodeVisitor_virtualbase_enterTransformNode(void* self, QSGTransformNode* param1);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__leaveTransformNode = 0;

	// Subclass to allow providing a Go implementation
	virtual void leaveTransformNode(QSGTransformNode* param1) override {
		if (handle__leaveTransformNode == 0) {
			QSGNodeVisitor::leaveTransformNode(param1);
			return;
		}

		QSGTransformNode* sigval1 = param1;
		miqt_exec_callback_QSGNodeVisitor_leaveTransformNode(this, handle__leaveTransformNode, sigval1);

	}

	friend void QSGNodeVisitor_virtualbase_leaveTransformNode(void* self, QSGTransformNode* param1);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__enterClipNode = 0;

	// Subclass to allow providing a Go implementation
	virtual void enterClipNode(QSGClipNode* param1) override {
		if (handle__enterClipNode == 0) {
			QSGNodeVisitor::enterClipNode(param1);
			return;
		}

		QSGClipNode* sigval1 = param1;
		miqt_exec_callback_QSGNodeVisitor_enterClipNode(this, handle__enterClipNode, sigval1);

	}

	friend void QSGNodeVisitor_virtualbase_enterClipNode(void* self, QSGClipNode* param1);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__leaveClipNode = 0;

	// Subclass to allow providing a Go implementation
	virtual void leaveClipNode(QSGClipNode* param1) override {
		if (handle__leaveClipNode == 0) {
			QSGNodeVisitor::leaveClipNode(param1);
			return;
		}

		QSGClipNode* sigval1 = param1;
		miqt_exec_callback_QSGNodeVisitor_leaveClipNode(this, handle__leaveClipNode, sigval1);

	}

	friend void QSGNodeVisitor_virtualbase_leaveClipNode(void* self, QSGClipNode* param1);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__enterGeometryNode = 0;

	// Subclass to allow providing a Go implementation
	virtual void enterGeometryNode(QSGGeometryNode* param1) override {
		if (handle__enterGeometryNode == 0) {
			QSGNodeVisitor::enterGeometryNode(param1);
			return;
		}

		QSGGeometryNode* sigval1 = param1;
		miqt_exec_callback_QSGNodeVisitor_enterGeometryNode(this, handle__enterGeometryNode, sigval1);

	}

	friend void QSGNodeVisitor_virtualbase_enterGeometryNode(void* self, QSGGeometryNode* param1);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__leaveGeometryNode = 0;

	// Subclass to allow providing a Go implementation
	virtual void leaveGeometryNode(QSGGeometryNode* param1) override {
		if (handle__leaveGeometryNode == 0) {
			QSGNodeVisitor::leaveGeometryNode(param1);
			return;
		}

		QSGGeometryNode* sigval1 = param1;
		miqt_exec_callback_QSGNodeVisitor_leaveGeometryNode(this, handle__leaveGeometryNode, sigval1);

	}

	friend void QSGNodeVisitor_virtualbase_leaveGeometryNode(void* self, QSGGeometryNode* param1);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__enterOpacityNode = 0;

	// Subclass to allow providing a Go implementation
	virtual void enterOpacityNode(QSGOpacityNode* param1) override {
		if (handle__enterOpacityNode == 0) {
			QSGNodeVisitor::enterOpacityNode(param1);
			return;
		}

		QSGOpacityNode* sigval1 = param1;
		miqt_exec_callback_QSGNodeVisitor_enterOpacityNode(this, handle__enterOpacityNode, sigval1);

	}

	friend void QSGNodeVisitor_virtualbase_enterOpacityNode(void* self, QSGOpacityNode* param1);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__leaveOpacityNode = 0;

	// Subclass to allow providing a Go implementation
	virtual void leaveOpacityNode(QSGOpacityNode* param1) override {
		if (handle__leaveOpacityNode == 0) {
			QSGNodeVisitor::leaveOpacityNode(param1);
			return;
		}

		QSGOpacityNode* sigval1 = param1;
		miqt_exec_callback_QSGNodeVisitor_leaveOpacityNode(this, handle__leaveOpacityNode, sigval1);

	}

	friend void QSGNodeVisitor_virtualbase_leaveOpacityNode(void* self, QSGOpacityNode* param1);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__visitNode = 0;

	// Subclass to allow providing a Go implementation
	virtual void visitNode(QSGNode* n) override {
		if (handle__visitNode == 0) {
			QSGNodeVisitor::visitNode(n);
			return;
		}

		QSGNode* sigval1 = n;
		miqt_exec_callback_QSGNodeVisitor_visitNode(this, handle__visitNode, sigval1);

	}

	friend void QSGNodeVisitor_virtualbase_visitNode(void* self, QSGNode* n);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__visitChildren = 0;

	// Subclass to allow providing a Go implementation
	virtual void visitChildren(QSGNode* n) override {
		if (handle__visitChildren == 0) {
			QSGNodeVisitor::visitChildren(n);
			return;
		}

		QSGNode* sigval1 = n;
		miqt_exec_callback_QSGNodeVisitor_visitChildren(this, handle__visitChildren, sigval1);

	}

	friend void QSGNodeVisitor_virtualbase_visitChildren(void* self, QSGNode* n);

};

QSGNodeVisitor* QSGNodeVisitor_new() {
	return new (std::nothrow) MiqtVirtualQSGNodeVisitor();
}

void QSGNodeVisitor_operatorAssign(QSGNodeVisitor* self, QSGNodeVisitor* param1) {
	self->operator=(*param1);
}

bool QSGNodeVisitor_override_virtual_enterTransformNode(void* self, intptr_t slot) {
	MiqtVirtualQSGNodeVisitor* self_cast = dynamic_cast<MiqtVirtualQSGNodeVisitor*>( (QSGNodeVisitor*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__enterTransformNode = slot;
	return true;
}

void QSGNodeVisitor_virtualbase_enterTransformNode(void* self, QSGTransformNode* param1) {
	static_cast<MiqtVirtualQSGNodeVisitor*>(self)->QSGNodeVisitor::enterTransformNode(param1);
}

bool QSGNodeVisitor_override_virtual_leaveTransformNode(void* self, intptr_t slot) {
	MiqtVirtualQSGNodeVisitor* self_cast = dynamic_cast<MiqtVirtualQSGNodeVisitor*>( (QSGNodeVisitor*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__leaveTransformNode = slot;
	return true;
}

void QSGNodeVisitor_virtualbase_leaveTransformNode(void* self, QSGTransformNode* param1) {
	static_cast<MiqtVirtualQSGNodeVisitor*>(self)->QSGNodeVisitor::leaveTransformNode(param1);
}

bool QSGNodeVisitor_override_virtual_enterClipNode(void* self, intptr_t slot) {
	MiqtVirtualQSGNodeVisitor* self_cast = dynamic_cast<MiqtVirtualQSGNodeVisitor*>( (QSGNodeVisitor*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__enterClipNode = slot;
	return true;
}

void QSGNodeVisitor_virtualbase_enterClipNode(void* self, QSGClipNode* param1) {
	static_cast<MiqtVirtualQSGNodeVisitor*>(self)->QSGNodeVisitor::enterClipNode(param1);
}

bool QSGNodeVisitor_override_virtual_leaveClipNode(void* self, intptr_t slot) {
	MiqtVirtualQSGNodeVisitor* self_cast = dynamic_cast<MiqtVirtualQSGNodeVisitor*>( (QSGNodeVisitor*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__leaveClipNode = slot;
	return true;
}

void QSGNodeVisitor_virtualbase_leaveClipNode(void* self, QSGClipNode* param1) {
	static_cast<MiqtVirtualQSGNodeVisitor*>(self)->QSGNodeVisitor::leaveClipNode(param1);
}

bool QSGNodeVisitor_override_virtual_enterGeometryNode(void* self, intptr_t slot) {
	MiqtVirtualQSGNodeVisitor* self_cast = dynamic_cast<MiqtVirtualQSGNodeVisitor*>( (QSGNodeVisitor*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__enterGeometryNode = slot;
	return true;
}

void QSGNodeVisitor_virtualbase_enterGeometryNode(void* self, QSGGeometryNode* param1) {
	static_cast<MiqtVirtualQSGNodeVisitor*>(self)->QSGNodeVisitor::enterGeometryNode(param1);
}

bool QSGNodeVisitor_override_virtual_leaveGeometryNode(void* self, intptr_t slot) {
	MiqtVirtualQSGNodeVisitor* self_cast = dynamic_cast<MiqtVirtualQSGNodeVisitor*>( (QSGNodeVisitor*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__leaveGeometryNode = slot;
	return true;
}

void QSGNodeVisitor_virtualbase_leaveGeometryNode(void* self, QSGGeometryNode* param1) {
	static_cast<MiqtVirtualQSGNodeVisitor*>(self)->QSGNodeVisitor::leaveGeometryNode(param1);
}

bool QSGNodeVisitor_override_virtual_enterOpacityNode(void* self, intptr_t slot) {
	MiqtVirtualQSGNodeVisitor* self_cast = dynamic_cast<MiqtVirtualQSGNodeVisitor*>( (QSGNodeVisitor*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__enterOpacityNode = slot;
	return true;
}

void QSGNodeVisitor_virtualbase_enterOpacityNode(void* self, QSGOpacityNode* param1) {
	static_cast<MiqtVirtualQSGNodeVisitor*>(self)->QSGNodeVisitor::enterOpacityNode(param1);
}

bool QSGNodeVisitor_override_virtual_leaveOpacityNode(void* self, intptr_t slot) {
	MiqtVirtualQSGNodeVisitor* self_cast = dynamic_cast<MiqtVirtualQSGNodeVisitor*>( (QSGNodeVisitor*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__leaveOpacityNode = slot;
	return true;
}

void QSGNodeVisitor_virtualbase_leaveOpacityNode(void* self, QSGOpacityNode* param1) {
	static_cast<MiqtVirtualQSGNodeVisitor*>(self)->QSGNodeVisitor::leaveOpacityNode(param1);
}

bool QSGNodeVisitor_override_virtual_visitNode(void* self, intptr_t slot) {
	MiqtVirtualQSGNodeVisitor* self_cast = dynamic_cast<MiqtVirtualQSGNodeVisitor*>( (QSGNodeVisitor*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__visitNode = slot;
	return true;
}

void QSGNodeVisitor_virtualbase_visitNode(void* self, QSGNode* n) {
	static_cast<MiqtVirtualQSGNodeVisitor*>(self)->QSGNodeVisitor::visitNode(n);
}

bool QSGNodeVisitor_override_virtual_visitChildren(void* self, intptr_t slot) {
	MiqtVirtualQSGNodeVisitor* self_cast = dynamic_cast<MiqtVirtualQSGNodeVisitor*>( (QSGNodeVisitor*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__visitChildren = slot;
	return true;
}

void QSGNodeVisitor_virtualbase_visitChildren(void* self, QSGNode* n) {
	static_cast<MiqtVirtualQSGNodeVisitor*>(self)->QSGNodeVisitor::visitChildren(n);
}

void QSGNodeVisitor_delete(QSGNodeVisitor* self) {
	delete self;
}

