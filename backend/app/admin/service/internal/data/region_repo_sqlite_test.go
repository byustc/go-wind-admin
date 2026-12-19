package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/mapper"
	"github.com/tx7do/go-utils/trans"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	entCrud "github.com/tx7do/go-crud/entgo"

	regionV1 "go-wind-admin/api/gen/go/region/service/v1"
	"go-wind-admin/app/admin/service/internal/data/ent"
	"go-wind-admin/app/admin/service/internal/data/ent/region"
	"go-wind-admin/app/admin/service/internal/data/enttest"
)

// newRegionRepoSqlite 在给定 enttest client 上白盒构造 RegionRepo（与生产构造同口径）。
func newRegionRepoSqlite(t *testing.T, entClient *entCrud.EntClient[*ent.Client]) *RegionRepo {
	t.Helper()
	repo := &RegionRepo{
		entClient: entClient,
		log:       bLogger.NewHelper(bLogger.NopLogger()),
		mapper:    mapper.NewCopierMapper[regionV1.Region, ent.Region](),
		levelConverter: mapper.NewEnumTypeConverter[regionV1.Region_Level, region.Level](
			regionV1.Region_Level_name, regionV1.Region_Level_value,
		),
	}
	repo.init()
	return repo
}

func mustCreateRegion(t *testing.T, repo *RegionRepo, ctx context.Context, data *regionV1.Region) {
	t.Helper()
	require.NoError(t, repo.Create(ctx, &regionV1.CreateRegionRequest{Data: data}))
}

