/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.
*/
import { useCallback, useEffect, useMemo, useState } from 'react'
import { Link } from '@tanstack/react-router'
import { CheckCircle2, Loader2, Sparkles } from 'lucide-react'
import { toast } from 'sonner'
import { useStatus } from '@/hooks/use-status'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { HCaptcha } from '@/components/hcaptcha'
import { getCheckinStatus, performCheckin } from '@/features/profile/api'
import type { CheckinStatusResponse } from '@/features/profile/types'

interface CheckinExperienceDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  isAuthenticated: boolean
}

function formatRewardUsd(
  minQuota?: number,
  maxQuota?: number,
  quotaPerUnit?: number
): string {
  const unit = quotaPerUnit && quotaPerUnit > 0 ? quotaPerUnit : 500000
  const min = minQuota && minQuota > 0 ? minQuota : 750000
  const max = maxQuota && maxQuota > 0 ? maxQuota : min
  const fmt = (q: number) => {
    const val = q / unit
    return `$${val.toFixed(2).replace(/\.?0+$/, (m) => (m === '.00' ? '' : m))}`
  }
  if (max > min) {
    return `${fmt(min)} ~ ${fmt(max)}`
  }
  return `$${(min / unit).toFixed(2)}`
}

export function CheckinExperienceDialog({
  open,
  onOpenChange,
  isAuthenticated,
}: CheckinExperienceDialogProps) {
  const { status } = useStatus()
  const [loadingStatus, setLoadingStatus] = useState(false)
  const [submitting, setSubmitting] = useState(false)
  const [checkinInfo, setCheckinInfo] = useState<CheckinStatusResponse | null>(
    null
  )
  const [hcaptchaToken, setHCaptchaToken] = useState('')
  const [hcaptchaKey, setHCaptchaKey] = useState(0)
  const [awardedQuota, setAwardedQuota] = useState<number | null>(null)

  const hcaptchaEnabled = Boolean(
    (status?.hcaptcha_check ?? status?.data?.hcaptcha_check) &&
      (status?.hcaptcha_site_key ?? status?.data?.hcaptcha_site_key)
  )
  const hcaptchaSiteKey =
    (status?.hcaptcha_site_key as string | undefined) ||
    (status?.data?.hcaptcha_site_key as string | undefined) ||
    ''
  const quotaPerUnit = Number(
    status?.quota_per_unit ?? status?.data?.quota_per_unit ?? 500000
  )
  const minQuota = Number(
    checkinInfo?.min_quota ??
      status?.checkin_min_quota ??
      status?.data?.checkin_min_quota ??
      750000
  )
  const maxQuota = Number(
    checkinInfo?.max_quota ??
      status?.checkin_max_quota ??
      status?.data?.checkin_max_quota ??
      minQuota
  )

  const rewardText = useMemo(
    () => formatRewardUsd(minQuota, maxQuota, quotaPerUnit),
    [minQuota, maxQuota, quotaPerUnit]
  )

  const currentMonth = useMemo(() => {
    const now = new Date()
    return `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}`
  }, [])

  const fetchStatus = useCallback(async () => {
    if (!isAuthenticated) return
    setLoadingStatus(true)
    try {
      const res = await getCheckinStatus(currentMonth)
      if (res.success && res.data) {
        setCheckinInfo(res.data)
      }
    } catch {
      /* handled silently */
    } finally {
      setLoadingStatus(false)
    }
  }, [currentMonth, isAuthenticated])

  useEffect(() => {
    if (open) {
      setHCaptchaToken('')
      setAwardedQuota(null)
      setHCaptchaKey((k) => k + 1)
      if (isAuthenticated) {
        fetchStatus()
      }
    }
  }, [open, isAuthenticated, fetchStatus])

  const checkedInToday =
    awardedQuota !== null || checkinInfo?.stats?.checked_in_today === true

  const handleCheckin = async () => {
    if (hcaptchaEnabled && !hcaptchaToken) {
      toast.info('请先完成下方 hCaptcha 人机验证')
      return
    }
    setSubmitting(true)
    try {
      const res = await performCheckin(
        undefined,
        hcaptchaEnabled ? hcaptchaToken : undefined
      )
      if (res.success && res.data) {
        const awarded = res.data.quota_awarded
        setAwardedQuota(awarded)
        const usd = (awarded / (quotaPerUnit || 500000)).toFixed(2)
        toast.success(`签到成功！已获得 $${usd} 体验额度`)
        fetchStatus()
      } else {
        if (
          typeof res.message === 'string' &&
          (res.message.includes('hCaptcha') || res.message.includes('人机验证'))
        ) {
          setHCaptchaToken('')
          setHCaptchaKey((k) => k + 1)
        }
        toast.error(res.message || '签到失败，请重试')
      }
    } catch {
      setHCaptchaToken('')
      setHCaptchaKey((k) => k + 1)
      toast.error('签到失败，请重试')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className='border-white/12 bg-[#111114] text-[#F5F5F7] sm:max-w-md'>
        <DialogHeader>
          <DialogTitle className='flex items-center gap-2 text-lg text-[#F5F5F7]'>
            <Sparkles className='size-5 text-[#A78BFA]' />
            <span>每日签到体验</span>
            <span className='rounded-full bg-[#7C6DFF]/20 px-2.5 py-0.5 text-xs font-medium text-[#C4B5FD]'>
              +{rewardText} 额度
            </span>
          </DialogTitle>
          <DialogDescription className='text-sm text-[#A1A1AA]'>
            每个账号每日签到可获得 {rewardText} 免费体验额度，直接充入账户余额可用。
          </DialogDescription>
        </DialogHeader>

        {!isAuthenticated ? (
          <div className='space-y-4 pt-2'>
            <div className='rounded-xl border border-white/10 bg-white/[0.03] p-4 text-sm leading-relaxed text-[#D4D4D8]'>
              <p>登录后完成 hCaptcha 人机验证，即可立即领取今日 {rewardText} 体验额度。</p>
              <p className='mt-1.5 text-xs text-[#86868B]'>
                还没有账号？点击下方注册账号后即可参与每日签到体验。
              </p>
            </div>
            <div className='flex flex-col gap-2.5 sm:flex-row'>
              <Link
                to='/sign-in'
                search={{ redirect: '/profile' }}
                onClick={() => onOpenChange(false)}
                className='inline-flex h-10 flex-1 items-center justify-center rounded-full bg-[#F5F5F7] px-5 text-sm font-medium text-[#000000] transition hover:bg-white'
              >
                登录并签到
              </Link>
              <Link
                to='/sign-up'
                onClick={() => onOpenChange(false)}
                className='inline-flex h-10 flex-1 items-center justify-center rounded-full border border-white/15 bg-white/[0.06] px-5 text-sm font-medium text-[#F5F5F7] transition hover:bg-white/[0.12]'
              >
                注册新账号
              </Link>
            </div>
          </div>
        ) : loadingStatus ? (
          <div className='flex items-center justify-center gap-2 py-8 text-sm text-[#A1A1AA]'>
            <Loader2 className='size-4 animate-spin' />
            <span>正在获取签到状态...</span>
          </div>
        ) : checkedInToday ? (
          <div className='space-y-4 pt-2'>
            <div className='flex items-start gap-3 rounded-xl border border-emerald-500/25 bg-emerald-500/10 p-4'>
              <CheckCircle2 className='mt-0.5 size-5 shrink-0 text-emerald-400' />
              <div className='text-sm'>
                <div className='font-medium text-emerald-300'>
                  {awardedQuota !== null
                    ? `签到成功！已领取 $${(awardedQuota / (quotaPerUnit || 500000)).toFixed(2)} 额度`
                    : '今日已完成签到'}
                </div>
                <p className='mt-1 text-xs text-[#A1A1AA]'>
                  累计签到 {checkinInfo?.stats?.total_checkins ?? 1} 次 · 明天可继续签到领取 {rewardText}
                </p>
              </div>
            </div>
            <div className='flex flex-col gap-2.5 sm:flex-row'>
              <Link
                to='/dashboard'
                onClick={() => onOpenChange(false)}
                className='inline-flex h-10 flex-1 items-center justify-center rounded-full bg-[#F5F5F7] px-5 text-sm font-medium text-[#000000] transition hover:bg-white'
              >
                进入控制台
              </Link>
              <Link
                to='/profile'
                onClick={() => onOpenChange(false)}
                className='inline-flex h-10 flex-1 items-center justify-center rounded-full border border-white/15 bg-white/[0.06] px-5 text-sm font-medium text-[#F5F5F7] transition hover:bg-white/[0.12]'
              >
                查看签到日历
              </Link>
            </div>
          </div>
        ) : (
          <div className='space-y-4 pt-2'>
            {hcaptchaEnabled && (
              <div className='flex flex-col items-center rounded-xl border border-white/10 bg-white/[0.03] px-3 py-4'>
                <p className='mb-3 text-xs text-[#A1A1AA]'>
                  请先完成人机验证后再点击领取
                </p>
                <HCaptcha
                  key={hcaptchaKey}
                  siteKey={hcaptchaSiteKey}
                  theme='dark'
                  onVerify={setHCaptchaToken}
                  onExpire={() => setHCaptchaToken('')}
                  onError={() => setHCaptchaToken('')}
                />
              </div>
            )}

            <button
              type='button'
              disabled={submitting || (hcaptchaEnabled && !hcaptchaToken)}
              onClick={handleCheckin}
              className='inline-flex h-11 w-full items-center justify-center gap-2 rounded-full bg-[#F5F5F7] px-6 text-sm font-medium text-[#000000] transition hover:bg-white disabled:cursor-not-allowed disabled:opacity-50'
            >
              {submitting ? (
                <>
                  <Loader2 className='size-4 animate-spin' />
                  <span>签到中...</span>
                </>
              ) : (
                <>
                  <Sparkles className='size-4' />
                  <span>立即签到领取 {rewardText} 额度</span>
                </>
              )}
            </button>
          </div>
        )}
      </DialogContent>
    </Dialog>
  )
}
