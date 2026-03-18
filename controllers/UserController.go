package controllers

import (
	"context"
	"encoding/json"
	"go_gin_web_test/i18n"
	"go_gin_web_test/middlewares"
	"go_gin_web_test/models"
	"go_gin_web_test/services"
	"go_gin_web_test/validator"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type UserController struct {
	userService  services.UserServices
	redisService services.RedisServices
}

func NewUserController(userService services.UserServices, redisService services.RedisServices) *UserController {
	return &UserController{userService: userService, redisService: redisService}
}

func (c *UserController) SendMsg(w http.ResponseWriter, r *http.Request) {

	ctx2 := context.Background()
	user := models.CreateUserInput{
		Name:        "123",
		PhoneNumber: "123",
		Password:    "123",
	}

	c.userService.SendSomethings(ctx2, "test", nil, user)
}

func (c *UserController) CreateUser(v *validator.Validator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		lang := r.URL.Query().Get("lang")
		req := &models.CreateUserInput{}
		// 解析并验证
		if err := v.ParseAndValidate(r, req, lang); err != nil {
			// 格式化验证错误
			errors := v.FormatValidationErrors(err, lang)
			middlewares.RespondWithJSON(w, http.StatusBadRequest, errors, "")
			return
		}
		// 验证Redis随机码

		c.redisService.Get(r.Context(), "PHONE:"+req.RandCode)
		var user, _ = c.userService.CreateUser(req)
		respondMsg := i18n.T(lang, "success", "")
		middlewares.RespondWithJSON(w, http.StatusOK, respondMsg, user)
	}
}
func (c *UserController) GetAllUserByPage(w http.ResponseWriter, r *http.Request) {

	lang := r.URL.Query().Get("lang")
	req := &models.SearchUserInput{}
	var respondMsg string
	// 2. 创建 JSON 解码器并解析请求体
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&req); err != nil {
		respondMsg = i18n.T(lang, "param_error", req)
		http.Error(w, "Invalid JSON format: "+respondMsg, http.StatusBadRequest)
		return
	}
	defer r.Body.Close() // 重要：记得关闭 Body
	var users, _, _ = c.userService.SearchUser(req)
	respondMsg = i18n.T(lang, "success", "123123")
	middlewares.RespondWithJSON(w, http.StatusOK, respondMsg, users)
}

func (c *UserController) GetAllUserByPage2(v *validator.Validator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		lang := r.URL.Query().Get("lang")
		req := &models.SearchUserInput{}
		var respondMsg string
		// 2. 创建 JSON 解码器并解析请求体
		// decoder := json.NewDecoder(r.Body)
		// if err := decoder.Decode(&req); err != nil {
		// 	respondMsg = i18n.T(lang, "param_error", req)
		// 	http.Error(w, "Invalid JSON format: "+respondMsg, http.StatusBadRequest)
		// 	return
		// }
		//defer r.Body.Close() // 重要：记得关闭 Body

		// 解析并验证
		if err := v.ParseAndValidate(r, &req, lang); err != nil {
			// 格式化验证错误
			errors := v.FormatValidationErrors(err, lang)
			middlewares.RespondWithJSON(w, http.StatusBadRequest, errors, "")
			return
		}

		var users, _, _ = c.userService.SearchUser(req)
		respondMsg = i18n.T(lang, "success", "123123")
		middlewares.RespondWithJSON(w, http.StatusOK, respondMsg, users)
	}
}
func (c *UserController) GetUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	user, err := c.userService.GetUserByID(uint(id))
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	middlewares.RespondWithJSON(w, http.StatusOK, "SUCCESS", user)
}

func UpdateUser(w http.ResponseWriter, r *http.Request) {
	// vars := mux.Vars(r)
	// id, err := strconv.Atoi(vars["id"])
	// if err != nil {
	// 	http.Error(w, "Invalid user ID", http.StatusBadRequest)
	// 	return
	// }

	// var user models.UserBasic
	// if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
	// 	http.Error(w, "Invalid request body", http.StatusBadRequest)
	// 	return
	// }

	// updatedUser, err := models.UpdateUser(id, user)
	// if err != nil {
	// 	http.Error(w, err.Error(), http.StatusInternalServerError)
	// 	return
	// }

	// respondWithJSON(w, http.StatusOK, updatedUser)
}

func DeleteUser(w http.ResponseWriter, r *http.Request) {
	// vars := mux.Vars(r)
	// id, err := strconv.Atoi(vars["id"])
	// if err != nil {
	// 	http.Error(w, "Invalid user ID", http.StatusBadRequest)
	// 	return
	// }

	// if err := models.DeleteUser(id); err != nil {
	// 	http.Error(w, err.Error(), http.StatusInternalServerError)
	// 	return
	// }

	// respondWithJSON(w, http.StatusNoContent, nil)
}

func HomePage(w http.ResponseWriter, r *http.Request) {
	middlewares.RespondWithJSON(w, http.StatusOK, "SUCCESS", "yes! You Got it!")
}
