import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useState, type FormEvent } from 'react'
import {
  getFinanceSettingsQueryKey,
  getNewRequestFormQueryKey,
  saveFinanceSettingsMutation,
  type FinanceSettings,
} from '../api/client'
import { Button } from '../ui/Button'
import { Card } from '../ui/Card'
import { ErrorMessage } from '../ui/ErrorMessage'
import { Field, Textarea } from '../ui/FormControls'
import { SectionHeading } from '../ui/Heading'

export function FinanceSettingsCard({ settings }: { settings: FinanceSettings }) {
  const queryClient = useQueryClient()
  const [draft, setDraft] = useState<Partial<FinanceSettings>>({})
  const { orderNotice, budgetCodeGuide } = { ...settings, ...draft }
  const save = useMutation({
    ...saveFinanceSettingsMutation(),
    onSuccess: async () => {
      void queryClient.invalidateQueries({ queryKey: getNewRequestFormQueryKey() })
      await queryClient.invalidateQueries({ queryKey: getFinanceSettingsQueryKey() })
      setDraft({})
    },
  })

  function submit(e: FormEvent) {
    e.preventDefault()
    save.mutate({ body: { orderNotice, budgetCodeGuide } })
  }

  return (
    <Card>
      <SectionHeading>Settings</SectionHeading>
      <form className="flex flex-col gap-4" onSubmit={submit}>
        <Field label="Order form notice">
          <Textarea
            rows={2}
            maxLength={500}
            value={orderNotice}
            onChange={(e) => setDraft({ ...draft, orderNotice: e.target.value })}
          />
        </Field>
        <Field label="Budget code guide">
          <Textarea
            rows={4}
            maxLength={2000}
            value={budgetCodeGuide}
            onChange={(e) => setDraft({ ...draft, budgetCodeGuide: e.target.value })}
          />
        </Field>
        <div>
          <Button type="submit" busy={save.isPending} disabled={Object.keys(draft).length === 0}>
            Save settings
          </Button>
        </div>
        <ErrorMessage role="alert" error={save.error} />
      </form>
    </Card>
  )
}
