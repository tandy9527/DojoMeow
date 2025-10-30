package main

import (
	_ "DojoMeow/dojoMeow"
	"fmt"

	"github.com/tandy9527/js-slot/server"
	"github.com/tandy9527/js-util/logger"
	"github.com/tandy9527/js-util/tools/jwt_tools"
)

func main() {
	//game.GlobalManager()

	// // 注册 FortuneCat 游戏
	// fc := fortuneCat.NewFortuneCat()
	// manager.RegisterGame(fc)

	// t := test.NewTest()
	// manager.RegisterGame(t)
	// port := fmt.Sprintf(":%d", core.GConf.Port)
	// logger.Infof("start server Game: %v , port: %d", core.GConf.GameCode, core.GConf.Port)
	// http.HandleFunc("/game", ws.WsHandler)
	// if err := http.ListenAndServe(port, nil); err != nil {
	// 	logger.Errorf("server error: %v", err)
	// }
	// conf.LoadSettingFile()
	// logger.Infof("start server Game: %v ", str_tools.RandNumStr(50, 100))
	// t, _ := jwt_tools.GenerateOneToken(123)
	// logger.Infof("token: %v", t)
	// tt, _ := jwt_tools.ParseToken(t)
	// logger.Infof("uid: %v", tt)
	t, _ := jwt_tools.GenerateToken(100010, "1234567890", "", 100000)
	fmt.Println(t)
	if err := server.Start(); err != nil {
		logger.Errorf("server error: %v", err)
	}
	// game, err := gjsonp.LoadFile("conf/conf.json")
	// if err != nil {
	// 	panic(err)
	// }
	// a := game.Key("MG").Key("reel_symbol").Key("A").Key("1").Index(1)
	// fmt.Println(a)

	// fmt.Println(game.Key("MG").Key("reel_symbol").Key("A").Key("1").Index(1))

}
