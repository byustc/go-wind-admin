import { useEffect, useMemo, useRef, useState } from 'react';
import type { ProFormInstance } from '@ant-design/pro-components';
import {
  DrawerForm,
  ProFormDigit,
  ProFormRadio,
  ProFormText,
  ProFormTextArea,
  ProFormTreeSelect,
} from '@ant-design/pro-components';
import { App } from 'antd';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';

import type { regionservicev1_Region } from '@/api/generated/admin/service/v1';
import { useCreateRegion, useUpdateRegion } from '@/api/hooks/region';
import { useDrawerCloseGuard } from '@/components/common/use-drawer-close-guard';
import { deriveChildLevel, enableBoolOptions } from './constants';

interface RegionDrawerProps {
  open: boolean;
  mode: 'create' | 'edit';
  /** 编辑对象 */
  data?: regionservicev1_Region | null;
  /** 新增子区域时的父区域（为空表示新增省级） */
  parent?: regionservicev1_Region | null;
  /** 完整区域树，用于上级选择 */
  tree: regionservicev1_Region[];
  onClose: () => void;
  onSuccess: () => void;
}

interface TreeOption {
  title: string;
  value: string;
  disabled: boolean;
  children?: TreeOption[];
}

/** 区域新增/编辑抽屉。层级由上级推导（省 → 市 → 区县），编辑时不允许改上级与层级。 */
const RegionDrawer: React.FC<RegionDrawerProps> = ({
  open,
  mode,
  data,
  parent,
  tree,
  onClose,
  onSuccess,
}) => {
  const { t } = useTranslation('region');
  const formRef = useRef<ProFormInstance>(null);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  // 关闭守卫：遮罩/ESC/X/取消统一，脏数据先确认（docs/form_drawer_close_guard.md）
  const { guardClose, handleValuesChange } = useDrawerCloseGuard(open, onClose);

  const [confirmLoading, setConfirmLoading] = useState(false);

  const parentOptions = useMemo<TreeOption[]>(() => {
    const toOption = (node: regionservicev1_Region): TreeOption => ({
      title: `${node.name ?? ''}（${node.code ?? ''}）`,
      value: String(node.id),
      // 区县下不能再挂子级
      disabled: node.level === 'AREA',
      children: (node.children ?? []).map(toOption),
    });
    return tree.map(toOption);
  }, [tree]);

  const selectedParent = useMemo(() => {
    if (!parent?.id) return null;
    return parent;
  }, [parent]);

  const childLevel = deriveChildLevel(selectedParent?.level);

  useEffect(() => {
    if (!open) return;
    if (mode === 'edit' && data) {
      const timer = setTimeout(() => {
        formRef.current?.setFieldsValue({
          code: data.code ?? '',
          name: data.name ?? '',
          letter: data.letter ?? '',
          spelling: data.spelling ?? '',
          acronym: data.acronym ?? '',
          sortOrder: data.sortOrder ?? 1,
          isEnabled: data.isEnabled ?? true,
          description: data.description ?? '',
          remark: data.remark ?? '',
        });
      }, 0);
      return () => clearTimeout(timer);
    }
    const timer = setTimeout(() => {
      formRef.current?.setFieldsValue({
        parentId: parent?.id ? String(parent.id) : undefined,
        sortOrder: 1,
        isEnabled: true,
      });
    }, 0);
    return () => clearTimeout(timer);
  }, [open, mode, data, parent]);

  const createMutation = useCreateRegion({
    onSuccess: () => {
      message.success(t('createSuccess'));
      queryClient.invalidateQueries({ queryKey: ['regionTree'] });
      onSuccess();
      onClose();
    },
    onError: (error: Error) => {
      message.error(error.message || t('createFailed'));
    },
  });

  const updateMutation = useUpdateRegion({
    onSuccess: () => {
      message.success(t('updateSuccess'));
      queryClient.invalidateQueries({ queryKey: ['regionTree'] });
      onSuccess();
      onClose();
    },
    onError: (error: Error) => {
      message.error(error.message || t('updateFailed'));
    },
  });

  const handleSubmit = async (values: Record<string, any>) => {
    try {
      setConfirmLoading(true);
      if (mode === 'edit' && data?.id) {
        const { parentId: _ignored, ...rest } = values;
        await updateMutation.mutateAsync({ id: String(data.id), values: rest });
      } else {
        const { parentId, ...rest } = values;
        const parentNode = parentId
          ? findNode(tree, String(parentId))
          : selectedParent;
        const level = deriveChildLevel(parentNode?.level);
        if (!level) {
          message.error(t('invalidParent'));
          return false;
        }
        await createMutation.mutateAsync({
          data: {
            ...rest,
            parentId: parentNode?.id ? String(parentNode.id) : undefined,
            level,
          } as any,
        });
      }
      return true;
    } catch {
      return false;
    } finally {
      setConfirmLoading(false);
    }
  };

  return (
    <DrawerForm
      formRef={formRef}
      title={mode === 'create' ? t('create') : t('edit')}
      open={open}
      onValuesChange={handleValuesChange}
      initialValues={{ sortOrder: 1, isEnabled: true }}
      onFinish={handleSubmit}
      submitter={{
        searchConfig: {
          submitText: t('common:button.submit'),
          resetText: t('common:button.cancel'),
        },
        submitButtonProps: {
          loading: confirmLoading || createMutation.isPending || updateMutation.isPending,
        },
        resetButtonProps: { onClick: guardClose },
      }}
      drawerProps={{ destroyOnHidden: true, onClose: guardClose, placement: 'left', size: 600 }}
      layout="horizontal"
      labelCol={{ flex: '0 0 120px' }}
      wrapperCol={{ flex: 'auto' }}
    >
      {mode === 'create' && (
        <ProFormTreeSelect
          name="parentId"
          label={t('parent')}
          placeholder={t('parentPlaceholder')}
          rules={[{ required: !selectedParent, message: t('requiredParent') }]}
          fieldProps={{
            allowClear: true,
            treeData: parentOptions,
            showSearch: true,
            treeNodeFilterProp: 'title',
          }}
          extra={childLevel ? t('levelWillBe', { level: t(`levelMap.${childLevel}`) }) : undefined}
        />
      )}

      <ProFormText
        name="code"
        label={t('code')}
        placeholder={t('codePlaceholder')}
        rules={[
          { required: true, message: t('requiredCode') },
          { max: 6, message: t('codeMaxLength') },
        ]}
        fieldProps={{ allowClear: true, maxLength: 6 }}
      />

      <ProFormText
        name="name"
        label={t('name')}
        placeholder={t('namePlaceholder')}
        rules={[{ required: true, message: t('requiredName') }]}
        fieldProps={{ allowClear: true }}
      />

      <ProFormText
        name="letter"
        label={t('letter')}
        placeholder={t('letterPlaceholder')}
        fieldProps={{ allowClear: true, maxLength: 1 }}
      />

      <ProFormText
        name="spelling"
        label={t('spelling')}
        placeholder={t('spellingPlaceholder')}
        fieldProps={{ allowClear: true, maxLength: 20 }}
      />

      <ProFormText
        name="acronym"
        label={t('acronym')}
        placeholder={t('acronymPlaceholder')}
        fieldProps={{ allowClear: true, maxLength: 4 }}
      />

      <ProFormDigit
        name="sortOrder"
        label={t('sortOrder')}
        placeholder={t('sortOrderPlaceholder')}
        fieldProps={{ precision: 0, min: 0 }}
      />

      <ProFormRadio.Group
        name="isEnabled"
        label={t('status')}
        rules={[{ required: true, message: t('requiredStatus') }]}
        options={enableBoolOptions(t)}
        fieldProps={{ optionType: 'button', buttonStyle: 'solid' }}
      />

      <ProFormTextArea
        name="description"
        label={t('description')}
        placeholder={t('descriptionPlaceholder')}
        fieldProps={{ rows: 2, allowClear: true }}
      />

      <ProFormTextArea
        name="remark"
        label={t('remark')}
        placeholder={t('remarkPlaceholder')}
        fieldProps={{ rows: 2, allowClear: true }}
      />
    </DrawerForm>
  );
};

/** 在树中按 id 查找节点 */
function findNode(
  nodes: regionservicev1_Region[],
  id: string,
): regionservicev1_Region | null {
  for (const node of nodes) {
    if (String(node.id) === id) return node;
    const hit = findNode(node.children ?? [], id);
    if (hit) return hit;
  }
  return null;
}

export default RegionDrawer;
