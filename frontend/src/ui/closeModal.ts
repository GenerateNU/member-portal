/** Closes a Modal. Resolves once it has faded out. */
export function closeModal(dialog: HTMLDialogElement | null) {
  dialog?.close()
  return fadedOut(dialog)
}

export async function fadedOut(dialog: HTMLDialogElement | null) {
  // The subtree includes the backdrop. A cancelled animation rejects, and is over too.
  await Promise.allSettled(dialog?.getAnimations({ subtree: true }).map((a) => a.finished) ?? [])
}
