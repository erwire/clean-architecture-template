package domain

import (
	"fmt"
	"strconv"
	"time"
)

type UserID struct {
	val string
}

func NewUserID[T int64 | string](val T) (UserID, error) {
	switch v := any(val).(type) {
	case []byte:
		return UserID{val: string(v)}, nil
	case string:
		return UserID{val: v}, nil
	case int64:
		return UserID{val: strconv.FormatInt(v, 10)}, nil
	}

	return UserID{}, fmt.Errorf("value type %T not supported", val)
}

func (u UserID) String() string {
	return string(u.val)
}

type User struct {
	id        int64
	name      string
	firstName string
	lastName  string
	birthDate time.Time
}

func NewUser(
	id int64,
	name string,
	firstName string,
	lastName string,
	birthDate time.Time,
) *User {
	return &User{
		id:        id,
		name:      name,
		firstName: firstName,
		lastName:  lastName,
		birthDate: birthDate,
	}
}

func (u *User) Name() string {
	return u.name
}

func (u *User) SetName(name string) {
	u.name = name
}

func (u *User) FirstName() string {
	return u.firstName
}

func (u *User) SetFirstName(firstName string) {
	u.firstName = firstName
}

func (u *User) LastName() string {
	return u.lastName
}

func (u *User) SetLastName(lastName string) {
	u.lastName = lastName
}

func (u *User) BirthDate() time.Time {
	return u.birthDate
}

func (u *User) SetBirthDate(birthDate time.Time) {
	u.birthDate = birthDate
}
