import type { ReactNode } from 'react'

export function Collapsible({ id, open, children }: { id?: string; open: boolean; children: ReactNode }) {
  return (
    <div
      id={id}
      inert={!open}
      data-open={open || undefined}
      className="grid grid-rows-[0fr] opacity-0 transition-[grid-template-rows,opacity] duration-200 ease-out data-open:grid-rows-[1fr] data-open:opacity-100"
    >
      {/* Overflow only shows once fully open, so that dropdowns inside can extend past the edge. */}
      <div
        data-open={open || undefined}
        className="min-h-0 min-w-0 overflow-hidden data-open:overflow-visible data-open:[transition:overflow_0s_200ms_allow-discrete]"
      >
        {children}
      </div>
    </div>
  )
}
