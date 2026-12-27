package biz

import (
	"context"
	"strings"
	"time"

	"github.com/go-kratos/kratos/v3/errors"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID       uuid.UUID
	Username string
	Password string
	Nickname string
}

// 定义UserRepo用户数据库仓库接口
type UserRepo interface {
	Create(context.Context, *User) (*User, error)
	FindByUsername(context.Context, string) (*User, error)
	FindByID(context.Context, uuid.UUID) (*User, error)
	Update(context.Context, *User) (*User, error)
}

// UserUsecase用户业务逻辑
type UserUsecase struct {
	repo UserRepo
}

func NewUserUsecase(repo UserRepo) *UserUsecase {
	return &UserUsecase{repo: repo}
}

// 定义错误处理
var (
	ErrUserNotFound = errors.NotFound(
		"USER_NOT_FOUND",
		"user not found",
	)
	//用户不存在

	ErrUserAlreadyExists = errors.Conflict(
		"USER_ALREDAY_EXISTS",
		"username already exists",
	)
	//用户名重复

	ErrUserInvalidyArgument = errors.BadRequest(
		"USER_INVALID_ARGUMENT",
		"invalid user argument",
	)
	//参数不合法

	ErrUserPasswordWrong = errors.Unauthorized(
		"USER_PASSWORD_WRONG",
		"wrong username or password",
	)
	//用户名或密码错误
)

// Register方法
func (uc *UserUsecase) Register(
	ctx context.Context,
	user *User,
) (*User, error) {

	//1.检查参数
	if user == nil ||
		strings.TrimSpace(user.Username) == "" ||
		user.Password == "" {
		return nil, ErrUserInvalidyArgument
	}

	//2.检查用户名是否存在
	old, err := uc.repo.FindByUsername(ctx, user.Username)
	if err != nil && !errors.Is(err, ErrUserNotFound) {
		return nil, err
	}
	if old != nil {
		return nil, ErrUserAlreadyExists
	}

	//3.密码哈希
	hash, err := bcrypt.GenerateFromPassword(
		[]byte(user.Password),
		bcrypt.DefaultCost, //加密成本
	)
	if err != nil {
		return nil, err
	}

	user.Password = string(hash)

	//保存用户
	return uc.repo.Create(ctx, user)
}

// Login方法
func (uc *UserUsecase) Login(
	ctx context.Context,
	username string,
	password string,
) (string, error) {
	//1.根据用户名查询用户
	user, err := uc.repo.FindByUsername(ctx, username)
	if err != nil {
		return "", err
	}

	//2.如果用户不存在，返回错误
	if user == nil {
		return "", ErrUserPasswordWrong
	}

	//3.使用bcrypt验证密码
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return "", ErrUserPasswordWrong
	}

	//4.返回用户
	return generateToken(user.ID.String())
}

// 生成jwt
func generateToken(userID string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		//记录token属于哪个用户
		"exp": time.Now().Add(24 * time.Hour).Unix(),
		//token过期时间
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	//HS是jwt的签名算法

	return token.SignedString([]byte("kratos-user-secret"))
}
