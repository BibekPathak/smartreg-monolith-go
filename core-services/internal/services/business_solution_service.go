package services

import (
	"context"

	api "github.com/smarbltech/smartreg-monolith-go/core/api/models/business_solution"
	dbo "github.com/smarbltech/smartreg-monolith-go/core/domain/models/business_solution"
)

type BusinessSolutionService struct {
	Ctx   context.Context
	Query *dbo.Queries
}

func NewBusinessSolutionService(db dbo.DBTX) *BusinessSolutionService {
	query := dbo.New(db)

	return &BusinessSolutionService{
		Ctx:   context.Background(),
		Query: query,
	}
}

func (s *BusinessSolutionService) GetAllBusinessSolutions() ([]api.BussSoln, error) {
	solutions, err := s.Query.ListAllBusinessSolutions(s.Ctx)
	if err != nil {
		return nil, err
	}
	var apiSolutions []api.BussSoln = make([]api.BussSoln, len(solutions))
	for i, solution := range solutions {
		apiSolutions[i] = *api.FromBussSolnDB(solution)
	}
	return apiSolutions, nil
}

func (s *BusinessSolutionService) GetBusinessSolutions(offset int32, limit int32) ([]api.BussSoln, error) {
	solutions, err := s.Query.ListBusinessSolutions(s.Ctx, dbo.ListBusinessSolutionsParams{Offset: int32(offset), Limit: 2})
	if err != nil {
		return nil, err
	}
	var apiSolutions []api.BussSoln = make([]api.BussSoln, len(solutions))
	for i, solution := range solutions {
		apiSolutions[i] = *api.FromBussSolnDB(solution)
	}
	return apiSolutions, nil
}
