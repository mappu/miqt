#include <QSGMaterial>
#include <QSGMaterialShader>
#include <QSGOpaqueTextureMaterial>
#include <QSGTexture>
#include <QSGTextureMaterial>
#include <new>
#include <qsgtexturematerial.h>
#include "gen_qsgtexturematerial.h"

#ifdef __cplusplus
extern "C" {
#endif

QSGMaterialType* miqt_exec_callback_QSGOpaqueTextureMaterial_type(const QSGOpaqueTextureMaterial*, intptr_t);
QSGMaterialShader* miqt_exec_callback_QSGOpaqueTextureMaterial_createShader(const QSGOpaqueTextureMaterial*, intptr_t, int);
int miqt_exec_callback_QSGOpaqueTextureMaterial_compare(const QSGOpaqueTextureMaterial*, intptr_t, QSGMaterial*);
QSGMaterialType* miqt_exec_callback_QSGTextureMaterial_type(const QSGTextureMaterial*, intptr_t);
QSGMaterialShader* miqt_exec_callback_QSGTextureMaterial_createShader(const QSGTextureMaterial*, intptr_t, int);
int miqt_exec_callback_QSGTextureMaterial_compare(const QSGTextureMaterial*, intptr_t, QSGMaterial*);
#ifdef __cplusplus
} /* extern C */
#endif

class MiqtVirtualQSGOpaqueTextureMaterial final : public QSGOpaqueTextureMaterial {
public:

	MiqtVirtualQSGOpaqueTextureMaterial(): QSGOpaqueTextureMaterial() {}

	virtual ~MiqtVirtualQSGOpaqueTextureMaterial() override = default;

	// cgo.Handle value for overwritten implementation
	intptr_t handle__type = 0;

	// Subclass to allow providing a Go implementation
	virtual QSGMaterialType* type() const override {
		if (handle__type == 0) {
			return QSGOpaqueTextureMaterial::type();
		}

		QSGMaterialType* callback_return_value = miqt_exec_callback_QSGOpaqueTextureMaterial_type(this, handle__type);
		return callback_return_value;
	}

	friend QSGMaterialType* QSGOpaqueTextureMaterial_virtualbase_type(const void* self);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__createShader = 0;

	// Subclass to allow providing a Go implementation
	virtual QSGMaterialShader* createShader(QSGRendererInterface::RenderMode renderMode) const override {
		if (handle__createShader == 0) {
			return QSGOpaqueTextureMaterial::createShader(renderMode);
		}

		QSGRendererInterface::RenderMode renderMode_ret = renderMode;
		int sigval1 = static_cast<int>(renderMode_ret);
		QSGMaterialShader* callback_return_value = miqt_exec_callback_QSGOpaqueTextureMaterial_createShader(this, handle__createShader, sigval1);
		return callback_return_value;
	}

	friend QSGMaterialShader* QSGOpaqueTextureMaterial_virtualbase_createShader(const void* self, int renderMode);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__compare = 0;

	// Subclass to allow providing a Go implementation
	virtual int compare(const QSGMaterial* other) const override {
		if (handle__compare == 0) {
			return QSGOpaqueTextureMaterial::compare(other);
		}

		QSGMaterial* sigval1 = (QSGMaterial*) other;
		int callback_return_value = miqt_exec_callback_QSGOpaqueTextureMaterial_compare(this, handle__compare, sigval1);
		return static_cast<int>(callback_return_value);
	}

	friend int QSGOpaqueTextureMaterial_virtualbase_compare(const void* self, QSGMaterial* other);

};

QSGOpaqueTextureMaterial* QSGOpaqueTextureMaterial_new() {
	return new (std::nothrow) MiqtVirtualQSGOpaqueTextureMaterial();
}

void QSGOpaqueTextureMaterial_virtbase(QSGOpaqueTextureMaterial* src, QSGMaterial** outptr_QSGMaterial) {
	*outptr_QSGMaterial = static_cast<QSGMaterial*>(src);
}

QSGMaterialType* QSGOpaqueTextureMaterial_type(const QSGOpaqueTextureMaterial* self) {
	return self->type();
}

QSGMaterialShader* QSGOpaqueTextureMaterial_createShader(const QSGOpaqueTextureMaterial* self, int renderMode) {
	return self->createShader(static_cast<QSGRendererInterface::RenderMode>(renderMode));
}

int QSGOpaqueTextureMaterial_compare(const QSGOpaqueTextureMaterial* self, QSGMaterial* other) {
	return self->compare(other);
}

void QSGOpaqueTextureMaterial_setTexture(QSGOpaqueTextureMaterial* self, QSGTexture* texture) {
	self->setTexture(texture);
}

