package middlewares

import (
	"context"
	"encoding/json"
	"go_gin_web_test/auth"
	"go_gin_web_test/services"
	"log"
	"net/http"
	"runtime/debug"
	"strings"
	"time"
)

func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		log.Printf("%s %s %s", r.Method, r.RequestURI, time.Since(start))
		next.ServeHTTP(w, r)
	})
}

func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				stack := string(debug.Stack())
				log.Printf(" recovered panic: %v\n%s", err, stack)
				// 如果用 zap：
				// zap.L().Error("recovered from panic",
				//     zap.Any("panic", rec),
				//     zap.String("stack", stack),
				// )

				// 可选：记录 request 信息，帮助定位
				log.Printf("Request: %s %s from %s", r.Method, r.URL.Path, r.RemoteAddr)
				http.Error(w, "Internal server error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func LanguageMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 从请求头获取语言，默认中文
		lang := r.Header.Get("Accept-Language")
		if lang == "" {
			lang = "zh-CN"
		}

		// 将语言存入请求上下文（通过URL参数）
		q := r.URL.Query()
		q.Set("lang", lang)
		r.URL.RawQuery = q.Encode()

		next.ServeHTTP(w, r)
	})
}

type contextKey string

const UserIDKey contextKey = "userID"
const ClaimsKey contextKey = "claims"

// Middleware 创建一个 HTTP 中间件，验证 JWT 并检查 Redis 黑名单
func JwtMiddleware(accessSecret string, authService services.AuthServices) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// 1. 从 Header 提取 Token
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				http.Error(w, `{"error":"missing authorization header"}`, http.StatusUnauthorized)
				return
			}

			parts := strings.SplitN(authHeader, " ", 2)
			if !(len(parts) == 2 && strings.ToLower(parts[0]) == "bearer") {
				http.Error(w, `{"error":"invalid authorization header"}`, http.StatusUnauthorized)
				return
			}
			tokenString := parts[1]

			// 2. 解析 JWT
			claims, err := auth.ParseToken(tokenString, accessSecret)
			if err != nil {
				http.Error(w, `{"error":"invalid token"}`, http.StatusUnauthorized)
				return
			}

			// 3. 检查 Redis 黑名单
			blacklisted, err := authService.IsBlacklisted(r.Context(), claims.ID)
			if err != nil {
				http.Error(w, `{"error":"server error"}`, http.StatusInternalServerError)
				return
			}
			if blacklisted {
				http.Error(w, `{"error":"token revoked"}`, http.StatusUnauthorized)
				return
			}

			// 4. 将用户信息存入上下文，传递给后续 Handler
			ctx := context.WithValue(r.Context(), UserIDKey, claims.UserID)
			ctx = context.WithValue(ctx, ClaimsKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

const (
	LoggerKey  contextKey = "logger"
	TraceIDKey contextKey = "trace_id"
)

// StatusRecorder 记录 HTTP 响应状态码
type StatusRecorder struct {
	http.ResponseWriter
	Status  int
	Written bool
}

// NewStatusRecorder 创建状态记录器
func NewStatusRecorder(w http.ResponseWriter) *StatusRecorder {
	return &StatusRecorder{
		ResponseWriter: w,
		Status:         http.StatusOK, // 默认 200
	}
}

// WriteHeader 重写 WriteHeader 方法以捕获状态码
func (r *StatusRecorder) WriteHeader(status int) {
	if !r.Written {
		r.Status = status
		r.Written = true
		r.ResponseWriter.WriteHeader(status)
	}
}

func SafeLogError(err error) {
	if err != nil {
		log.Printf("错误: %s, 时间: %v", err.Error(), time.Now())
	} else {
		log.Printf("错误: nil, 时间: %v", time.Now())
	}
}

type commonResponse struct {
	Message string      `json:"message"`
	Code    int         `json:"code"`
	Data    interface{} `json:"data"`
}

// 辅助函数
func RespondWithJSON(w http.ResponseWriter, code int, message string, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)

	var res = &commonResponse{message, code, payload}
	json.NewEncoder(w).Encode(res)
}

func ShouldBindJSON(r *http.Request, obj interface{}) error {
	// Gin 内部也是这么做的
	decoder := json.NewDecoder(r.Body)
	return decoder.Decode(obj)
}
