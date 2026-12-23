/*
卡密商品目录 — 供「卡密记录」页展示可购买套餐、支持模型清单，并直达内嵌「卡密购买」页。
新增/调整套餐或模型只改这一个文件。
*/

export const SHOP_URL = 'https://wzyp.cn/shop/9VX65EUH'

export type ShopTierId = '1d' | '7d' | '30d'

export type ShopTier = {
  id: ShopTierId
  name: string
  period: string
  recommended?: boolean
}

export const SHOP_TIERS: ShopTier[] = [
  { id: '1d', name: '日卡', period: '24 小时畅用' },
  { id: '7d', name: '周卡', period: '7 天高速', recommended: true },
  { id: '30d', name: '月卡', period: '30 天畅用' },
]

export type ShopCategory = {
  id: 'deepseek' | 'gpt' | 'claude' | 'glm' | 'kimi'
  label: string
  prefix: string
  tagline: string
  /** 该套餐支持的最新模型清单 */
  models: string[]
  /** 每个套餐档位对应的卖点(2~3 条) */
  highlights: Record<ShopTierId, string[]>
  /** 主题色(Tailwind class 片段,亮暗自适应) */
  accent: {
    dot: string
    bar: string
    ring: string
    text: string
    soft: string
  }
}

const commonDeepseek = [
  'DeepSeek V4 Flash + V4 Pro + V4.1 Flash 全开',
  '普通月卡每日 1500 次请求 / 日卡周卡大额度畅用',
  '每日 00:00(上海)自动重置，支持免费重置',
]
const commonGpt = [
  'GPT-5.6 / GPT-6 / GPT-6.3 Astra 全系列 + Codex + 生图',
  '适配 Claude Code / Codex CLI',
]
const commonClaude = [
  'Claude Opus 4.6/4.7/4.8 + Opus 5 / 5.5 + Sonnet 4.6',
  '原生 Claude Code 直连',
]
const commonGlm = [
  'GLM-5.2 / 5.3 / 5.3 Flash / 5.4 智谱旗舰全开',
  '基础 500 次请求额度，适合智能体与编码工作流',
]
const commonKimiShort = [
  'Kimi K3 + K3.1 Pro 全开',
  '基础 500 次请求额度，长文本与代码生成利器',
]
const commonKimiMonth = [
  'Kimi K3 + K3.1 Pro 全开',
  '每天不限制次数，月限额 15000 次用光为止',
  '适合长文本处理、代码生成和日常 AI 对话',
]

