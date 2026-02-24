package user

// UserDTO represents a user data transfer object
// @Description User information
type UserDTO struct {
	ID   string `json:"id" example:"123" description:"User unique identifier"`
	Name string `json:"name" example:"John Doe" description:"User full name"`
	Age  int    `json:"age" example:"30" description:"User age"`
}
