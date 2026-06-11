package service

type UserLoggedInEvent struct {
	UserID int64
	Token  string
}
