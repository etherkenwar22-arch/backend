package dto

type CreateUsernameRequest struct {
	Username   string `json:"username" binding:"required"`
	Passphrase string `json:"passphrase" binding:"required"`
}
