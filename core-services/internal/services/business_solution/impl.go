package business_solution

import (
	"context"

	"github.com/smarbltech/smartreg-monolith-go/core/api"
	buss_soln_api "github.com/smarbltech/smartreg-monolith-go/core/api/models/business_solution"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/config"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/errors"
	dbo "github.com/smarbltech/smartreg-monolith-go/core/domain/models/business_solution"
)

type BusinessSolutionServiceImpl struct {
	BusinessSolutionQueries *dbo.Queries
	SmartregProperties      *config.SmartregProperties
}

func NewBusinessSolutionService(deps *BusinessSolutionServiceDeps) BusinessSolutionService {
	query := dbo.New(deps.DB)

	return &BusinessSolutionServiceImpl{
		BusinessSolutionQueries: query,
		SmartregProperties:      deps.SmartregProperties,
	}
}

func (s *BusinessSolutionServiceImpl) GetBusinessSolutionCount(ctx context.Context) (int64, *errors.AppError) {
	count, err := s.BusinessSolutionQueries.CountBusinessSolutions(ctx)
	if err != nil {
		return 0, errors.InternalServerError("could not fetch business solution count from db", err)
	}
	return count, nil
}

func (s *BusinessSolutionServiceImpl) GetAllBusinessSolutions(ctx context.Context) ([]buss_soln_api.BussSoln, *errors.AppError) {
	solutions, err := s.BusinessSolutionQueries.ListAllBusinessSolutions(ctx)
	if err != nil {
		return nil, errors.InternalServerError("could not fetch users from db", err)
	}
	var apiSolutions []buss_soln_api.BussSoln = make([]buss_soln_api.BussSoln, len(solutions))
	for i, solution := range solutions {
		apiSolutions[i] = *buss_soln_api.FromBussSolnDB(solution)
	}
	return apiSolutions, nil
}

func (s *BusinessSolutionServiceImpl) GetBusinessSolutionsPaged(ctx context.Context, pageable *api.Pageable) ([]buss_soln_api.BussSoln, *errors.AppError) {
	offset := (pageable.Page - 1) * pageable.Size
	solutions, err := s.BusinessSolutionQueries.ListBusinessSolutions(ctx, dbo.ListBusinessSolutionsParams{Offset: int32(offset), Limit: int32(pageable.Size)})
	if err != nil {
		return nil, errors.InternalServerError("could not fetch users from db", err)
	}
	var apiSolutions []buss_soln_api.BussSoln = make([]buss_soln_api.BussSoln, len(solutions))
	for i, solution := range solutions {
		apiSolutions[i] = *buss_soln_api.FromBussSolnDB(solution)
	}
	return apiSolutions, nil
}
