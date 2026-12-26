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

For commercial licensing, please contact support@quantumnous.com
*/
import { useEffect, useRef, useState } from 'react'
import { createPortal } from 'react-dom'
import { useTranslation } from 'react-i18next'

import { RichContent } from '@/components/rich-content'
import { usePricingData } from '@/features/pricing/hooks/use-pricing-data'
import {
  getDynamicDisplayGroupRatio,
  getDynamicPriceEntries,
  getDynamicPricingSummary,
  getDynamicPricingTiers,
} from '@/features/pricing/lib/dynamic-price'
import { isTokenBasedModel } from '@/features/pricing/lib/model-helpers'
import { withBasePricing } from '@/features/pricing/lib/plugin-pricing'
import { formatPrice, formatRequestPrice } from '@/features/pricing/lib/price'
import type { PricingModel } from '@/features/pricing/types'
import { useSystemConfigStore } from '@/stores/system-config-store'

function tierLabel(label: string, count: number, zh: boolean): string {
  if (label === 'off_peak') return zh ? '空闲时段' : 'Off-peak'
  if (label === 'peak') return zh ? '高峰时段' : 'Peak'
  if (count > 1) return label
  return zh ? '按量计费' : 'Usage'
}

function ProductCard(props: { model: PricingModel }) {
  const { i18n } = useTranslation()
  const zh = i18n.language.startsWith('zh')
  const model = withBasePricing(props.model)
  const options = {
    tokenUnit: 'M' as const,
    groupRatioMultiplier: getDynamicDisplayGroupRatio(model),
  }
  const summary = getDynamicPricingSummary(model, options)
  const detailUrl = `/pricing/${encodeURIComponent(model.model_name)}`

  let prices
  if (summary && !summary.isSpecialExpression && !summary.isTaskUsage) {
    const tiers = getDynamicPricingTiers(model)
    const rows = tiers
      .map((tier) => ({
        label: tierLabel(tier.label, tiers.length, zh),
        entries: getDynamicPriceEntries(tier, {
          ...options,
          modelName: model.model_name,
        }),
      }))
      .filter((row) => row.entries.length > 0)
      .sort(
        (a, b) =>
          Number(b.label === '空闲时段' || b.label === 'Off-peak') -
          Number(a.label === '空闲时段' || a.label === 'Off-peak')
      )

    if (
      rows.length > 0 &&
      rows.every((row) => row.entries.every((entry) => entry.unit === 'token'))
    ) {
      prices = (
        <>
          <div className='product-unit'>
            {zh ? '价格单位：每百万 Token' : 'Price per 1M tokens'}
          </div>
          <table className='product-prices'>
            <thead>
              <tr>
                <th>{zh ? '计费时段' : 'Period'}</th>
                <th>{zh ? '输入' : 'Input'}</th>
                <th>{zh ? '输出' : 'Output'}</th>
                <th>{zh ? '缓存读取' : 'Cache read'}</th>
              </tr>
            </thead>
            <tbody>
              {rows.map((row) => (
                <tr key={row.label}>
                  <th scope='row'>{row.label}</th>
                  {['inputPrice', 'outputPrice', 'cacheReadPrice'].map(
                    (field) => (
                      <td key={field}>
                        {row.entries.find((entry) => entry.field === field)
                          ?.formatted ?? '—'}
                      </td>
                    )
                  )}
                </tr>
              ))}
            </tbody>
          </table>
        </>
      )
    } else {
      prices = (
        <p>
          {zh
            ? '详细计费方式请查看模型详情。'
            : 'See model details for pricing.'}
        </p>
      )
    }
  } else if (summary) {
    prices = (
      <p>
        {zh ? '详细计费方式请查看模型详情。' : 'See model details for pricing.'}
      </p>
    )
  } else if (isTokenBasedModel(model)) {
    prices = (
      <>
        <div className='product-unit'>
          {zh ? '价格单位：每百万 Token' : 'Price per 1M tokens'}
        </div>
        <table className='product-prices'>
          <thead>
            <tr>
              <th>{zh ? '输入' : 'Input'}</th>
              <th>{zh ? '输出' : 'Output'}</th>
            </tr>
          </thead>
          <tbody>
            <tr>
              <td>{formatPrice(model, 'input', 'M')}</td>
              <td>{formatPrice(model, 'output', 'M')}</td>
            </tr>
          </tbody>
        </table>
      </>
    )
  } else {
    prices = (
      <p>
        {formatRequestPrice(model)} / {zh ? '次' : 'request'}
      </p>
    )
  }

  const endpoints = (model.supported_endpoint_types || [])
    .map(
      (endpoint) =>
        ({
          openai: 'Chat Completions',
          'openai-response': 'Responses',
          anthropic: 'Anthropic Messages',
        })[endpoint] || endpoint
    )
    .join(' · ')

  return (
    <article className='product-card'>
      <div className='product-heading'>
        <div>
          <div className='product-vendor'>
            {model.vendor_name || (zh ? 'AI 模型' : 'AI model')}
            {zh ? ' · API 调用服务' : ' · API service'}
          </div>
          <h2>{model.model_name}</h2>
        </div>
        <span className='product-badge'>
          {zh ? '按实际用量计费' : 'Pay as you go'}
        </span>
      </div>
      <p className='product-description'>
        {model.description ||
          (zh
            ? '通过 API 密钥调用此模型，费用从账户余额中扣除。'
            : 'Call this model with an API key using your account balance.')}
      </p>
      {prices}
      <div className='product-footer'>
        <span>{endpoints}</span>
        <div className='product-links'>
          <a href={detailUrl}>{zh ? '查看详情 →' : 'Details →'}</a>
          <a className='product-buy' href='/wallet'>
            {zh ? '充值购买' : 'Add funds'}
          </a>
        </div>
      </div>
    </article>
  )
}

