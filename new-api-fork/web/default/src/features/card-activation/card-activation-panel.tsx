/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.
*/
import { useState, type ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import {
  BadgeCheck,
  Check,
  Copy,
  Cpu,
  Eye,
  EyeOff,
  KeyRound,
  Link2,
  ShieldAlert,
} from 'lucide-react'
import { formatTimestampToDate } from '@/lib/format'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { categoryLabel, planLabel } from '@/features/shop/products'
import { activateCard } from './api'
import type { ActivatedCard } from './types'

function CopyField({
  icon,
  label,
  value,
  mono = true,
  secret = false,
}: {
  icon: ReactNode
  label: string
  value: string
  mono?: boolean
  secret?: boolean
}) {
  const { t } = useTranslation()
  const [copied, setCopied] = useState(false)
  const [revealed, setRevealed] = useState(!secret)

  async function copy() {
    try {
      await navigator.clipboard.writeText(value)
      setCopied(true)
      toast.success(t('Copied'))
      window.setTimeout(() => setCopied(false), 1500)
      return
    } catch {
      // navigator.clipboard not available under HTTP, fallback below
    }
    try {
      const textarea = document.createElement('textarea')
      textarea.value = value
      textarea.style.position = 'fixed'
      textarea.style.opacity = '0'
      document.body.appendChild(textarea)
      textarea.select()
      document.execCommand('copy')
      textarea.remove()
      setCopied(true)
      toast.success(t('Copied'))
      window.setTimeout(() => setCopied(false), 1500)
    } catch {
      toast.error(t('Copy failed'))
    }
  }

  const shown = revealed
    ? value
    : '•'.repeat(Math.min(40, Math.max(12, value.length)))

  return (
    <div>
      <div className='text-muted-foreground mb-1.5 flex items-center gap-1.5 text-xs font-medium'>
        {icon}
        {label}
      </div>
      <div className='bg-muted/50 flex items-center gap-2 rounded-lg border p-2'>
        <code
          className={`flex-1 truncate text-sm ${mono ? 'font-mono' : ''}`}
          title={revealed ? value : undefined}
        >
          {shown}
        </code>
        {secret && (
          <Button
            type='button'
            variant='ghost'
            size='icon-sm'
            onClick={() => setRevealed((v) => !v)}
            aria-label={revealed ? 'hide' : 'reveal'}
          >
            {revealed ? (
              <EyeOff className='size-4' />
            ) : (
              <Eye className='size-4' />
            )}
          </Button>
        )}
        <Button
          type='button'
          variant='ghost'
          size='icon-sm'
          onClick={copy}
          aria-label='copy'
        >
          {copied ? (
            <Check className='size-4 text-emerald-500' />
          ) : (
            <Copy className='size-4' />
          )}
        </Button>
      </div>
    </div>
  )
}

function ActivationResult({
  result,
  alreadyActivated,
}: {
  result: ActivatedCard
  alreadyActivated: boolean
}) {
  const { t } = useTranslation()
  const models = result.models ?? []

  return (
    <Card className='border-emerald-500/30'>
      <CardHeader>
        <CardTitle className='flex flex-wrap items-center gap-2'>
          <BadgeCheck className='size-5 text-emerald-500' />
          {alreadyActivated
            ? t('Card already activated')
            : t('Activated successfully')}
          {result.category && (
            <Badge variant='outline'>{categoryLabel(result.category)}</Badge>
          )}
          <Badge variant='outline'>{planLabel(result.plan)}</Badge>
        </CardTitle>
        <CardDescription>
          {t(
            'Paste the key and base URL below into your client to start using it.'
          )}
        </CardDescription>
      </CardHeader>
      <CardContent className='space-y-4'>
        <CopyField
          icon={<Link2 className='size-3.5' />}
          label={t('Base URL (request address)')}
          value={result.base_url}
        />
        <CopyField
          icon={<KeyRound className='size-3.5' />}
          label={t('API Key')}
          value={result.api_key}
          secret
        />

        {models.length > 0 && (
          <div>
            <div className='text-muted-foreground mb-1.5 flex items-center gap-1.5 text-xs font-medium'>
              <Cpu className='size-3.5' />
              支持模型（{models.length}）
            </div>
            <div className='flex flex-wrap gap-1.5'>
              {models.map((m) => (
                <span
                  key={m}
                  className='bg-muted/50 text-foreground rounded-md border px-2 py-0.5 font-mono text-xs'
                >
                  {m}
                </span>
              ))}
            </div>
          </div>
        )}

        <div className='text-muted-foreground grid grid-cols-2 gap-2 text-xs sm:grid-cols-3'>
          <div>
            <div className='opacity-70'>{t('Activated at')}</div>
            <div className='text-foreground'>
              {formatTimestampToDate(result.activated_at ?? 0)}
            </div>
          </div>
          <div>
            <div className='opacity-70'>{t('Expires at')}</div>
            <div className='text-foreground'>
              {result.expires_at
                ? formatTimestampToDate(result.expires_at)
                : t('No expiry')}
            </div>
          </div>
          {typeof result.rph === 'number' && result.rph > 0 && (
            <div>
              <div className='opacity-70'>RPH</div>
              <div className='text-foreground'>{result.rph}</div>
            </div>
          )}
        </div>

        <div className='flex items-start gap-2 rounded-lg border border-amber-500/30 bg-amber-500/5 p-3 text-xs text-amber-700 dark:text-amber-400'>
          <ShieldAlert className='mt-0.5 size-3.5 shrink-0' />
          <span>
            {t(
              'Keep your key safe. If leaked, delete it and create a new one immediately.'
            )}
          </span>
        </div>
      </CardContent>
    </Card>
  )
}

export function CardActivationPanel() {
  const { t } = useTranslation()
  const [cardCode, setCardCode] = useState('')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [result, setResult] = useState<ActivatedCard | null>(null)
  const [alreadyActivated, setAlreadyActivated] = useState(false)

  async function submit() {
    const normalized = cardCode.trim()
    if (!normalized) {
      setError(t('Please enter card code'))
      return
    }
    setLoading(true)
    setError('')
    try {
      const res = await activateCard({ card_code: normalized })
      if (!res.success || !res.data?.data) {
        const message = res.message || t('Activation failed')
        setError(message)
        setResult(null)
        toast.error(message)
        return
      }
      setResult(res.data.data)
      setAlreadyActivated(Boolean(res.data.already_activated))
      toast.success(
        res.data.already_activated
          ? t('Card already activated')
          : t('Activated successfully')
      )
    } catch {
      const message = t('Activation failed')
      setError(message)
      setResult(null)
      toast.error(message)
    } finally {
      setLoading(false)
    }
  }

  return (
    <div id='card-activation-panel' className='space-y-4'>
      <Card>
        <CardHeader>
          <CardTitle>{t('Activate a card')}</CardTitle>
          <CardDescription>
            {t(
              'Paste a card code purchased from the store to activate it instantly.'
            )}
          </CardDescription>
        </CardHeader>
        <CardContent>
          <form
            className='flex flex-col gap-3 sm:flex-row'
            onSubmit={(event) => {
              event.preventDefault()
              void submit()
            }}
          >
            <Input
              value={cardCode}
              onChange={(event) => setCardCode(event.target.value)}
              placeholder='请输入卡密（支持 DE- / GP- / CL- / GL- / KM- 开头）'
              className='font-mono'
            />
            <Button type='submit' disabled={loading}>
              <KeyRound className='size-3.5' />
              {loading ? t('Activating...') : t('Activate')}
            </Button>
          </form>
          {error && (
            <div className='text-destructive mt-3 text-sm'>{error}</div>
          )}
        </CardContent>
      </Card>

      {result && (
        <ActivationResult
          result={result}
          alreadyActivated={alreadyActivated}
        />
      )}
    </div>
  )
}
