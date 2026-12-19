package account

type LoginRequest struct {
	Login, Password string
	Admin           bool `json:"-"`
}
type LoginResponse struct {
	Token string `json:"-"`
}
type StudentRequest struct {
	User     StudentSimple
	Password string
}
type StudentSimple struct {
	ID                 int
	Name, Login, Class string
	Disabled           bool
}
type StudentResponse struct{ ID int }
type InfoResponse struct {
	Demo bool `json:"demo"`
}
