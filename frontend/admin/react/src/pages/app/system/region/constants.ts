import type { TFunction } from 'i18next';

/** 区域层级（与后端 Region.Level 一致） */
export const REGION_LEVELS = ['PROVINCE', 'CITY', 'AREA'] as const;
export type RegionLevel = (typeof REGION_LEVELS)[number];

export function levelLabel(t: TFunction, level?: string): string {
  switch (level) {
    case 'PROVINCE':
      return t('levelMap.PROVINCE');
    case 'CITY':
      return t('levelMap.CITY');
    case 'AREA':
      return t('levelMap.AREA');
    default:
      return '-';
  }
}

export function levelColor(level?: string): string {
  switch (level) {
    case 'PROVINCE':
      return 'blue';
    case 'CITY':
      return 'cyan';
    case 'AREA':
      return 'default';
    default:
      return 'default';
  }
}

/** 由父区域推导子区域层级：省 → 市 → 区县（固定三级，不支持第四级） */
export function deriveChildLevel(parentLevel?: string): RegionLevel | null {
  if (!parentLevel) return 'PROVINCE';
  if (parentLevel === 'PROVINCE') return 'CITY';
  if (parentLevel === 'CITY') return 'AREA';
  return null;
}

export function enableBoolOptions(t: TFunction) {
  return [
    { value: true, label: t('statusMap.true') },
    { value: false, label: t('statusMap.false') },
  ];
}
