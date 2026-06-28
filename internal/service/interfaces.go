package service

type UserSerivce interface {
	GetAllUsers()
	CreateUser()
	GetUserByUUID()
	UpdateUser()
	DeleteUser()
}
