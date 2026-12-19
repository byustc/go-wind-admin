package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/tx7do/go-crud/entgo/mixin"
)

// Region 行政区划（省 / 市 / 区县）参考数据。
//
// 平台全局数据：不挂 TenantID、不加租户变更守卫——区划是国家标准参考数据，
// 与 sys_configs / sys_languages 同类；写操作由 service 层 requirePlatformAdmin 把关。
//
// 层级固定三级，用 parent_id（mixin.Tree64）表达；国标码本身可推导上级
// （前 2 位 = 省、前 4 位 = 市），因此不引入物化 path（避免种子 SQL 维护路径、
// 避免改父级时重算子树）。查询子树用 parent_id 或 code 前缀即可。
type Region struct {
	ent.Schema
}

func (Region) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{
			Table:     "sys_regions",
			Charset:   "utf8mb4",
			Collation: "utf8mb4_bin",
		},
		entsql.WithComments(true),
		schema.Comment("行政区划表（省/市/区县，平台全局参考数据）"),
	}
}

// Fields of the Region.
func (Region) Fields() []ent.Field {
	return []ent.Field{
		field.String("code").
			Comment("行政区划代码（GB/T 2260，6 位）").
			NotEmpty().
			MaxLen(6).
			Optional().
			Nillable(),

		field.String("name").
			Comment("名称").
			NotEmpty().
			Optional().
			Nillable(),

		field.Enum("level").
			Comment("层级：PROVINCE 省 / CITY 市 / AREA 区县").
			NamedValues(
				"Province", "PROVINCE",
				"City", "CITY",
				"Area", "AREA",
			).
			Optional().
			Nillable(),

		field.String("letter").
			Comment("名称首字母").
			MaxLen(1).
			Optional().
			Nillable(),

		field.String("spelling").
			Comment("名称全拼").
			// 源数据实测最长 30（如 xiangxitujiazumiaozuzizhizhou），源表 DDL 写的
			// varchar(20) 与数据不符（MySQL 非严格模式截断过），这里按实测放宽。
			MaxLen(64).
			Optional().
			Nillable(),

		field.String("acronym").
			Comment("名称首字母缩写").
			// 源数据实测最长 8（如 qxnbyzmz），同样与源表 varchar(4) 不符。
			MaxLen(16).
			Optional().
			Nillable(),
	}
}

// Mixin of the Region.
func (Region) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.AutoIncrementId64{},
		mixin.TimeAt{},
		mixin.OperatorID64{},
		mixin.IsEnabled{},
		mixin.SortOrder{},
		mixin.Tree64[Region]{},
		mixin.Description{},
		mixin.Remark{},
	}
}

// Indexes of the Region.
func (Region) Indexes() []ent.Index {
	return []ent.Index{
		// 身份键：国标码全局唯一（种子按 code 幂等 upsert）
		index.Fields("code").
			Unique().
			StorageKey("uix_sys_regions_code"),

		// 树形查询：按父节点取子级
		index.Fields("parent_id").
			StorageKey("idx_sys_regions_parent_id"),

		// 按层级筛选（省/市/区县分页）
		index.Fields("level").
			StorageKey("idx_sys_regions_level"),

		// 名称与拼音检索
		index.Fields("name").
			StorageKey("idx_sys_regions_name"),

		index.Fields("spelling").
			StorageKey("idx_sys_regions_spelling"),

		// 子级按排序值有序输出
		index.Fields("parent_id", "sort_order").
			StorageKey("idx_sys_regions_parent_sort"),

		// 列表分页与时间区间查询
		index.Fields("created_at").
			StorageKey("idx_sys_regions_created_at"),
	}
}