QSGTexture* QSGOpaqueTextureMaterial_texture(const QSGOpaqueTextureMaterial* self) {
	return self->texture();
}

void QSGOpaqueTextureMaterial_setMipmapFiltering(QSGOpaqueTextureMaterial* self, int filteringType) {
	self->setMipmapFiltering(static_cast<QSGTexture::Filtering>(filteringType));
}

int QSGOpaqueTextureMaterial_mipmapFiltering(const QSGOpaqueTextureMaterial* self) {
	QSGTexture::Filtering _ret = self->mipmapFiltering();
	return static_cast<int>(_ret);
}

void QSGOpaqueTextureMaterial_setFiltering(QSGOpaqueTextureMaterial* self, int filteringType) {
	self->setFiltering(static_cast<QSGTexture::Filtering>(filteringType));
}

int QSGOpaqueTextureMaterial_filtering(const QSGOpaqueTextureMaterial* self) {
	QSGTexture::Filtering _ret = self->filtering();
	return static_cast<int>(_ret);
}

void QSGOpaqueTextureMaterial_setHorizontalWrapMode(QSGOpaqueTextureMaterial* self, int mode) {
	self->setHorizontalWrapMode(static_cast<QSGTexture::WrapMode>(mode));
}

int QSGOpaqueTextureMaterial_horizontalWrapMode(const QSGOpaqueTextureMaterial* self) {
	QSGTexture::WrapMode _ret = self->horizontalWrapMode();
	return static_cast<int>(_ret);
}

void QSGOpaqueTextureMaterial_setVerticalWrapMode(QSGOpaqueTextureMaterial* self, int mode) {
	self->setVerticalWrapMode(static_cast<QSGTexture::WrapMode>(mode));
}

int QSGOpaqueTextureMaterial_verticalWrapMode(const QSGOpaqueTextureMaterial* self) {
	QSGTexture::WrapMode _ret = self->verticalWrapMode();
	return static_cast<int>(_ret);
}

void QSGOpaqueTextureMaterial_setAnisotropyLevel(QSGOpaqueTextureMaterial* self, int level) {
	self->setAnisotropyLevel(static_cast<QSGTexture::AnisotropyLevel>(level));
}

int QSGOpaqueTextureMaterial_anisotropyLevel(const QSGOpaqueTextureMaterial* self) {
	QSGTexture::AnisotropyLevel _ret = self->anisotropyLevel();
	return static_cast<int>(_ret);
}

