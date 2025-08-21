package userservice

type UserService interface {
}

func NewUserService() UserService {
	return &UserServiceImpl{}
}
