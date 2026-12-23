/*
Copyright (C) 2023-2026 QuantumNous
*/
import { useCallback, useState } from 'react'
import { RefreshCw, Search, Wallet } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { useAuthStore } from '@/stores/auth-store'
import { formatQuota } from '@/lib/format'
import dayjs from '@/lib/dayjs'
import { cn } from '@/lib/utils'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Skeleton } from '@/components/ui/skeleton'
import { getUserProfile } from '@/features/profile/api'

type TokenUsageData = {
  name?: string
  total_granted?: number
  total_used?: number
  total_available?: number
  unlimited_quota?: boolean
  expires_at?: number
}

function normalizeApiKey(raw: string): string {
  let key = raw.trim()
  if (key.toLowerCase().startsWith('bearer ')) {
    key = key.slice(7).trim()
  }
  if (key && !key.startsWith('sk-')) {
    key = `sk-${key}`
  }
  return key
}

function formatExpiry(expiresAt: number | undefined, neverLabel: string): string {
  if (!expiresAt || expiresAt <= 0) return neverLabel
  const ms = expiresAt > 1e12 ? expiresAt : expiresAt * 1000
  return dayjs(ms).format('YYYY-MM-DD HH:mm')
}

export function BalanceQueryPanel() {
  const { t } = useTranslation()
  const user = useAuthStore((state) => state.auth.user)
  const setUser = useAuthStore((state) => state.auth.setUser)
  const remainQuota = Number(user?.quota ?? 0)
  const usedQuota = Number(user?.used_quota ?? 0)

  const [refreshing, setRefreshing] = useState(false)
  const [keyInput, setKeyInput] = useState('')
  const [querying, setQuerying] = useState(false)
  const [queryError, setQueryError] = useState<string | null>(null)
  const [tokenUsage, setTokenUsage] = useState<TokenUsageData | null>(null)

  const refreshAccount = useCallback(async () => {
    setRefreshing(true)
    try {
      const res = await getUserProfile()
      if (res?.success && res.data) {
        setUser({
          ...(user ?? {
            id: res.data.id,
            username: res.data.username,
            role: res.data.role,
          }),
          ...res.data,
        })
      }
    } finally {
      setRefreshing(false)
    }
  }, [setUser, user])

  const queryKeyBalance = useCallback(async () => {
    const key = normalizeApiKey(keyInput)
    if (!key || key === 'sk-') {
      setQueryError(t('Enter an API key first'))
      setTokenUsage(null)
      return
    }
    setQuerying(true)
    setQueryError(null)
    setTokenUsage(null)
    try {
      const res = await fetch('/api/usage/token/', {
        method: 'GET',
        headers: { Authorization: `Bearer ${key}` },
        credentials: 'omit',
      })
      const json = (await res.json().catch(() => null)) as {
        code?: boolean
        success?: boolean
        message?: string
        data?: TokenUsageData
      } | null
      if (!res.ok || !json || (json.code !== true && json.success !== true) || !json.data) {
        setQueryError(
          json?.message || t('Invalid or unknown API key')
        )
        return
      }
      setTokenUsage(json.data)
    } catch {
      setQueryError(t('Invalid or unknown API key'))
    } finally {
      setQuerying(false)
    }
  }, [keyInput, t])

  return (
    <div className='overflow-hidden rounded-lg border'>
      <div className='grid gap-0 lg:grid-cols-[minmax(0,16rem)_minmax(0,1fr)]'>
        <div className='bg-warning/10 px-3 py-3 sm:px-5 sm:py-4'>
          <div className='flex items-center justify-between gap-2'>
            <div className='flex min-w-0 items-center gap-2'>
              <Wallet className='text-muted-foreground/60 size-3.5 shrink-0' />
              <div className='text-muted-foreground truncate text-xs font-medium tracking-wider uppercase'>
                {t('Current balance')}
              </div>
            </div>
            <Button
              type='button'
              variant='ghost'
              size='icon-xs'
              onClick={() => void refreshAccount()}
              disabled={refreshing}
              aria-label={t('Refresh')}
            >
              <RefreshCw className={cn('size-3.5', refreshing && 'animate-spin')} />
            </Button>
          </div>
          {user == null ? (
            <div className='mt-2 space-y-1.5'>
              <Skeleton className='h-7 w-24' />
              <Skeleton className='h-3.5 w-28' />
            </div>
          ) : (
            <>
              <div className='text-foreground mt-1.5 font-mono text-lg font-bold tracking-tight tabular-nums sm:mt-2 sm:text-2xl'>
                {formatQuota(remainQuota)}
              </div>
              <div className='text-muted-foreground/60 mt-1 text-xs'>
                {t('Account remaining quota')}
                {usedQuota > 0 ? ` · ${t('Used')} ${formatQuota(usedQuota)}` : ''}
              </div>
            </>
          )}
        </div>

        <div className='border-t px-3 py-3 sm:px-5 sm:py-4 lg:border-t-0 lg:border-l'>
          <div className='flex items-center gap-2'>
            <Search className='text-muted-foreground/60 size-3.5 shrink-0' />
            <div className='text-muted-foreground truncate text-xs font-medium tracking-wider uppercase'>
              {t('Query key balance')}
            </div>
          </div>
          <form
            className='mt-2 flex flex-col gap-2 sm:flex-row'
            onSubmit={(event) => {
              event.preventDefault()
              void queryKeyBalance()
            }}
          >
            <Input
              value={keyInput}
              onChange={(event) => setKeyInput(event.target.value)}
              placeholder={t('Paste API key to check remaining quota')}
              autoComplete='off'
              spellCheck={false}
              className='font-mono'
              aria-label={t('API Key')}
            />
            <Button type='submit' disabled={querying} className='sm:w-28'>
              {querying ? t('Querying...') : t('Check balance')}
            </Button>
          </form>

          {queryError ? (
            <p className='text-destructive mt-2 text-xs'>{queryError}</p>
          ) : null}

          {tokenUsage ? (
            <div className='mt-2 grid grid-cols-2 gap-2 sm:grid-cols-4'>
              <div className='bg-muted/40 rounded-md px-2.5 py-2'>
                <div className='text-muted-foreground text-[11px]'>
                  {t('Token name')}
                </div>
                <div className='mt-0.5 truncate text-xs font-semibold'>
                  {tokenUsage.name || '-'}
                </div>
              </div>
              <div className='bg-muted/40 rounded-md px-2.5 py-2'>
                <div className='text-muted-foreground text-[11px]'>
                  {t('Remaining quota')}
                </div>
                <div className='mt-0.5 font-mono text-xs font-semibold tabular-nums'>
                  {tokenUsage.unlimited_quota
                    ? t('Unlimited')
                    : formatQuota(Number(tokenUsage.total_available ?? 0))}
                </div>
              </div>
              <div className='bg-muted/40 rounded-md px-2.5 py-2'>
                <div className='text-muted-foreground text-[11px]'>
                  {t('Used')}
                </div>
                <div className='mt-0.5 font-mono text-xs font-semibold tabular-nums'>
                  {formatQuota(Number(tokenUsage.total_used ?? 0))}
                </div>
              </div>
              <div className='bg-muted/40 rounded-md px-2.5 py-2'>
                <div className='text-muted-foreground text-[11px]'>
                  {t('Expires')}
                </div>
                <div className='mt-0.5 truncate text-xs font-semibold'>
                  {formatExpiry(tokenUsage.expires_at, t('Never expires'))}
                </div>
              </div>
            </div>
          ) : null}
        </div>
      </div>
    </div>
  )
}
