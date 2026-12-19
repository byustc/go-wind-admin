package service

import (
	"context"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"google.golang.org/protobuf/types/known/emptypb"

	"go-wind-admin/app/admin/service/internal/data"

	adminV1 "go-wind-admin/api/gen/go/admin/service/v1"
	regionV1 "go-wind-admin/api/gen/go/region/service/v1"

	"go-wind-admin/pkg/middleware/auth"
)

// RegionService 行政区划（省/市/区县）管理服务。
//
// 区域是平台全局参考数据（表无 tenant_id）：读接口不设闸门，写接口统一
// requirePlatformAdmin —— 与通知域的平台级配置同口径（纵深防御，authz 出厂 noop）。
type RegionService struct {
	adminV1.RegionServiceHTTPServer

	log *bLogger.Helper

	regionRepo *data.RegionRepo
}

func NewRegionService(
	ctx *bootstrap.Context,
	regionRepo *data.RegionRepo,
) *RegionService {
	return &RegionService{
		log:        ctx.NewLoggerHelper("region/service/admin-service"),
		regionRepo: regionRepo,
	}
}

func (s *RegionService) List(ctx context.Context, req *paginationV1.PagingRequest) (*regionV1.ListRegionResponse, error) {
	return s.regionRepo.List(ctx, req)
}

func (s *RegionService) Count(ctx context.Context, req *paginationV1.PagingRequest) (*regionV1.CountRegionResponse, error) {
	if req == nil {
		return nil, regionV1.ErrorBadRequest("invalid parameter")
	}

	count, err := s.regionRepo.Count(ctx, nil)
	if err != nil {
		return nil, err
	}

	return &regionV1.CountRegionResponse{Count: int64(count)}, nil
}

func (s *RegionService) Get(ctx context.Context, req *regionV1.GetRegionRequest) (*regionV1.Region, error) {
	return s.regionRepo.Get(ctx, req)
}

func (s *RegionService) ListChildren(ctx context.Context, req *regionV1.ListRegionChildrenRequest) (*regionV1.ListRegionChildrenResponse, error) {
	return s.regionRepo.ListChildren(ctx, req)
}

func (s *RegionService) Tree(ctx context.Context, req *regionV1.TreeRegionRequest) (*regionV1.TreeRegionResponse, error) {
	return s.regionRepo.Tree(ctx, req)
}

func (s *RegionService) Create(ctx context.Context, req *regionV1.CreateRegionRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, regionV1.ErrorBadRequest("invalid parameter")
	}

	if err := requirePlatformAdmin(ctx, s.log, "region management"); err != nil {
		return nil, err
	}

	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	if err = validateRegionCode(req.Data.GetCode()); err != nil {
		return nil, err
	}
	if req.Data.GetName() == "" {
		return nil, regionV1.ErrorBadRequest("name is required")
	}
	if err = s.validateLevelAndParent(ctx, req.Data.GetLevel(), req.Data.GetParentId()); err != nil {
		return nil, err
	}

	taken, err := s.regionRepo.IsCodeTaken(ctx, req.Data.GetCode(), 0)
	if err != nil {
		return nil, err
	}
	if taken {
		return nil, regionV1.ErrorConflict("region code already exists")
	}

	req.Data.CreatedBy = trans.Ptr(operator.UserId)

	if err = s.regionRepo.Create(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *RegionService) Update(ctx context.Context, req *regionV1.UpdateRegionRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, regionV1.ErrorBadRequest("invalid parameter")
	}
	if req.GetId() == 0 {
		return nil, regionV1.ErrorBadRequest("id is required")
	}

	if err := requirePlatformAdmin(ctx, s.log, "region management"); err != nil {
		return nil, err
	}

	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	// 编码变更：格式 + 唯一性（排除自身）
	if req.Data.Code != nil {
		if err = validateRegionCode(req.Data.GetCode()); err != nil {
			return nil, err
		}
		var taken bool
		if taken, err = s.regionRepo.IsCodeTaken(ctx, req.Data.GetCode(), req.GetId()); err != nil {
			return nil, err
		}
		if taken {
			return nil, regionV1.ErrorConflict("region code already exists")
		}
	}

	// 层级 / 父节点：仅在显式携带时校验，未携带的一侧取库中现值补全
	if req.Data.Level != nil || req.Data.ParentId != nil {
		current, gerr := s.regionRepo.Get(ctx, &regionV1.GetRegionRequest{
			QueryBy: &regionV1.GetRegionRequest_Id{Id: req.GetId()},
		})
		if gerr != nil {
			return nil, gerr
		}

		level := req.Data.GetLevel()
		if req.Data.Level == nil {
			level = current.GetLevel()
		}
		parentID := req.Data.GetParentId()
		if req.Data.ParentId == nil {
			parentID = current.GetParentId()
		}

		if err = s.validateLevelAndParent(ctx, level, parentID); err != nil {
			return nil, err
		}
	}

	req.Data.Id = trans.Ptr(req.GetId())
	req.Data.UpdatedBy = trans.Ptr(operator.UserId)
	if req.UpdateMask != nil {
		req.UpdateMask.Paths = append(req.UpdateMask.Paths, "updated_by")
	}

	if err = s.regionRepo.Update(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *RegionService) Delete(ctx context.Context, req *regionV1.DeleteRegionRequest) (*emptypb.Empty, error) {
	if req == nil || req.GetId() == 0 {
		return nil, regionV1.ErrorBadRequest("invalid parameter")
	}

	if err := requirePlatformAdmin(ctx, s.log, "region management"); err != nil {
		return nil, err
	}

	// 删除守卫：存在子区域时拒绝（不级联，避免误删整片）
	hasChildren, err := s.regionRepo.HasChildren(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	if hasChildren {
		return nil, regionV1.ErrorBadRequest("region has children, delete them first")
	}

	if err = s.regionRepo.Delete(ctx, req.GetId()); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// validateRegionCode 编码校验：非空且不超过 6 位（GB/T 2260）。
func validateRegionCode(code string) error {
	if code == "" {
		return regionV1.ErrorBadRequest("code is required")
	}
	if len(code) > 6 {
		return regionV1.ErrorBadRequest("code length must not exceed 6")
	}
	return nil
}

// validateLevelAndParent 层级与父节点自洽校验：
// 省必须无父；市的父必须是省；区县的父必须是市。
func (s *RegionService) validateLevelAndParent(ctx context.Context, level regionV1.Region_Level, parentID int64) error {
	switch level {
	case regionV1.Region_PROVINCE:
		if parentID > 0 {
			return regionV1.ErrorBadRequest("province must not have a parent region")
		}
		return nil

	case regionV1.Region_CITY, regionV1.Region_AREA:
		if parentID <= 0 {
			return regionV1.ErrorBadRequest("parent region is required")
		}

		parent, err := s.regionRepo.Get(ctx, &regionV1.GetRegionRequest{
			QueryBy: &regionV1.GetRegionRequest_Id{Id: parentID},
		})
		if err != nil {
			return regionV1.ErrorBadRequest("parent region not found")
		}

		expected := regionV1.Region_PROVINCE
		if level == regionV1.Region_AREA {
			expected = regionV1.Region_CITY
		}
		if parent.GetLevel() != expected {
			return regionV1.ErrorBadRequest("parent region level mismatch")
		}
		return nil

	default:
		return regionV1.ErrorBadRequest("level is required")
	}
}