bool QSGOpaqueTextureMaterial_override_virtual_type(void* self, intptr_t slot) {
	MiqtVirtualQSGOpaqueTextureMaterial* self_cast = dynamic_cast<MiqtVirtualQSGOpaqueTextureMaterial*>( (QSGOpaqueTextureMaterial*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__type = slot;
	return true;
}

QSGMaterialType* QSGOpaqueTextureMaterial_virtualbase_type(const void* self) {
	return static_cast<const MiqtVirtualQSGOpaqueTextureMaterial*>(self)->QSGOpaqueTextureMaterial::type();
}

bool QSGOpaqueTextureMaterial_override_virtual_createShader(void* self, intptr_t slot) {
	MiqtVirtualQSGOpaqueTextureMaterial* self_cast = dynamic_cast<MiqtVirtualQSGOpaqueTextureMaterial*>( (QSGOpaqueTextureMaterial*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__createShader = slot;
	return true;
}

QSGMaterialShader* QSGOpaqueTextureMaterial_virtualbase_createShader(const void* self, int renderMode) {
	return static_cast<const MiqtVirtualQSGOpaqueTextureMaterial*>(self)->QSGOpaqueTextureMaterial::createShader(static_cast<QSGRendererInterface::RenderMode>(renderMode));
}

bool QSGOpaqueTextureMaterial_override_virtual_compare(void* self, intptr_t slot) {
	MiqtVirtualQSGOpaqueTextureMaterial* self_cast = dynamic_cast<MiqtVirtualQSGOpaqueTextureMaterial*>( (QSGOpaqueTextureMaterial*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__compare = slot;
	return true;
}

int QSGOpaqueTextureMaterial_virtualbase_compare(const void* self, QSGMaterial* other) {
	return static_cast<const MiqtVirtualQSGOpaqueTextureMaterial*>(self)->QSGOpaqueTextureMaterial::compare(other);
}

void QSGOpaqueTextureMaterial_delete(QSGOpaqueTextureMaterial* self) {
	delete self;
}

class MiqtVirtualQSGTextureMaterial final : public QSGTextureMaterial {
public:

	MiqtVirtualQSGTextureMaterial(): QSGTextureMaterial() {}

	virtual ~MiqtVirtualQSGTextureMaterial() override = default;

	// cgo.Handle value for overwritten implementation
	intptr_t handle__type = 0;

	// Subclass to allow providing a Go implementation
	virtual QSGMaterialType* type() const override {
		if (handle__type == 0) {
			return QSGTextureMaterial::type();
		}

		QSGMaterialType* callback_return_value = miqt_exec_callback_QSGTextureMaterial_type(this, handle__type);
		return callback_return_value;
	}

	friend QSGMaterialType* QSGTextureMaterial_virtualbase_type(const void* self);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__createShader = 0;

	// Subclass to allow providing a Go implementation
	virtual QSGMaterialShader* createShader(QSGRendererInterface::RenderMode renderMode) const override {
		if (handle__createShader == 0) {
			return QSGTextureMaterial::createShader(renderMode);
		}

		QSGRendererInterface::RenderMode renderMode_ret = renderMode;
		int sigval1 = static_cast<int>(renderMode_ret);
		QSGMaterialShader* callback_return_value = miqt_exec_callback_QSGTextureMaterial_createShader(this, handle__createShader, sigval1);
		return callback_return_value;
	}

	friend QSGMaterialShader* QSGTextureMaterial_virtualbase_createShader(const void* self, int renderMode);

	// cgo.Handle value for overwritten implementation
	intptr_t handle__compare = 0;

	// Subclass to allow providing a Go implementation
	virtual int compare(const QSGMaterial* other) const override {
		if (handle__compare == 0) {
			return QSGTextureMaterial::compare(other);
		}

		QSGMaterial* sigval1 = (QSGMaterial*) other;
		int callback_return_value = miqt_exec_callback_QSGTextureMaterial_compare(this, handle__compare, sigval1);
		return static_cast<int>(callback_return_value);
	}

	friend int QSGTextureMaterial_virtualbase_compare(const void* self, QSGMaterial* other);

};

QSGTextureMaterial* QSGTextureMaterial_new() {
	return new (std::nothrow) MiqtVirtualQSGTextureMaterial();
}

void QSGTextureMaterial_virtbase(QSGTextureMaterial* src, QSGOpaqueTextureMaterial** outptr_QSGOpaqueTextureMaterial) {
	*outptr_QSGOpaqueTextureMaterial = static_cast<QSGOpaqueTextureMaterial*>(src);
}

QSGMaterialType* QSGTextureMaterial_type(const QSGTextureMaterial* self) {
	return self->type();
}

QSGMaterialShader* QSGTextureMaterial_createShader(const QSGTextureMaterial* self, int renderMode) {
	return self->createShader(static_cast<QSGRendererInterface::RenderMode>(renderMode));
}

bool QSGTextureMaterial_override_virtual_type(void* self, intptr_t slot) {
	MiqtVirtualQSGTextureMaterial* self_cast = dynamic_cast<MiqtVirtualQSGTextureMaterial*>( (QSGTextureMaterial*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__type = slot;
	return true;
}

QSGMaterialType* QSGTextureMaterial_virtualbase_type(const void* self) {
	return static_cast<const MiqtVirtualQSGTextureMaterial*>(self)->QSGTextureMaterial::type();
}

bool QSGTextureMaterial_override_virtual_createShader(void* self, intptr_t slot) {
	MiqtVirtualQSGTextureMaterial* self_cast = dynamic_cast<MiqtVirtualQSGTextureMaterial*>( (QSGTextureMaterial*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__createShader = slot;
	return true;
}

QSGMaterialShader* QSGTextureMaterial_virtualbase_createShader(const void* self, int renderMode) {
	return static_cast<const MiqtVirtualQSGTextureMaterial*>(self)->QSGTextureMaterial::createShader(static_cast<QSGRendererInterface::RenderMode>(renderMode));
}

bool QSGTextureMaterial_override_virtual_compare(void* self, intptr_t slot) {
	MiqtVirtualQSGTextureMaterial* self_cast = dynamic_cast<MiqtVirtualQSGTextureMaterial*>( (QSGTextureMaterial*)(self) );
	if (self_cast == nullptr) {
		return false;
	}

	self_cast->handle__compare = slot;
	return true;
}

int QSGTextureMaterial_virtualbase_compare(const void* self, QSGMaterial* other) {
	return static_cast<const MiqtVirtualQSGTextureMaterial*>(self)->QSGTextureMaterial::compare(other);
}

void QSGTextureMaterial_delete(QSGTextureMaterial* self) {
	delete self;
}

