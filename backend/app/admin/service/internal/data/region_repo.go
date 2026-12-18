package data

import (
	"context"
	"sort"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	entCrud "github.com/tx7do/go-crud/entgo"
	"github.com/tx7do/go-crud/pagination"

	"github.com/tx7do/go-utils/copierutil"
	"github.com/tx7do/go-utils/mapper"

	"go-wind-admin/app/admin/service/internal/data/ent"
	"go-wind-admin/app/admin/service/internal/data/ent/predicate"
	"go-wind-admin/app/admin/service/internal/data/ent/region"

	regionV1 "go-wind-admin/api/gen/go/region/service/v1"
)

// RegionRepo 行政区划仓储。
//
// 平台全局参考数据（表无 tenant_id）：读写都不挂租户谓词；写权限由
// service 层 requirePlatformAdmin 把关。层级用 parent_id 表达，省级为 NULL。
type RegionRepo struct {
	entClient *entCrud.EntClient[*ent.Client]
	log       *bLogger.Helper

	mapper         *mapper.CopierMapper[regionV1.Region, ent.Region]
	levelConverter *mapper.EnumTypeConverter[regionV1.Region_Level, region.Level]

	repository *entCrud.Repository[
		ent.RegionQuery, ent.RegionSelect,
		ent.RegionCreate, ent.RegionCreateBulk,
		ent.RegionUpdate, ent.RegionUpdateOne,
		ent.RegionDelete,
		predicate.Region,
		regionV1.Region, ent.Region,
	]
}

func NewRegionRepo(
	ctx *bootstrap.Context,
	entClient *entCrud.EntClient[*ent.Client],
) *RegionRepo {
	repo := &RegionRepo{
		log:       ctx.NewLoggerHelper("region/repo/admin-service"),
		entClient: entClient,
		mapper:    mapper.NewCopierMapper[regionV1.Region, ent.Region](),
		levelConverter: mapper.NewEnumTypeConverter[regionV1.Region_Level, region.Level](
			regionV1.Region_Level_name, regionV1.Region_Level_value,
		),
	}

	repo.init()

	return repo
}

func (r *RegionRepo) init() {
	r.repository = entCrud.NewRepository[
		ent.RegionQuery, ent.RegionSelect,
		ent.RegionCreate, ent.RegionCreateBulk,
		ent.RegionUpdate, ent.RegionUpdateOne,
		ent.RegionDelete,
		predicate.Region,
		regionV1.Region, ent.Region,
	](r.mapper)

	r.mapper.AppendConverters(copierutil.NewTimeStringConverterPair())
	r.mapper.AppendConverters(copierutil.NewTimeTimestamppbConverterPair())
	r.mapper.AppendConverters(r.levelConverter.NewConverterPair())
}

func (r *RegionRepo) Count(ctx context.Context, whereCond []func(s *sql.Selector)) (int, error) {
	builder := r.entClient.Client().Region.Query()
	if len(whereCond) != 0 {
		builder.Modify(whereCond...)
	}

	count, err := builder.Count(ctx)
	if err != nil {
		r.log.Errorf(ctx, "query region count failed: %s", err.Error())
		return 0, regionV1.ErrorInternalServerError("query region count failed")
	}

	return count, nil
}

// List 分页查询（过滤/排序走 PagingRequest 的 query/orderBy，与其它模块同口径）。
func (r *RegionRepo) List(ctx context.Context, req *paginationV1.PagingRequest) (*regionV1.ListRegionResponse, error) {
	if req == nil {
		return nil, regionV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().Region.Query()

	ret, err := r.repository.ListWithPaging(ctx, builder, builder.Clone(), req)
	if err != nil {
		return nil, err
	}
	if ret == nil {
		return &regionV1.ListRegionResponse{Total: 0, Items: nil}, nil
	}

	return &regionV1.ListRegionResponse{
		Total: ret.Total,
		Items: ret.Items,
	}, nil
}

func (r *RegionRepo) IsExist(ctx context.Context, id int64) (bool, error) {
	exist, err := r.entClient.Client().Region.Query().
		Where(region.IDEQ(id)).
		Exist(ctx)
	if err != nil {
		r.log.Errorf(ctx, "query region exist failed: %s", err.Error())
		return false, regionV1.ErrorInternalServerError("query region exist failed")
	}
	return exist, nil
}

// HasChildren 是否存在子区域（删除守卫用）。
func (r *RegionRepo) HasChildren(ctx context.Context, id int64) (bool, error) {
	exist, err := r.entClient.Client().Region.Query().
		Where(region.ParentIDEQ(id)).
		Exist(ctx)
	if err != nil {
		r.log.Errorf(ctx, "query region children failed: %s", err.Error())
		return false, regionV1.ErrorInternalServerError("query region children failed")
	}
	return exist, nil
}

// IsCodeTaken 编码是否已被占用（排除自身 id）。
func (r *RegionRepo) IsCodeTaken(ctx context.Context, code string, excludeID int64) (bool, error) {
	q := r.entClient.Client().Region.Query().Where(region.CodeEQ(code))
	if excludeID > 0 {
		q = q.Where(region.IDNEQ(excludeID))
	}

	exist, err := q.Exist(ctx)
	if err != nil {
		r.log.Errorf(ctx, "query region code exist failed: %s", err.Error())
		return false, regionV1.ErrorInternalServerError("query region code exist failed")
	}
	return exist, nil
}

func (r *RegionRepo) Get(ctx context.Context, req *regionV1.GetRegionRequest) (*regionV1.Region, error) {
	if req == nil {
		return nil, regionV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().Region.Query()

	var whereCond []func(s *sql.Selector)
	switch req.QueryBy.(type) {
	default:
	case *regionV1.GetRegionRequest_Id:
		whereCond = append(whereCond, region.IDEQ(req.GetId()))
	case *regionV1.GetRegionRequest_Code:
		whereCond = append(whereCond, region.CodeEQ(req.GetCode()))
	}

	dto, err := r.repository.Get(ctx, builder, req.GetViewMask(), whereCond...)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, regionV1.ErrorNotFound("region not found")
		}
		return nil, err
	}

	return dto, nil
}

