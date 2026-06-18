// internal/models/user.go

package models

// CreateUserRequest — body for POST /users
type CreateUserRequest struct {
	Name string `json:"name" validate:"required,min=1,max=255"`
	Dob  string `json:"dob"  validate:"required,datetime=2006-01-02"`
}

// UpdateUserRequest — body for PUT /users/:id
type UpdateUserRequest struct {
	Name string `json:"name" validate:"required,min=1,max=255"`
	Dob  string `json:"dob"  validate:"required,datetime=2006-01-02"`
}

// UserResponse — returned on create / update (no age)
type UserResponse struct {
	ID   int32  `json:"id"`
	Name string `json:"name"`
	Dob  string `json:"dob"`
}

// UserDetailResponse — returned on GET by ID and list (includes age)
type UserDetailResponse struct {
	ID   int32  `json:"id"`
	Name string `json:"name"`
	Dob  string `json:"dob"`
	Age  int    `json:"age"`
}

// ErrorResponse — standard error envelope
type ErrorResponse struct {
	Error string `json:"error"`
}
