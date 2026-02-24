go get -u github.com/swaggo/swag/cmd/swag
go get -u github.com/swaggo/http-swagger
go install github.com/swaggo/swag/cmd/swag@latest

C:\Solutions\Repositories\Go\code\bin\swag.exe init -g user/user_api.go
http://localhost:8080/swagger/index.html