function LiveProducts() {
  const { models, isLoading, error, refetch } = usePricingData()
  const { i18n } = useTranslation()
  const zh = i18n.language.startsWith('zh')
  // Subscribe so prices rerender when the currency configuration loads.
  useSystemConfigStore((state) => state.config.currency)

  if (isLoading) {
    return (
      <p className='product-status' role='status'>
        {zh ? '正在加载模型与价格…' : 'Loading models and prices…'}
      </p>
    )
  }
  if (error) {
    return (
      <p className='product-status' role='alert'>
        {zh ? '暂时无法加载价格。' : 'Unable to load prices. '}
        <button type='button' onClick={() => void refetch()}>
          {zh ? '重试' : 'Retry'}
        </button>
        {' · '}
        <a href='/pricing'>{zh ? '前往模型广场' : 'View models'}</a>
      </p>
    )
  }
  if (models.length === 0) {
    return (
      <p className='product-status'>
        {zh ? '当前暂无可购买的模型服务。' : 'No model services are available.'}
      </p>
    )
  }
  return (
    <div className='product-grid'>
      {models.map((model) => (
        <ProductCard key={model.model_name} model={model} />
      ))}
    </div>
  )
}

export function CustomHomeContent(props: { content: string }) {
  const container = useRef<HTMLDivElement>(null)
  const [target, setTarget] = useState<HTMLElement | null>(null)

  useEffect(() => {
    const host = container.current?.querySelector('.custom-home-content')
    const slot = host?.shadowRoot?.getElementById('wisglow-live-products')
    if (!slot) {
      setTarget(null)
      return
    }
    const original = [...slot.childNodes]
    const mount = document.createElement('div')
    slot.replaceChildren(mount)
    setTarget(mount)
    return () => {
      slot.replaceChildren(...original)
    }
  }, [props.content])

  return (
    <div ref={container}>
      <RichContent
        mode='html'
        htmlVariant='isolated'
        content={props.content}
        className='custom-home-content'
      />
      {target && createPortal(<LiveProducts />, target)}
    </div>
  )
}
