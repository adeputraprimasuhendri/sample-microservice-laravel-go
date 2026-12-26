package mediafiles

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type uploadForm struct {
	File       *web.Upload `json:"file"`
	EntityType *string     `json:"entity_type"`
	EntityID   *int64      `json:"entity_id"`
	SortOrder  *int64      `json:"sort_order"`
}

func (f *uploadForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.File, rule.Required, rule.File),
		rule.Field(&f.EntityType, rule.Max(50)),
	)
}

func Upload(r *web.Request) *web.Response {
	form, err := r.Validate[uploadForm]()
	if err != nil {
		return web.Fail(err)
	}

	svc := services.From(r)

	ext := form.File.Extension()
	filename := uuid.New().String()
	if ext != "" {
		filename += "." + ext
	}
	datePath := time.Now().Format("2006/01/02")
	key := fmt.Sprintf("%s/%s", datePath, filename)

	if err := svc.EnsureBucket(r); err != nil {
		return web.Fail(err)
	}

	file, err := form.File.Open()
	if err != nil {
		return web.Fail(err)
	}
	defer file.Close()

	contentType := form.File.ContentType()

	if err := svc.Upload(r, key, file, contentType, form.File.Size); err != nil {
		return web.Fail(err)
	}

	media := models.MediaFile{
		Disk:         "rustfs",
		Bucket:       svc.Bucket,
		Path:         key,
		Filename:     filename,
		OriginalName: form.File.Name,
		MimeType:     contentType,
		Size:         form.File.Size,
		EntityType:   form.EntityType,
		EntityID:     form.EntityID,
	}
	if form.SortOrder != nil {
		media.SortOrder = *form.SortOrder
	}

	if err := model.Create(r, &media); err != nil {
		_ = svc.Delete(r, key)
		return web.Fail(err)
	}

	return web.JSON(media).WithStatus(201)
}
