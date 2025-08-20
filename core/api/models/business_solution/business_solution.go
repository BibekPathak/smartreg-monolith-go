package business_solution

import (
	dbo "github.com/smarbltech/smartreg-monolith-go/core/domain/models/business_solution"
)

type BussSolnSubGrp struct {
	SubGroupCd   *string `json:"subGroupCd,omitempty"`
	GroupCd      *string `json:"groupCd,omitempty"`
	SolutionCd   *string `json:"solutionCd,omitempty"`
	SubGroupName *string `json:"subGroupName,omitempty"`
	SubGroupDesc *string `json:"subGroupDesc,omitempty"`
	SubGroupIcon *string `json:"subGroupIcon,omitempty"`
	ReadOnlyView *string `json:"readOnlyView,omitempty"`
	DisplaySeq   *int    `json:"displaySeq,omitempty"`
}

func FromBussSolnSubGrpDB(db dbo.BussSolnSubGrp) *BussSolnSubGrp {
	bussSolnSubGrp := &BussSolnSubGrp{
		SubGroupCd:   &db.SubGroupCd,
		SubGroupName: &db.SubGroupName,
		SubGroupDesc: &db.SubGroupDesc.String,
		SubGroupIcon: &db.SubGroupIcon.String,
		GroupCd:      &db.GroupCd,
		SolutionCd:   &db.SolutionCd,
	}

	displaySeq := int(db.DisplaySeq.Int32)
	bussSolnSubGrp.DisplaySeq = &displaySeq

	readOnlyView := "false"
	bussSolnSubGrp.ReadOnlyView = &readOnlyView

	return bussSolnSubGrp
}

type BussSolnGrp struct {
	GroupCd      *string           `json:"groupCd,omitempty"`
	GroupName    *string           `json:"groupName,omitempty"`
	SolutionCd   *string           `json:"solutionCd,omitempty"`
	SolutionName *string           `json:"solutionName,omitempty"`
	GroupDesc    *string           `json:"groupDesc,omitempty"`
	GroupIcon    *string           `json:"groupIcon,omitempty"`
	SubGrpList   []*BussSolnSubGrp `json:"subGroups,omitempty"`
	DisplaySeq   *int              `json:"displaySeq,omitempty"`
	ObjectUUID   *string           `json:"objectUUID,omitempty"`
}

func FromBussSolnGrpDB(db dbo.BussSolnGroup) *BussSolnGrp {
	bussSolnGrp := &BussSolnGrp{
		GroupCd:    &db.GroupCd,
		GroupName:  &db.GroupName,
		GroupDesc:  &db.GroupDesc.String,
		GroupIcon:  &db.GroupIcon.String,
		SolutionCd: &db.SolutionCd,
	}

	displaySeq := int(db.DisplaySeq.Int32)
	bussSolnGrp.DisplaySeq = &displaySeq

	if db.ObjectUuid.Valid {
		objectUUID := db.ObjectUuid.String
		bussSolnGrp.ObjectUUID = &objectUUID
	}

	return bussSolnGrp
}

type BussSoln struct {
	SolutionCd      *string        `json:"solutionCd,omitempty"`
	SolutionName    *string        `json:"solutionName,omitempty"`
	SolutionDesc    *string        `json:"solutionDesc,omitempty"`
	SolutionImage   *string        `json:"solutionImage,omitempty"`
	IsActive        *bool          `json:"active,omitempty"`
	BussSolnGrpList []*BussSolnGrp `json:"groups,omitempty"`
	DisplaySeq      *int           `json:"displaySeq,omitempty"`
	ReadOnlyView    *string        `json:"readOnlyView,omitempty"`
}

func FromBussSolnDB(db dbo.BussSolution) *BussSoln {
	bussSoln := &BussSoln{
		SolutionCd:    &db.SolutionCd,
		SolutionName:  &db.SolutionName,
		SolutionDesc:  &db.SolutionDesc.String,
		SolutionImage: &db.SolutionImage.String,
	}

	isActive := db.SolutionStatus == "Y"
	bussSoln.IsActive = &isActive

	displaySeq := int(db.DisplaySeq)
	bussSoln.DisplaySeq = &displaySeq

	readOnlyView := "false"
	bussSoln.ReadOnlyView = &readOnlyView

	return bussSoln
}
