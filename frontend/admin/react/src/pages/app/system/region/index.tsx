import { useMemo, useState } from 'react';
import { App, Button, Input, Space, Table, Tag } from 'antd';
import type { ColumnsType } from 'antd/es/table';
import {
  DeleteOutlined,
  EditOutlined,
  PlusOutlined,
  ReloadOutlined,
} from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';

import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import TableActions from '@/components/common/TableActions';
import type { regionservicev1_Region } from '@/api/generated/admin/service/v1';
import { useDeleteRegion, useRegionTree } from '@/api/hooks/region';
import RegionDrawer from './RegionDrawer';
import { levelColor, levelLabel } from './constants';

function matches(node: regionservicev1_Region, keyword: string): boolean {
  return [node.name, node.code, node.spelling, node.letter, node.acronym].some((field) =>
    (field ?? '').toLowerCase().includes(keyword),
  );
}

/** 关键字过滤：命中节点整棵保留，未命中但子孙命中的保留为父级上下文 */
function filterTree(
  nodes: regionservicev1_Region[],
  keyword: string,
): regionservicev1_Region[] {
  if (!keyword) return nodes;

  const out: regionservicev1_Region[] = [];
  for (const node of nodes) {
    if (matches(node, keyword)) {
      out.push(node);
      continue;
    }
    const children = filterTree(node.children ?? [], keyword);
    if (children.length) out.push({ ...node, children });
  }
  return out;
}

/**
 * 区域管理（省 / 市 / 区县）
 *
 * 数据源是完整的区域树（平台全局参考数据，3366 条量级），前端一次拉取后
 * 本地展开与检索；增删改走 REST，写权限由后端 requirePlatformAdmin 把关。
 */
const RegionManagement = () => {
  const { t } = useTranslation('region');
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  const [keyword, setKeyword] = useState('');
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [drawerMode, setDrawerMode] = useState<'create' | 'edit'>('create');
  const [editing, setEditing] = useState<regionservicev1_Region | null>(null);
  const [parentForCreate, setParentForCreate] = useState<regionservicev1_Region | null>(null);

  const { data, isLoading, isFetching, refetch } = useRegionTree();

  const tree = useMemo(() => data?.items ?? [], [data]);
  const normalizedKeyword = keyword.trim().toLowerCase();
  const dataSource = useMemo(
    () => filterTree(tree, normalizedKeyword),
    [tree, normalizedKeyword],
  );

  const deleteMutation = useDeleteRegion({
    onSuccess: () => {
      message.success(t('deleteSuccess'));
      queryClient.invalidateQueries({ queryKey: ['regionTree'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('deleteFailed'));
    },
  });

  const openCreate = (parent: regionservicev1_Region | null) => {
    setEditing(null);
    setParentForCreate(parent);
    setDrawerMode('create');
    setDrawerOpen(true);
  };

  const openEdit = (record: regionservicev1_Region) => {
    setEditing(record);
    setParentForCreate(null);
    setDrawerMode('edit');
    setDrawerOpen(true);
  };

  const columns: ColumnsType<regionservicev1_Region> = [
    { title: t('name'), dataIndex: 'name', width: 220 },
    { title: t('code'), dataIndex: 'code', width: 110 },
    {
      title: t('level'),
      dataIndex: 'level',
      width: 100,
      render: (_, record) => (
        <Tag color={levelColor(record.level)}>{levelLabel(t, record.level)}</Tag>
      ),
    },
    { title: t('letter'), dataIndex: 'letter', width: 80 },
    { title: t('spelling'), dataIndex: 'spelling', width: 140 },
    { title: t('acronym'), dataIndex: 'acronym', width: 90 },
    { title: t('sortOrder'), dataIndex: 'sortOrder', width: 90 },
    {
      title: t('status'),
      dataIndex: 'isEnabled',
      width: 90,
      render: (_, record) => (
        <Tag color={record.isEnabled === false ? 'default' : 'success'}>
          {record.isEnabled === false ? t('statusMap.false') : t('statusMap.true')}
        </Tag>
      ),
    },
    {
      title: t('action'),
      key: 'action',
      width: 220,
      render: (_, record) => (
        <TableActions
          record={record}
          actions={[
            {
              key: 'createChild',
              label: t('createChild'),
              icon: <PlusOutlined />,
              hidden: record.level === 'AREA',
              onClick: () => openCreate(record),
            },
            {
              key: 'edit',
              label: t('common:button.edit'),
              icon: <EditOutlined />,
              onClick: () => openEdit(record),
            },
            {
              key: 'delete',
              label: t('common:button.delete'),
              icon: <DeleteOutlined />,
              danger: true,
              confirm: {
                title: t('deleteConfirmTitle'),
                description: t('deleteConfirmDesc', { moduleName: t('moduleName') }),
              },
              onClick: () => record.id && deleteMutation.mutate({ id: String(record.id) }),
            },
          ]}
        />
      ),
    },
  ];

  return (
    <ContentContainer heightMode="fixed" padding="16px" bottomMargin={0}>
      <div className="page-container-content flex flex-col" style={{ height: '100%' }}>
        <Space style={{ marginBottom: 12 }} wrap>
          <Input.Search
            allowClear
            placeholder={t('searchPlaceholder')}
            style={{ width: 280 }}
            onSearch={(value) => setKeyword(value)}
            onChange={(e) => setKeyword(e.target.value)}
          />
          <Button type="primary" icon={<PlusOutlined />} onClick={() => openCreate(null)}>
            {t('createRoot')}
          </Button>
          <Button icon={<ReloadOutlined />} loading={isFetching} onClick={() => refetch()}>
            {t('refresh')}
          </Button>
        </Space>

        <Table<regionservicev1_Region>
          rowKey={(record) => String(record.id)}
          size="small"
          loading={isLoading}
          columns={columns}
          dataSource={dataSource}
          pagination={false}
          scroll={{ x: 1100 }}
          expandable={{ defaultExpandAllRows: false }}
        />
      </div>

      <RegionDrawer
        open={drawerOpen}
        mode={drawerMode}
        data={editing}
        parent={parentForCreate}
        tree={tree}
        onClose={() => setDrawerOpen(false)}
        onSuccess={() => refetch()}
      />
    </ContentContainer>
  );
};

export default RegionManagement;
