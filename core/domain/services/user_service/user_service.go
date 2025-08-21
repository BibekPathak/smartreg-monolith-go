package userservice

type UserService interface {
	// GetAllUsers() []*
}

func NewUserService() UserService {
	return &UserServiceImpl{}
}