func (r *RegionRepo) GetByCode(ctx context.Context, code string) (*regionV1.Region, error) {
	return r.Get(ctx, &regionV1.GetRegionRequest{
		QueryBy: &regionV1.GetRegionRequest_Code{Code: code},
	})
}

func (r *RegionRepo) Create(ctx context.Context, req *regionV1.CreateRegionRequest) error {
	if req == nil || req.Data == nil {
		return regionV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().Region.Create().
		SetNillableCode(req.Data.Code).
		SetNillableName(req.Data.Name).
		SetNillableLevel(r.levelConverter.ToEntity(req.Data.Level)).
		SetNillableLetter(req.Data.Letter).
		SetNillableSpelling(req.Data.Spelling).
		SetNillableAcronym(req.Data.Acronym).
		SetNillableIsEnabled(req.Data.IsEnabled).
		SetNillableSortOrder(req.Data.SortOrder).
		SetNillableDescription(req.Data.Description).
		SetNillableRemark(req.Data.Remark).
		SetNillableCreatedBy(req.Data.CreatedBy).
		SetCreatedAt(time.Now())

	// parent_id=0 与未设置同义（挂根）：自引用 FK 不接受 0，必须跳过不设
	if p := req.Data.ParentId; p != nil && *p > 0 {
		builder.SetParentID(*p)
	}

	if req.Data.Id != nil {
		builder.SetID(req.GetData().GetId())
	}

	if _, err := builder.Save(ctx); err != nil {
		r.log.Errorf(ctx, "insert region failed: %s", err.Error())
		return regionV1.ErrorInternalServerError("insert region failed")
	}

	return nil
}

func (r *RegionRepo) Update(ctx context.Context, req *regionV1.UpdateRegionRequest) error {
	if req == nil || req.Data == nil {
		return regionV1.ErrorBadRequest("invalid parameter")
	}
	if req.GetId() == 0 {
		return regionV1.ErrorBadRequest("id is required")
	}

	// 如果不存在则创建
	if req.GetAllowMissing() {
		exist, err := r.IsExist(ctx, req.GetId())
		if err != nil {
			return err
		}
		if !exist {
			createReq := &regionV1.CreateRegionRequest{Data: req.Data}
			createReq.Data.CreatedBy = createReq.Data.UpdatedBy
			createReq.Data.UpdatedBy = nil
			return r.Create(ctx, createReq)
		}
	}

	builder := r.entClient.Client().Region.UpdateOneID(req.GetId())
	_, err := r.repository.UpdateOne(ctx, builder, req.Data, req.GetUpdateMask(),
		func(dto *regionV1.Region) {
			builder.
				SetNillableCode(req.Data.Code).
				SetNillableName(req.Data.Name).
				SetNillableLevel(r.levelConverter.ToEntity(req.Data.Level)).
				SetNillableLetter(req.Data.Letter).
				SetNillableSpelling(req.Data.Spelling).
				SetNillableAcronym(req.Data.Acronym).
				SetNillableIsEnabled(req.Data.IsEnabled).
				SetNillableSortOrder(req.Data.SortOrder).
				SetNillableDescription(req.Data.Description).
				SetNillableRemark(req.Data.Remark).
				SetNillableUpdatedBy(req.Data.UpdatedBy).
				SetUpdatedAt(time.Now())

			// 父节点仅在请求显式携带时变更（与 org_unit 同口径）
			if p := req.Data.ParentId; p != nil {
				if *p > 0 {
					builder.SetParentID(*p)
				} else {
					builder.ClearParentID()
				}
			}
		},
		func(s *sql.Selector) {
			s.Where(sql.EQ(region.FieldID, req.GetId()))
		},
	)
	if err != nil {
		r.log.Errorf(ctx, "update region failed: %s", err.Error())
		return regionV1.ErrorInternalServerError("update region failed")
	}

	return nil
}

func (r *RegionRepo) Delete(ctx context.Context, id int64) error {
	if id == 0 {
		return regionV1.ErrorBadRequest("invalid parameter")
	}

	if err := r.entClient.Client().Region.DeleteOneID(id).Exec(ctx); err != nil {
		if ent.IsNotFound(err) {
			return regionV1.ErrorNotFound("region not found")
		}

		r.log.Errorf(ctx, "delete region failed: %s", err.Error())

		return regionV1.ErrorInternalServerError("delete region failed")
	}

	return nil
}

// ListChildren 查询子区域；parentId / parentCode 都不传时返回省级（parent_id IS NULL）。
func (r *RegionRepo) ListChildren(ctx context.Context, req *regionV1.ListRegionChildrenRequest) (*regionV1.ListRegionChildrenResponse, error) {
	if req == nil {
		return nil, regionV1.ErrorBadRequest("invalid parameter")
	}

	var parentID int64
	switch {
	case req.GetParentId() > 0:
		parentID = req.GetParentId()
	case req.GetParentCode() != "":
		parent, err := r.GetByCode(ctx, req.GetParentCode())
		if err != nil {
			return nil, err
		}
		parentID = parent.GetId()
	}

	builder := r.entClient.Client().Region.Query()
	if parentID > 0 {
		builder = builder.Where(region.ParentIDEQ(parentID))
	} else {
		builder = builder.Where(region.ParentIDIsNil())
	}
	if req.IsEnabled != nil {
		builder = builder.Where(region.IsEnabledEQ(req.GetIsEnabled()))
	}
	builder = builder.Order(ent.Asc(region.FieldSortOrder), ent.Asc(region.FieldID))

	entities, err := builder.All(ctx)
	if err != nil {
		r.log.Errorf(ctx, "query region children failed: %s", err.Error())
		return nil, regionV1.ErrorInternalServerError("query region children failed")
	}

	dtos := make([]*regionV1.Region, 0, len(entities))
	for _, entity := range entities {
		dtos = append(dtos, r.mapper.ToDTO(entity))
	}

	return &regionV1.ListRegionChildrenResponse{Items: dtos}, nil
}

// Tree 查询完整区域树（省 → 市 → 区县）。
func (r *RegionRepo) Tree(ctx context.Context, req *regionV1.TreeRegionRequest) (*regionV1.TreeRegionResponse, error) {
	if req == nil {
		return nil, regionV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().Region.Query()
	if req.IsEnabled != nil {
		builder = builder.Where(region.IsEnabledEQ(req.GetIsEnabled()))
	}
	builder = builder.Order(
		ent.Asc(region.FieldLevel),
		ent.Asc(region.FieldSortOrder),
		ent.Asc(region.FieldID),
	)

	entities, err := builder.All(ctx)
	if err != nil {
		r.log.Errorf(ctx, "query region tree failed: %s", err.Error())
		return nil, regionV1.ErrorInternalServerError("query region tree failed")
	}

	dtos := make([]*regionV1.Region, 0, len(entities))
	for _, entity := range entities {
		dtos = append(dtos, r.mapper.ToDTO(entity))
	}

	roots := pagination.BuildTree(
		dtos,
		func(node *regionV1.Region) *int64 { return node.Id },
		func(node *regionV1.Region) *int64 { return node.ParentId },
		func(node *regionV1.Region) *[]*regionV1.Region { return &node.Children },
	)
	// BuildTree 内部按 map 装配，同级顺序不稳定；这里按 sort_order（再按 id）逐层定序，
	// 保证前端树与种子里的行政顺序一致。
	sortRegions(roots)

	return &regionV1.TreeRegionResponse{Items: roots}, nil
}

// sortRegions 递归按 sort_order → id 定序。
func sortRegions(nodes []*regionV1.Region) {
	sort.SliceStable(nodes, func(i, j int) bool {
		si, sj := nodes[i].GetSortOrder(), nodes[j].GetSortOrder()
		if si != sj {
			return si < sj
		}
		return nodes[i].GetId() < nodes[j].GetId()
	})
	for _, node := range nodes {
		sortRegions(node.Children)
	}
}
