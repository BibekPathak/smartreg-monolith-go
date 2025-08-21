package user_service

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/smarbltech/smartreg-monolith-go/core/api"
	"github.com/smarbltech/smartreg-monolith-go/core/api/models/user"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/config"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/errors"
)

type UserService interface {
	GetAllUsers(ctx context.Context) ([]*user.User, *errors.AppError)
	GetAllUsersPaged(ctx context.Context, pageable *api.Pageable) (*api.Page[*user.User], *errors.AppError)
	LoginAndGenerateToken(ctx context.Context, userEmailId, userPassword string) (string, *errors.AppError)
	GetExpiryTimeFromToken(ctx context.Context, token string) (int64, *errors.AppError)
}

type UserServiceDeps struct {
	DB                 *pgxpool.Pool
	SmartregProperties *config.SmartregProperties
}
