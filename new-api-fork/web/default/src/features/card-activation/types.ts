export type ActivatedCard = {
  api_key: string
  base_url: string
  card_ref?: string
  category: string | null
  category_label: string | null
  plan: string
  plan_days: number
  has_codex?: boolean
  rph?: number
  activated_at: number | null
  expires_at: number | null
  models?: string[]
}

export type CardActivationData = {
  already_activated: boolean
  data: ActivatedCard
}

export type CardActivationResponse = {
  success: boolean
  message?: string
  data?: CardActivationData
}
