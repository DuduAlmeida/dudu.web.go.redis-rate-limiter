package mocks

import "github.com/DuduAlmeida/dudu.web.go.redis-rate-limiter/domain/user"

var UsersMocked = user.UserList{
	{ID: "user123", Username: "testeuser", Password: "testepassword"},
	{ID: "user321", Username: "testeuser321", Password: "testepassword"},
}
