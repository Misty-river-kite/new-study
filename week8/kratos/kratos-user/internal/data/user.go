package data

import (
	"context"

	"kratos-user/internal/biz"
	"kratos-user/internal/data/ent"

	"github.com/google/uuid"
)

type userRepo struct {
	data *Data
}

//userRepo持有数据库连接

func NewUserRepo(data *Data) biz.UserRepo {
	return &userRepo{data: data}
}

func (r *userRepo) Create(
	ctx context.Context,
	user *biz.User,
) (*biz.User, error) {

	//创建数据库记录
	po, err := r.data.db.User.
		Create().
		SetUsername(user.Username).
		SetPassword(user.Password).
		SetNickname(user.Nickname).
		Save(ctx)

	if err != nil {
		return nil, err
	}

	//转换成biz对象
	return &biz.User{
		ID:       po.ID,
		Username: po.Username,
		Password: po.Password,
		Nickname: po.Nickname,
	}, nil
}

func (r *userRepo) FindByUsername(
	ctx context.Context,
	username string,
) (*biz.User, error) {
	po, err := r.data.db.User.
		Query().
		Where().
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrUserNotFound
		}
		return nil, err
	}

	return &biz.User{
		ID:       po.ID,
		Username: po.Username,
		Password: po.Password,
		Nickname: po.Nickname,
	}, nil
}

func (r *userRepo) FindByID(
	ctx context.Context,
	id uuid.UUID,
) (*biz.User, error) {
	po, err := r.data.db.User.
		Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrUserNotFound
		}
		return nil, err
	}

	return &biz.User{
		ID:       po.ID,
		Username: po.Username,
		Password: po.Password,
		Nickname: po.Nickname,
	}, nil
}

func (r *userRepo) Update(
	ctx context.Context,
	user *biz.User,
) (*biz.User, error) {
	po, err := r.data.db.User.
		UpdateOneID(user.ID).
		SetUsername(user.Username).
		SetNickname(user.Nickname).
		Save(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrUserNotFound
		}
		return nil, err
	}

	return &biz.User{
		ID:       po.ID,
		Username: po.Username,
		Password: po.Password,
		Nickname: po.Nickname,
	}, nil
}

var _ biz.UserRepo = &userRepo{}
//接口检查，看看data层是否已经完成biz定义的接口