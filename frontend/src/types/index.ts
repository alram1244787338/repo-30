export interface LabelVersion {
  id: number
  code: string
  name: string
  status: string
  owner: string
  label_revision: string
  created_at: string
  updated_at: string
  remark: string
}

export interface IngredientDeclaration {
  id: number
  code: string
  name: string
  status: string
  owner: string
  declaration: string
  created_at: string
  updated_at: string
  remark: string
}

export interface NutritionFact {
  id: number
  code: string
  name: string
  status: string
  owner: string
  nutrition_data: Record<string, unknown>
  created_at: string
  updated_at: string
  remark: string
}

export interface PackageSpec {
  id: number
  code: string
  name: string
  status: string
  owner: string
  material_code: string
  created_at: string
  updated_at: string
  remark: string
}

export interface ReviewOpinion {
  id: number
  code: string
  name: string
  status: string
  owner: string
  effective_batch: string
  label_version_id: number | null
  content: string
  stage: string
  anomaly_type: string
  created_at: string
  updated_at: string
  remark: string
}

export interface ApplicableProduct {
  id: number
  code: string
  name: string
  status: string
  owner: string
  label_revision: string
  label_version_id: number | null
  created_at: string
  updated_at: string
  remark: string
}

export interface EffectiveDate {
  id: number
  code: string
  name: string
  status: string
  owner: string
  declaration: string
  effective_date: string
  label_version_id: number | null
  created_at: string
  updated_at: string
  remark: string
}

export interface ProcessingRecord {
  id: number
  code: string
  name: string
  status: string
  owner: string
  nutrition_data: Record<string, unknown>
  action: string
  entity_type: string
  entity_id: number
  created_at: string
  updated_at: string
  remark: string
}

export interface ExceptionEvent {
  id: number
  code: string
  name: string
  status: string
  owner: string
  material_code: string
  priority: string
  exception_type: string
  description: string
  label_version_id: number | null
  assignee: string
  closed_at: string | null
  created_at: string
  updated_at: string
  remark: string
}

export interface ConfigSetting {
  id: number
  key: string
  value: Record<string, unknown>
  category: string
  description: string
  created_at: string
  updated_at: string
}

export interface APIResponse<T = unknown> {
  success: boolean
  data?: T
  error?: string
  message?: string
}

export interface PaginatedResponse<T = unknown> {
  success: boolean
  data: T[]
  total: number
  page: number
  per_page: number
}

export interface DashboardStats {
  replacement_timeliness: number
  review_return_rate: number
  product_coverage: number
  pending_items: number
  return_rate_breakdown: ReturnRateBreakdown
  risk_overview: RiskItem[]
}

export interface ReturnRateBreakdown {
  normal: number
  anomaly: number
  timeout: number
  manual_adjustment: number
}

export interface RiskItem {
  label_version_id: number
  code: string
  name: string
  risk_score: number
  risk_level: string
}

export interface RiskCalculateResult {
  label_version_id: number
  risk_score: number
  risk_level: string
  explanations: RiskExplanation[]
}

export interface RiskExplanation {
  factor: string
  score: number
  weight: number
  weighted: number
  detail: string
}

export interface TimelineEvent {
  id: number
  entity_type: string
  entity_id: number
  action: string
  description: string
  operator: string
  created_at: string
}

export interface ReportData {
  trend_data: TrendItem[]
  ranking_data: RankingItem[]
  closure_rate_data: ClosureRateItem[]
}

export interface TrendItem {
  period: string
  value: number
}

export interface RankingItem {
  name: string
  score: number
}

export interface ClosureRateItem {
  category: string
  total: number
  closed: number
  closure_rate: number
}

export interface PaginationQuery {
  page?: number
  page_size?: number
  status?: string
  owner?: string
  keyword?: string
}

export type StatusType = 'draft' | 'under_review' | 'approved' | 'rejected' | 'frozen' | 'effective' | 'replaced' | 'archived' | 'open' | 'assigned' | 'closed' | 'pending' | 'planned' | 'conflict' | 'expired' | 'active' | 'inactive' | 'in_progress' | 'completed'

export const STATUS_LABELS: Record<string, string> = {
  draft: '草稿',
  under_review: '审核中',
  approved: '已批准',
  rejected: '已退回',
  frozen: '已冻结',
  effective: '已生效',
  replaced: '已替换',
  archived: '已归档',
  open: '待处理',
  assigned: '已分派',
  closed: '已关闭',
  pending: '待审核',
  planned: '计划中',
  conflict: '冲突',
  expired: '已过期',
  active: '活跃',
  inactive: '停用',
  in_progress: '进行中',
  completed: '已完成',
}

export const EXCEPTION_TYPE_LABELS: Record<string, string> = {
  old_version_misuse: '旧版误用',
  ingredient_inconsistent: '配料声明不一致',
  effective_date_conflict: '生效日期冲突',
  review_timeout: '审核超时',
  material_code_error: '包材编码错误',
  nutrition_conflict: '营养成分表冲突',
  revision_error: '标签版次错乱',
}

export const PRIORITY_LABELS: Record<string, string> = {
  high: '高',
  medium: '中',
  low: '低',
}

export const ANOMALY_TYPE_LABELS: Record<string, string> = {
  normal: '正常',
  ingredient_inconsistent: '配料声明不一致',
  timeout: '超时',
  manual_adjustment: '人工调整',
}

export const STAGE_LABELS: Record<string, string> = {
  collection: '收集',
  initial_review: '初审',
  final_review: '终审',
  completed: '已完成',
}
