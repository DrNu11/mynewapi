import { api } from '@/lib/api'
import type { CardActivationResponse } from './types'

export async function activateCard(params: {
  card_code: string
}): Promise<CardActivationResponse> {
  const res = await api.post('/api/card-activation/activate', params)
  return res.data
}
