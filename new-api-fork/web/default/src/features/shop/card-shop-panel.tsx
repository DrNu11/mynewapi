/*
可购买套餐与支持模型展示区 — 供「卡密记录」页展示 DeepSeek / GPT / Claude / GLM / Kimi 全部最新模型与日/周/月卡介绍。
点击“前往卡密购买”直接切换到站内内嵌「卡密购买」页，无需跳出站外。
*/
import { useState } from 'react'
import { useNavigate } from '@tanstack/react-router'
import { Check, Cpu, ShoppingBag, Sparkles } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'
import {
  SHOP_CATEGORIES,
  SHOP_TIERS,
  type ShopCategory,
} from './products'

function PlanCard({
  category,
  onGoShop,
}: {
  category: ShopCategory
  onGoShop: () => void
}) {
  return (
    <div className='grid gap-3 sm:grid-cols-2 lg:grid-cols-3'>
      {SHOP_TIERS.map((tier) => (
        <div
          key={tier.id}
          className={cn(
            'group relative flex flex-col overflow-hidden rounded-xl border bg-card transition-all hover:-translate-y-0.5 hover:shadow-md',
            category.accent.ring
          )}
        >
          <div className={cn('h-1 w-full bg-gradient-to-r', category.accent.bar)} />
          <div className='flex flex-1 flex-col gap-3 p-4'>
            <div className='flex items-start justify-between'>
              <div>
                <div className='flex items-center gap-2'>
                  <span className='text-base font-semibold'>{tier.name}</span>
                  {tier.recommended && (
                    <span className='inline-flex items-center gap-1 rounded-full bg-amber-500/15 px-2 py-0.5 text-[11px] font-medium text-amber-600 dark:text-amber-400'>
                      <Sparkles className='size-3' />
                      推荐
                    </span>
                  )}
                </div>
                <div className='text-muted-foreground mt-0.5 text-xs'>
                  {tier.period}
                </div>
              </div>
              <span
                className={cn(
                  'rounded-md px-2 py-0.5 text-xs font-medium',
                  category.accent.soft
                )}
              >
                {category.label}
              </span>
            </div>

            <ul className='space-y-1.5'>
              {category.highlights[tier.id].map((h) => (
                <li key={h} className='flex items-start gap-2 text-sm'>
                  <Check
                    className={cn('mt-0.5 size-3.5 shrink-0', category.accent.text)}
                  />
                  <span className='text-muted-foreground'>{h}</span>
                </li>
              ))}
            </ul>

            <Button
              type='button'
              variant='outline'
              className='mt-auto w-full'
              onClick={onGoShop}
            >
              <ShoppingBag className='size-3.5' />
              前往卡密购买
            </Button>
          </div>
        </div>
      ))}
    </div>
  )
}

export function CardShopPanel() {
  const navigate = useNavigate()
  const [active, setActive] = useState<ShopCategory['id']>('deepseek')
  const current =
    SHOP_CATEGORIES.find((c) => c.id === active) ?? SHOP_CATEGORIES[0]

  function goShop() {
    void navigate({ to: '/card-activation' })
  }

  return (
    <div className='rounded-xl border bg-card'>
      <div className='flex flex-col gap-3 border-b p-4 sm:flex-row sm:items-center sm:justify-between'>
        <div className='flex items-center gap-2'>
          <span className='bg-primary/10 text-primary flex size-8 items-center justify-center rounded-lg'>
            <ShoppingBag className='size-4' />
          </span>
          <div>
            <div className='text-sm font-semibold'>套餐与支持模型介绍</div>
            <div className='text-muted-foreground text-xs'>
              支付宝 / 微信扫码，卡密自动到手，可直接在下方激活使用
            </div>
          </div>
        </div>
        <Button type='button' size='sm' onClick={goShop}>
          <ShoppingBag className='size-3.5' />
          前往卡密购买
        </Button>
      </div>

      <div className='p-4'>
        <div className='mb-4 flex flex-wrap gap-2'>
          {SHOP_CATEGORIES.map((c) => {
            const on = c.id === active
            return (
              <button
                key={c.id}
                type='button'
                onClick={() => setActive(c.id)}
                className={cn(
                  'inline-flex items-center gap-2 rounded-lg border px-3 py-1.5 text-sm font-medium transition-colors',
                  on
                    ? 'border-primary/40 bg-primary/5 text-foreground'
                    : 'text-muted-foreground hover:text-foreground hover:bg-muted/60'
                )}
              >
                <span className={cn('size-2 rounded-full', c.accent.dot)} />
                {c.label}
                <span className='text-muted-foreground font-mono text-[11px] opacity-75'>
                  {c.prefix}
                </span>
              </button>
            )
          })}
        </div>

        <div className='text-muted-foreground mb-3 text-xs'>
          {current.tagline}
        </div>

        {/* 支持模型清单 */}
        <div className='bg-muted/40 mb-4 rounded-lg border p-3'>
          <div className='text-muted-foreground mb-2 flex items-center gap-1.5 text-xs font-medium'>
            <Cpu className={cn('size-3.5', current.accent.text)} />
            <span>
              {current.label} 套餐支持模型（共 {current.models.length} 个）
            </span>
          </div>
          <div className='flex flex-wrap gap-1.5'>
            {current.models.map((m) => (
              <span
                key={m}
                className='bg-background text-foreground rounded-md border px-2 py-0.5 font-mono text-xs'
              >
                {m}
              </span>
            ))}
          </div>
        </div>

        <PlanCard category={current} onGoShop={goShop} />
      </div>
    </div>
  )
}
