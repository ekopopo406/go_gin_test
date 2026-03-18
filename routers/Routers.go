package routers

import (
	"go_gin_web_test/container"
	"go_gin_web_test/controllers"
	initconfig "go_gin_web_test/initConfig"
	"go_gin_web_test/middlewares"
	"go_gin_web_test/validator"
	"net/http"

	"github.com/gorilla/mux"
)

func SetupRouter(c *container.Container) *mux.Router {
	router := mux.NewRouter()

	// 应用中间件
	router.Use(middlewares.Logging)
	router.Use(middlewares.Recover)
	router.Use(middlewares.LanguageMiddleware)

	// 创建验证器
	v := validator.NewValidator()
	// 静态文件
	router.PathPrefix("/static/").Handler(
		http.StripPrefix("/static/", http.FileServer(http.Dir("./static/"))))

	// API路由组
	api := router.PathPrefix("/api").Subrouter()
	api.HandleFunc("/auth/login", c.AuthController.Login()).Methods("POST")
	api.HandleFunc("/auth/refresh", c.AuthController.Refresh()).Methods("POST")
	api.HandleFunc("/auth/logout", c.AuthController.Logout()).Methods("POST")
	api.HandleFunc("/common/sendPhoneCode", c.AuthController.SendPhoneCode(v)).Methods("POST")
	api.HandleFunc("/creatUser", c.UserController.CreateUser(v)).Methods("POST")
	api.HandleFunc("/common/getUserList2", c.UserController.GetAllUserByPage2(v)).Methods("GET")
	// 用户路由
	userRouter := api.PathPrefix("/users").Subrouter()

	jwtConfig := &initconfig.JwtConfig{}

	userRouter.Use(middlewares.JwtMiddleware(jwtConfig.AccessSecret, c.AuthService))
	userRouter.HandleFunc("/getUserList", c.UserController.GetAllUserByPage).Methods("GET")

	userRouter.HandleFunc("/getUserList2", c.UserController.GetAllUserByPage2(v)).Methods("GET")
	userRouter.HandleFunc("/{id}", c.UserController.GetUser).Methods("GET")
	userRouter.HandleFunc("/{id}", controllers.UpdateUser).Methods("PUT")
	userRouter.HandleFunc("/{id}", controllers.DeleteUser).Methods("DELETE")

	// 首页
	router.HandleFunc("/", controllers.HomePage)

	return router
}
