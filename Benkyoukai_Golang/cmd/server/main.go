package main

import (
	"benkyou_go/internal/initialize"
	"benkyou_go/internal/server"
)

func main() {
	s := server.Instance()
	defer s.Close()

	s.Config = initialize.InitConfig()
	s.JWT = initialize.InitJWT(s.Config.JWT)
	s.DB = initialize.InitMysql(s.Config.MySQL)
	s.Redis = initialize.InitRedis(s.Config.Redis)
	s.Router = initialize.InitRouter(s.Config.System.Env, s.JWT)

	s.Run()
}