export const SHOP_CATEGORIES: ShopCategory[] = [
  {
    id: 'deepseek',
    label: 'DeepSeek',
    prefix: 'DE-',
    tagline: '畅用 DeepSeek V4 全系列（Flash + Pro + V4.1 Flash），代码 / 推理性价比首选',
    models: ['deepseek-v4-flash', 'deepseek-v4-pro', 'deepseek-v4.1-flash'],
    highlights: {
      '1d': commonDeepseek,
      '7d': commonDeepseek,
      '30d': commonDeepseek,
    },
    accent: {
      dot: 'bg-blue-500',
      bar: 'from-blue-500/70 to-sky-400/70',
      ring: 'hover:border-blue-500/50',
      text: 'text-blue-600 dark:text-blue-400',
      soft: 'bg-blue-500/10 text-blue-600 dark:text-blue-300',
    },
  },
  {
    id: 'gpt',
    label: 'GPT',
    prefix: 'GP-',
    tagline: '畅用 GPT-5.6 / GPT-6 / GPT-6.3 Astra 全系列 + Codex + Image，满血不限速',
    models: [
      'gpt-5.2',
      'gpt-5.4',
      'gpt-5.4-mini',
      'gpt-5.5',
      'gpt-5.6-sol',
      'gpt-5.6-terra',
      'gpt-5.6-luna',
      'gpt-6-sol',
      'gpt-6-luna',
      'gpt-6-astra',
      'gpt-6.1-sol',
      'gpt-6.2-sol',
      'gpt-6.2-astra',
      'gpt-6.3-astra',
      'gpt-5.3-codex',
      'gpt-5.3-codex-spark',
      'gpt-image-2',
    ],
    highlights: {
      '1d': ['$250 美元额度 / 天', ...commonGpt],
      '7d': ['$1000 美元额度 / 周', ...commonGpt],
      '30d': ['整月大额度畅用', ...commonGpt],
    },
    accent: {
      dot: 'bg-purple-500',
      bar: 'from-purple-500/70 to-fuchsia-400/70',
      ring: 'hover:border-purple-500/50',
      text: 'text-purple-600 dark:text-purple-400',
      soft: 'bg-purple-500/10 text-purple-600 dark:text-purple-300',
    },
  },
  {
    id: 'claude',
    label: 'Claude',
    prefix: 'CL-',
    tagline: '畅用 Anthropic Claude（Opus 4.6/4.7/4.8 + Opus 5 / 5.5 + Sonnet 4.6），Claude Code 原生直连',
    models: [
      'claude-opus-4-6',
      'claude-opus-4-7',
      'claude-sonnet-4-6',
      'claude-opus-4-8',
      'claude-opus-5',
      'claude-opus-5-5',
      'claude-opus-5.5',
    ],
    highlights: {
      '1d': commonClaude,
      '7d': commonClaude,
      '30d': commonClaude,
    },
    accent: {
      dot: 'bg-orange-500',
      bar: 'from-orange-500/70 to-amber-400/70',
      ring: 'hover:border-orange-500/50',
      text: 'text-orange-600 dark:text-orange-400',
      soft: 'bg-orange-500/10 text-orange-600 dark:text-orange-300',
    },
  },
  {
    id: 'glm',
    label: 'GLM',
    prefix: 'GL-',
    tagline: 'GLM-5.2 / 5.3 / 5.3 Flash / 5.4 智谱旗舰，日 / 周 / 月灵活选',
    models: ['glm-5.2', 'glm-5.3', 'glm-5.3-flash', 'glm-5.4'],
    highlights: {
      '1d': commonGlm,
      '7d': commonGlm,
      '30d': commonGlm,
    },
    accent: {
      dot: 'bg-emerald-500',
      bar: 'from-emerald-500/70 to-teal-400/70',
      ring: 'hover:border-emerald-500/50',
      text: 'text-emerald-600 dark:text-emerald-400',
      soft: 'bg-emerald-500/10 text-emerald-600 dark:text-emerald-300',
    },
  },
  {
    id: 'kimi',
    label: 'Kimi',
    prefix: 'KM-',
    tagline: 'Kimi K3 / K3.1 Pro，日卡/周卡基础 500 次；月卡不限每日，月限额 15000 次',
    models: ['kimi-k3', 'kimi-k3.1-pro'],
    highlights: {
      '1d': commonKimiShort,
      '7d': commonKimiShort,
      '30d': commonKimiMonth,
    },
    accent: {
      dot: 'bg-fuchsia-500',
      bar: 'from-fuchsia-500/70 to-pink-400/70',
      ring: 'hover:border-fuchsia-500/50',
      text: 'text-fuchsia-600 dark:text-fuchsia-400',
      soft: 'bg-fuchsia-500/10 text-fuchsia-600 dark:text-fuchsia-300',
    },
  },
]

export const CATEGORY_LABELS: Record<string, string> = {
  deepseek: 'DeepSeek',
  gpt: 'GPT',
  claude: 'Claude',
  glm: 'GLM',
  kimi: 'Kimi',
}

export const PLAN_LABELS: Record<string, string> = {
  '0.5d': '体验卡',
  '1d': '日卡',
  '7d': '周卡',
  '30d': '月卡',
  '30d_light': '轻度月卡',
  '30d-unlimited': '尊享套餐',
}

export function planLabel(plan: string): string {
  return PLAN_LABELS[plan] ?? plan
}

export function categoryLabel(category: string): string {
  return CATEGORY_LABELS[category] ?? category
}
