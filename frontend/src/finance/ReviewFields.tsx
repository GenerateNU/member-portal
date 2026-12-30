import type { Ref } from 'react'
import type { FinanceRequest } from '../api/client'
import { Field, Input, Textarea } from '../ui/FormControls'
import { dollarsFromCents } from './requests'

export function FinalCostField({
  request,
  value,
  onChange,
}: {
  request: FinanceRequest
  value: string
  onChange: (dollars: string) => void
}) {
  return (
    <Field label={request.kind === 'order' ? 'Final cost (with shipping and tax)' : 'Final cost'}>
      <Input
        type="number"
        min="0"
        step="0.01"
        inputMode="decimal"
        placeholder={dollarsFromCents(request.requestedCents)}
        value={value}
        onChange={(e) => onChange(e.target.value)}
      />
    </Field>
  )
}

export function RequesterNoteField({
  label,
  required,
  value,
  onChange,
  ref,
}: {
  label: string
  required?: boolean
  value: string
  onChange: (note: string) => void
  ref?: Ref<HTMLTextAreaElement>
}) {
  return (
    <Field label={label}>
      <Textarea
        ref={ref}
        rows={2}
        maxLength={1000}
        required={required}
        value={value}
        onChange={(e) => onChange(e.target.value)}
      />
    </Field>
  )
}
