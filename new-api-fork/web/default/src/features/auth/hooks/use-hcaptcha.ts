/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.
*/
import { useCallback, useState } from 'react'
import { toast } from 'sonner'
import { useStatus } from '@/hooks/use-status'

/**
 * Hook for managing hCaptcha verification
 */
export function useHCaptcha() {
  const { status } = useStatus()
  const [hcaptchaToken, setHCaptchaToken] = useState('')
  const [hcaptchaWidgetKey, setHCaptchaWidgetKey] = useState(0)

  const hcaptchaCheck = Boolean(
    status?.hcaptcha_check ?? status?.data?.hcaptcha_check
  )
  const hcaptchaSiteKey =
    (status?.hcaptcha_site_key as string | undefined) ||
    (status?.data?.hcaptcha_site_key as string | undefined) ||
    ''

  const isHCaptchaEnabled = Boolean(hcaptchaCheck && hcaptchaSiteKey)

  const resetHCaptcha = useCallback(() => {
    setHCaptchaToken('')
    setHCaptchaWidgetKey((k) => k + 1)
  }, [])

  const validateHCaptcha = useCallback((): boolean => {
    if (isHCaptchaEnabled && !hcaptchaToken) {
      toast.info('请先完成 hCaptcha 人机验证')
      return false
    }
    return true
  }, [isHCaptchaEnabled, hcaptchaToken])

  return {
    isHCaptchaEnabled,
    hcaptchaSiteKey,
    hcaptchaToken,
    hcaptchaWidgetKey,
    setHCaptchaToken,
    resetHCaptcha,
    validateHCaptcha,
  }
}
