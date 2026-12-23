/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.
*/
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useNavigate } from '@tanstack/react-router'
import {
  ExternalLink,
  Globe,
  KeyRound,
  RefreshCw,
} from 'lucide-react'
import { Button } from '@/components/ui/button'
import { SectionPageLayout } from '@/components/layout'
import { SHOP_URL } from '@/features/shop/products'

export function CardActivation() {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const [iframeKey, setIframeKey] = useState(0)

  return (
    <SectionPageLayout>
      <SectionPageLayout.Title>{t('Card Shop')}</SectionPageLayout.Title>
      <SectionPageLayout.Description>
        {t(
          'Browse and purchase cards directly below without leaving the page. After purchasing, activate your card on the Card Records page.'
        )}
      </SectionPageLayout.Description>
      <SectionPageLayout.Content>
        <div className='bg-card overflow-hidden rounded-xl border shadow-sm'>
          {/* 内嵌浏览器顶部工具栏 */}
          <div className='bg-muted/40 flex flex-wrap items-center justify-between gap-2 border-b px-3 py-2'>
            <div className='bg-background text-muted-foreground flex min-w-0 flex-1 items-center gap-2 rounded-lg border px-2.5 py-1.5 text-xs'>
              <Globe className='size-3.5 shrink-0 text-emerald-500' />
              <span className='truncate font-mono'>{SHOP_URL}</span>
            </div>
            <div className='flex shrink-0 items-center gap-2'>
              <Button
                type='button'
                variant='outline'
                size='sm'
                onClick={() => setIframeKey((k) => k + 1)}
              >
                <RefreshCw className='size-3.5' />
                {t('Refresh')}
              </Button>
              <Button
                type='button'
                variant='outline'
                size='sm'
                onClick={() => void navigate({ to: '/card-records' })}
              >
                <KeyRound className='size-3.5' />
                {t('Activate a card')}
              </Button>
              <Button
                type='button'
                variant='ghost'
                size='sm'
                onClick={() =>
                  window.open(SHOP_URL, '_blank', 'noopener,noreferrer')
                }
              >
                <ExternalLink className='size-3.5' />
                {t('Open in new tab')}
              </Button>
            </div>
          </div>

          {/* 内嵌商品店铺 iframe */}
          <iframe
            key={iframeKey}
            src={SHOP_URL}
            title={t('Card Shop')}
            className='h-[78vh] min-h-[680px] w-full border-0 bg-white'
            allow='payment *; clipboard-write *; clipboard-read *'
            referrerPolicy='no-referrer-when-downgrade'
          />
        </div>
      </SectionPageLayout.Content>
    </SectionPageLayout>
  )
}
