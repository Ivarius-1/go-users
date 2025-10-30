package models

type User struct {
	FirstName string
	LastName  string
	Age       int
}

type AddNewUser struct {
	FirstName string `json:"FirstName"`
	LastName  string `json:"LastName"`
	Age       int    `json:"Age"`
}

var users = []User{
	{
		FirstName: "John",
		LastName:  "Doe",
		Age:       30,
	},
	{
		FirstName: "Jane",
		LastName:  "Doe",
		Age:       25,
	},
}

func GetUser() []User {
	return users
}

func AddUser(newUser AddNewUser) User {
	user := User{
		FirstName: newUser.FirstName,
		LastName:  newUser.LastName,
		Age:       newUser.Age,
	}
	users = append(users, user)
	return user
}