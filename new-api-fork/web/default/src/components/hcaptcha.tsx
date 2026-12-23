/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.
*/
import { useEffect, useRef, useState } from 'react'
import { Loader2 } from 'lucide-react'
import { cn } from '@/lib/utils'

declare global {
  interface Window {
    hcaptcha?: {
      render: (
        element: HTMLElement,
        options: Record<string, unknown>
      ) => string | number
      remove?: (widgetId: string | number) => void
      reset?: (widgetId?: string | number) => void
    }
    __nassaHCaptchaOnLoad?: () => void
  }
}

const HCAPTCHA_SCRIPT_ID = 'hcaptcha-api-script'
const HCAPTCHA_SCRIPT_SRC =
  'https://js.hcaptcha.com/1/api.js?render=explicit&recaptchacompat=off&onload=__nassaHCaptchaOnLoad'

let hcaptchaScriptPromise: Promise<void> | null = null

function loadHCaptchaScript(): Promise<void> {
  if (typeof window === 'undefined') {
    return Promise.reject(new Error('Window is not available'))
  }
  if (window.hcaptcha) {
    return Promise.resolve()
  }
  if (hcaptchaScriptPromise) {
    return hcaptchaScriptPromise
  }

  hcaptchaScriptPromise = new Promise<void>((resolve, reject) => {
    const existing = document.getElementById(
      HCAPTCHA_SCRIPT_ID
    ) as HTMLScriptElement | null

    const prevOnLoad = window.__nassaHCaptchaOnLoad
    window.__nassaHCaptchaOnLoad = () => {
      prevOnLoad?.()
      resolve()
    }

    if (existing) {
      if (window.hcaptcha) {
        resolve()
        return
      }
      existing.addEventListener('error', () => {
        hcaptchaScriptPromise = null
        reject(new Error('Failed to load hCaptcha script'))
      })
      return
    }

    const script = document.createElement('script')
    script.id = HCAPTCHA_SCRIPT_ID
    script.src = HCAPTCHA_SCRIPT_SRC
    script.async = true
    script.defer = true
    script.onerror = () => {
      hcaptchaScriptPromise = null
      script.remove()
      reject(new Error('Failed to load hCaptcha script'))
    }
    document.head.appendChild(script)
  })

  return hcaptchaScriptPromise
}

export interface HCaptchaProps {
  siteKey: string
  onVerify: (token: string) => void
  onExpire?: () => void
  onError?: () => void
  theme?: 'light' | 'dark'
  className?: string
}

export function HCaptcha({
  siteKey,
  onVerify,
  onExpire,
  onError,
  theme = 'light',
  className,
}: HCaptchaProps) {
  const containerRef = useRef<HTMLDivElement | null>(null)
  const widgetIdRef = useRef<string | number | null>(null)
  const onVerifyRef = useRef(onVerify)
  const onExpireRef = useRef(onExpire)
  const onErrorRef = useRef(onError)
  const [status, setStatus] = useState<'loading' | 'ready' | 'error'>('loading')

  onVerifyRef.current = onVerify
  onExpireRef.current = onExpire
  onErrorRef.current = onError

  useEffect(() => {
    let cancelled = false
    setStatus('loading')

    loadHCaptchaScript()
      .then(() => {
        if (cancelled || !containerRef.current || !window.hcaptcha) return
        containerRef.current.innerHTML = ''
        const widgetId = window.hcaptcha.render(containerRef.current, {
          sitekey: siteKey,
          theme,
          callback: (token: string) => onVerifyRef.current(token),
          'expired-callback': () => onExpireRef.current?.(),
          'error-callback': () => onErrorRef.current?.(),
        })
        widgetIdRef.current = widgetId
        setStatus('ready')
      })
      .catch(() => {
        if (cancelled) return
        setStatus('error')
        onErrorRef.current?.()
      })

    return () => {
      cancelled = true
      if (widgetIdRef.current !== null && window.hcaptcha?.remove) {
        try {
          window.hcaptcha.remove(widgetIdRef.current)
        } catch {
          /* ignore */
        }
        widgetIdRef.current = null
      }
      if (containerRef.current) {
        containerRef.current.innerHTML = ''
      }
    }
  }, [siteKey, theme])

  return (
    <div className={cn('flex flex-col items-center', className)}>
      {status === 'loading' && (
        <div className='text-muted-foreground flex items-center gap-2 py-3 text-xs'>
          <Loader2 className='h-4 w-4 animate-spin' />
          <span>正在加载人机验证...</span>
        </div>
      )}
      {status === 'error' && (
        <div className='py-2 text-xs text-red-500'>
          hCaptcha 人机验证加载失败，请刷新页面重试
        </div>
      )}
      <div ref={containerRef} />
    </div>
  )
}
