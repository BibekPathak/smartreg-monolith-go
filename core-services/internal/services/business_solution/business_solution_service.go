package business_solution

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/smarbltech/smartreg-monolith-go/core/api"
	buss_soln_api "github.com/smarbltech/smartreg-monolith-go/core/api/models/business_solution"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/config"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/errors"
)

type BusinessSolutionServiceDeps struct {
	DB                 *pgxpool.Pool
	SmartregProperties *config.SmartregProperties
}

type BusinessSolutionService interface {
	GetBusinessSolutionCount(ctx context.Context) (int64, *errors.AppError)
	GetAllBusinessSolutions(ctx context.Context) ([]buss_soln_api.BussSoln, *errors.AppError)
	GetBusinessSolutionsPaged(ctx context.Context, pageable *api.Pageable) ([]buss_soln_api.BussSoln, *errors.AppError)
}