// TestRegionRepoSqlite_CreateAndChildren 验证：省级 parent_id 落 NULL、
// 市级 parent_id 真实指向父行，以及 ListChildren 的根/子级语义。
func TestRegionRepoSqlite_CreateAndChildren(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := newRegionRepoSqlite(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	mustCreateRegion(t, repo, ctx, &regionV1.Region{
		Code:      trans.Ptr("990000"),
		Name:      trans.Ptr("测试省"),
		Level:     regionV1.Region_PROVINCE.Enum(),
		IsEnabled: trans.Ptr(true),
		SortOrder: trans.Ptr(uint32(1)),
	})

	province, err := repo.GetByCode(ctx, "990000")
	require.NoError(t, err)
	require.Nil(t, province.ParentId, "省级不应有父节点")

	mustCreateRegion(t, repo, ctx, &regionV1.Region{
		Code:      trans.Ptr("990100"),
		Name:      trans.Ptr("测试市"),
		Level:     regionV1.Region_CITY.Enum(),
		ParentId:  trans.Ptr(province.GetId()),
		Letter:    trans.Ptr("C"),
		Spelling:  trans.Ptr("ceshishi"),
		Acronym:   trans.Ptr("css"),
		IsEnabled: trans.Ptr(true),
		SortOrder: trans.Ptr(uint32(1)),
	})

	// 根级（parent_id IS NULL）只应返回省
	roots, err := repo.ListChildren(ctx, &regionV1.ListRegionChildrenRequest{})
	require.NoError(t, err)
	require.Len(t, roots.Items, 1)
	require.Equal(t, "990000", roots.Items[0].GetCode())

	// 按父 id / 父 code 取子级
	byID, err := repo.ListChildren(ctx, &regionV1.ListRegionChildrenRequest{
		ParentId: trans.Ptr(province.GetId()),
	})
	require.NoError(t, err)
	require.Len(t, byID.Items, 1)
	require.Equal(t, "990100", byID.Items[0].GetCode())

	byCode, err := repo.ListChildren(ctx, &regionV1.ListRegionChildrenRequest{
		ParentCode: trans.Ptr("990000"),
	})
	require.NoError(t, err)
	require.Len(t, byCode.Items, 1)
	require.Equal(t, regionV1.Region_CITY, byCode.Items[0].GetLevel())
}

// TestRegionRepoSqlite_DeleteGuards 验证 HasChildren / IsCodeTaken / Delete 语义。
func TestRegionRepoSqlite_DeleteGuards(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := newRegionRepoSqlite(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	mustCreateRegion(t, repo, ctx, &regionV1.Region{
		Code:  trans.Ptr("980000"),
		Name:  trans.Ptr("守卫省"),
		Level: regionV1.Region_PROVINCE.Enum(),
	})
	province, err := repo.GetByCode(ctx, "980000")
	require.NoError(t, err)

	hasChildren, err := repo.HasChildren(ctx, province.GetId())
	require.NoError(t, err)
	require.False(t, hasChildren, "无子区域时应为 false")

	mustCreateRegion(t, repo, ctx, &regionV1.Region{
		Code:     trans.Ptr("980100"),
		Name:     trans.Ptr("守卫市"),
		Level:    regionV1.Region_CITY.Enum(),
		ParentId: trans.Ptr(province.GetId()),
	})

	hasChildren, err = repo.HasChildren(ctx, province.GetId())
	require.NoError(t, err)
	require.True(t, hasChildren, "有子区域时应为 true")

	taken, err := repo.IsCodeTaken(ctx, "980000", 0)
	require.NoError(t, err)
	require.True(t, taken, "已存在的编码应被判定为占用")

	taken, err = repo.IsCodeTaken(ctx, "980000", province.GetId())
	require.NoError(t, err)
	require.False(t, taken, "排除自身后不应判定为占用")

	// 删除子级后再删父级
	city, err := repo.GetByCode(ctx, "980100")
	require.NoError(t, err)
	require.NoError(t, repo.Delete(ctx, city.GetId()))
	require.NoError(t, repo.Delete(ctx, province.GetId()))

	_, err = repo.GetByCode(ctx, "980000")
	require.Error(t, err, "删除后按编码查询应报错")
}

// TestRegionRepoSqlite_Tree 验证 Tree 的层级装配（省 → 市）。
func TestRegionRepoSqlite_Tree(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := newRegionRepoSqlite(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	mustCreateRegion(t, repo, ctx, &regionV1.Region{
		Code:  trans.Ptr("970000"),
		Name:  trans.Ptr("树省"),
		Level: regionV1.Region_PROVINCE.Enum(),
		SortOrder: trans.Ptr(uint32(2)),
	})
	mustCreateRegion(t, repo, ctx, &regionV1.Region{
		Code:      trans.Ptr("970001"),
		Name:      trans.Ptr("树省乙"),
		Level:     regionV1.Region_PROVINCE.Enum(),
		SortOrder: trans.Ptr(uint32(1)),
	})
	province, err := repo.GetByCode(ctx, "970000")
	require.NoError(t, err)

	mustCreateRegion(t, repo, ctx, &regionV1.Region{
		Code:     trans.Ptr("970100"),
		Name:     trans.Ptr("树市"),
		Level:    regionV1.Region_CITY.Enum(),
		ParentId: trans.Ptr(province.GetId()),
	})

	tree, err := repo.Tree(ctx, &regionV1.TreeRegionRequest{})
	require.NoError(t, err)
	require.Len(t, tree.Items, 2, "应有 2 个根节点")
	// 同级按 sort_order 定序（BuildTree 内部 map 装配顺序不稳定，repo 侧兜底排序）
	require.Equal(t, "970001", tree.Items[0].GetCode(), "sort_order 小的应排前")
	require.Equal(t, "970000", tree.Items[1].GetCode())
	require.Len(t, tree.Items[1].Children, 1, "省下应挂 1 个市")
	require.Equal(t, "970100", tree.Items[1].Children[0].GetCode())
}

// TestRegionRepoSqlite_List 验证分页列表可用（区域无租户维度，不做租户过滤）。
func TestRegionRepoSqlite_List(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := newRegionRepoSqlite(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	mustCreateRegion(t, repo, ctx, &regionV1.Region{
		Code:  trans.Ptr("960000"),
		Name:  trans.Ptr("列表省"),
		Level: regionV1.Region_PROVINCE.Enum(),
	})

	resp, err := repo.List(ctx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
	})
	require.NoError(t, err)
	require.EqualValues(t, 1, resp.Total)
	require.Len(t, resp.Items, 1)
	require.Equal(t, "960000", resp.Items[0].GetCode())
}
