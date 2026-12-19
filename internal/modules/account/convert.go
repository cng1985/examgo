package account

func Student(u User) StudentSimple { return StudentSimple{u.ID, u.Name, u.Login, u.Class, u.Disabled} }
