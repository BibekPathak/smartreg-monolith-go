package user_service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/smarbltech/smartreg-monolith-go/core/api"
	"github.com/smarbltech/smartreg-monolith-go/core/api/models/user"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/config"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/errors"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/logger"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/models/user_master"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/security"
	"golang.org/x/crypto/bcrypt"
)

type UserServiceImpl struct {
	UserMasterQueries  *user_master.Queries
	SmartregProperties *config.SmartregProperties
}

func NewUserService(userServiceDeps *UserServiceDeps) UserService {
	return &UserServiceImpl{
		UserMasterQueries:  user_master.New(userServiceDeps.DB),
		SmartregProperties: userServiceDeps.SmartregProperties,
	}
}

func (u *UserServiceImpl) GetAllUsers(ctx context.Context) ([]*user.User, *errors.AppError) {
	userDBs, err := u.UserMasterQueries.GetAllUsers(ctx)
	if err != nil {
		return nil, errors.InternalServerError("could not fetch users from db", err)
	}

	// convert dbos to dtos
	userDTOs := make([]*user.User, len(userDBs))
	for _, userDB := range userDBs {
		userDTOs = append(userDTOs, user.FromUserDB(&userDB))
	}

	return userDTOs, nil
}

func (u *UserServiceImpl) GetAllUsersPaged(ctx context.Context, pageable *api.Pageable) (*api.Page[*user.User], *errors.AppError) {
	userDBs, err := u.UserMasterQueries.GetAllUsers(ctx)
	if err != nil {
		return nil, errors.InternalServerError("could not fetch users from db", err)
	}

	// get total users for pagination
	total, err := u.UserMasterQueries.CountUsers(ctx)
	if err != nil {
		return nil, errors.InternalServerError("could not count users from db", err)
	}

	// convert dbos to dtos
	userDTOs := make([]*user.User, len(userDBs))
	for _, userDB := range userDBs {
		userDTOs = append(userDTOs, user.FromUserDB(&userDB))
	}

	return &api.Page[*user.User]{
		Content: userDTOs,
		Size:    pageable.Size,
		Total:   uint(total),
		Number:  pageable.Page,
	}, nil
}

func (u *UserServiceImpl) LoginAndGenerateToken(ctx context.Context, userEmailId string, userPassword string) (string, *errors.AppError) {
	userDB, err := u.UserMasterQueries.GetUserByEmail(ctx, userEmailId)
	if err != nil {
		return "", errors.ResourceNotFound(fmt.Sprintf("user - %s not found", userEmailId), err)
	}

	err = bcrypt.CompareHashAndPassword([]byte(userDB.UserPassword), []byte(userPassword))
	if userDB.IsActive != "" && strings.EqualFold("Y", userDB.IsActive) && err == nil {
		claims := &security.AuthClaims{
			UserId: int(userDB.UserID),
			Roles:  []security.Role{},
			Nonce:  uuid.NewString(),
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: &jwt.NumericDate{Time: (time.Now().Add(time.Duration(u.SmartregProperties.Security.Jwt.ExpireLengthMillis * int(time.Millisecond))))},
				IssuedAt:  &jwt.NumericDate{Time: time.Now()},
				Subject:   userEmailId,
			},
		}
		token, err := security.CreateToken(claims, u.SmartregProperties.Security.Jwt.SecretKey)
		if err != nil {
			return "", errors.InternalServerError("could not create token", err)
		}

		// TODO: add login system event

		return token, nil
	} else {
		return "", errors.Unauthorized("invalid credentials", nil)
	}
}

func (u *UserServiceImpl) GetExpiryTimeFromToken(ctx context.Context, token string) (int64, *errors.AppError) {
	claims, err := security.ParseToken(token, u.SmartregProperties.Security.Jwt.SecretKey)
	if err != nil {
		return 0, errors.Unauthorized("cannot parse token", err)
	}

	logger.Log.Debugf("%+v", claims)
	return claims.ExpiresAt.UnixMilli(), nil
}
