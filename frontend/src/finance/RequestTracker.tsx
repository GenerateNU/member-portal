import { Check, X } from 'lucide-react'
import { twMerge } from 'tailwind-merge'
import type { FinanceRequestDetails } from '../api/client'
import { formatDate } from '../dates'
import { needsRequesterAction } from './requests'
import { requestTrackerSteps, type TrackerStep } from './requestTrackerSteps'

const PROGRESS_DESCRIPTIONS: Record<TrackerStep['progress'], string> = {
  completed: 'Completed',
  current: 'Current step',
  stopped: 'Stopped here',
  next: 'Next step',
  upcoming: 'Not reached yet',
}

export function RequestTracker({ request }: { request: FinanceRequestDetails }) {
  const steps = requestTrackerSteps(request)

  return (
    <ol className="flex flex-col sm:flex-row">
      {steps.map((step, index) => (
        <TrackerStepItem
          key={step.status}
          step={step}
          nextStep={steps[index + 1]}
          isWaitingOnRequester={step.status === request.status && needsRequesterAction(step.status)}
        />
      ))}
    </ol>
  )
}

function TrackerStepItem({
  step,
  nextStep,
  isWaitingOnRequester,
}: {
  step: TrackerStep
  nextStep?: TrackerStep
  isWaitingOnRequester: boolean
}) {
  return (
    <li
      className="flex gap-3 sm:flex-1 sm:flex-col sm:gap-2 sm:last:flex-none"
      aria-current={step.progress === 'current' ? 'step' : undefined}
    >
      <div className="flex flex-col items-center sm:flex-row" aria-hidden>
        <StepMarker step={step} isWaitingOnRequester={isWaitingOnRequester} />
        {nextStep && (
          <div
            className={twMerge(
              'w-1 grow sm:h-1 sm:w-auto',
              nextStep.progress === 'upcoming' || nextStep.progress === 'next' ? 'bg-gray-200' : 'bg-ink',
            )}
          />
        )}
      </div>
      <div className={twMerge('sm:pr-3 sm:pb-0', nextStep && 'pb-5')}>
        <p
          className={twMerge(
            'leading-6 sm:leading-tight',
            step.progress === 'upcoming' || step.progress === 'next' ? 'text-gray-500' : 'font-semibold',
            step.progress === 'stopped' && 'text-error',
          )}
        >
          {step.label}
          <span className="sr-only"> ({PROGRESS_DESCRIPTIONS[step.progress]})</span>
        </p>
        {step.progress === 'next' && (
          <p className="font-mono text-sm font-bold text-blue" aria-hidden>
            Next
          </p>
        )}
        {step.reachedAt && <p className="text-sm text-gray-500">{formatDate(step.reachedAt)}</p>}
      </div>
    </li>
  )
}

function StepMarker({ step, isWaitingOnRequester }: { step: TrackerStep; isWaitingOnRequester: boolean }) {
  return (
    <span
      className={twMerge(
        'flex size-6 shrink-0 items-center justify-center border-2',
        step.progress === 'completed' && 'border-ink bg-ink text-white',
        step.progress === 'current' && 'border-ink bg-blue',
        step.progress === 'stopped' && 'border-error bg-error text-white',
        step.progress === 'next' && 'border-dashed border-blue bg-white',
        step.progress === 'upcoming' && 'border-gray-300 bg-white',
        isWaitingOnRequester && 'bg-yellow text-ink',
      )}
    >
      {step.progress === 'completed' && <Check size={16} strokeWidth={3} />}
      {step.progress === 'stopped' && <X size={16} strokeWidth={3} />}
    </span>
  )
}
