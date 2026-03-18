package controllers

import (
	"encoding/json"
	"errors"
	"go_gin_web_test/auth"
	"go_gin_web_test/exceptions"
	"go_gin_web_test/i18n"
	"go_gin_web_test/middlewares"
	"go_gin_web_test/services"
	"go_gin_web_test/validator"
	"net/http"
)

type AuthController struct {
	authservice   services.AuthServices
	commonService services.CommonServices
}

func NewAuthController(authservice services.AuthServices, commonService services.CommonServices) *AuthController {
	return &AuthController{authservice: authservice, commonService: commonService}
}

type loginUserInput struct {
	UserEmail string `json:"userEmail" validate:"required,email"`
	Password  string `json:"password" validate:"required"`
}

func (a *AuthController) Login() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		lang := r.URL.Query().Get("lang")
		var inputs loginUserInput
		var respondMsg string
		ctx := r.Context()
		// 2. 创建 JSON 解码器并解析请求体
		decoder := json.NewDecoder(r.Body)
		if err := decoder.Decode(&inputs); err != nil {
			respondMsg = i18n.T(lang, "param_error", inputs)
			http.Error(w, "Invalid JSON format: "+respondMsg, http.StatusBadRequest)
			return
		}
		defer r.Body.Close() // 重要：记得关闭 Body
		var responseData, err = a.authservice.Login(ctx, inputs.UserEmail, inputs.Password)
		if errors.Is(err, exceptions.ErrUserNotFound) {
			respondMsg = i18n.T(lang, "login_failed")
			middlewares.RespondWithJSON(w, http.StatusOK, respondMsg, nil)
			return
		}

		middlewares.RespondWithJSON(w, http.StatusOK, respondMsg, responseData)
	}

}

type loginUserRefreshInput struct {
	RefreshToken string `json:"refreshToken" validate:"required"`
}

func (a *AuthController) Refresh() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		lang := r.URL.Query().Get("lang")
		var inputs loginUserRefreshInput
		var respondMsg string

		ctx := r.Context()
		// 2. 创建 JSON 解码器并解析请求体
		decoder := json.NewDecoder(r.Body)
		if err := decoder.Decode(&inputs); err != nil {
			respondMsg = i18n.T(lang, "param_error", inputs)
			http.Error(w, "Invalid JSON format: "+respondMsg, http.StatusBadRequest)
			return
		}

		var responseData, err = a.authservice.Refresh(ctx, inputs.RefreshToken)
		if errors.Is(err, exceptions.ErrUserAlreadyLogout) {
			respondMsg = i18n.T(lang, "refresh_token_failed")
			middlewares.RespondWithJSON(w, http.StatusOK, respondMsg, nil)
			return
		}
		respondMsg = i18n.T(lang, "success")
		middlewares.RespondWithJSON(w, http.StatusOK, respondMsg, responseData)
		defer r.Body.Close() // 重要：记得关闭 Body
	}

}

func (a *AuthController) Logout() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		lang := r.URL.Query().Get("lang")

		var respondMsg string

		ctx := r.Context()
		claims, ok := ctx.Value(middlewares.ClaimsKey).(*auth.Claims)

		if !ok {
			middlewares.RespondWithJSON(w, http.StatusUnauthorized, "未找到用户信息", nil)
			return
		}

		defer r.Body.Close() // 重要：记得关闭 Body
		a.authservice.Logout(ctx, claims)
		respondMsg = i18n.T(lang, "success", "123123")
		middlewares.RespondWithJSON(w, http.StatusOK, respondMsg, respondMsg)
	}

}

func (a *AuthController) SendPhoneCode(v *validator.Validator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		lang := r.URL.Query().Get("lang")

		var respondMsg string
		var input services.SendPhoneCodeInput
		ctx := r.Context()
		// 解析并验证
		if err := v.ParseAndValidate(r, &input, lang); err != nil {
			// 格式化验证错误
			errors := v.FormatValidationErrors(err, lang)
			middlewares.RespondWithJSON(w, http.StatusBadRequest, errors, "")
			return
		}

		defer r.Body.Close() // 重要：记得关闭 Body
		var data = a.commonService.SendPhoneCode(ctx, input)
		respondMsg = i18n.T(lang, "success")
		middlewares.RespondWithJSON(w, http.StatusOK, respondMsg, data)
	}

}
