package request

import "mime/multipart"

type BindFile struct {
	Title    string                `json:"title" form:"title" binding:"required"`
	Category string                `json:"category" form:"category" binding:"required"`
	File     *multipart.FileHeader `json:"file" form:"file" binding:"required"`
}
