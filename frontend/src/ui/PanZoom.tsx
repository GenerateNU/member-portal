import { MaximizeIcon, MinusIcon, PlusIcon } from 'lucide-react'
import {
  useEffect,
  useImperativeHandle,
  useLayoutEffect,
  useRef,
  useState,
  type FocusEvent,
  type MouseEvent,
  type PointerEvent,
  type ReactNode,
  type Ref,
} from 'react'
import { twMerge } from 'tailwind-merge'
import { iconButtonClassName } from './sharedClassNames'

const MIN_SCALE = 0.1
const MAX_SCALE = 2
// Below this, text is too small to read, so on a phone a large chart starts partly out of view instead.
const MIN_STARTING_SCALE = 0.6
const BUTTON_ZOOM_FACTOR = 1.3
const FIT_MARGIN = 32
const DRAG_THRESHOLD_PX = 4
const WHEEL_LINE_PX = 16

type Point = { x: number; y: number }
type Area = Point & { width: number; height: number }
/** Where the content's top left corner is, and its scale. */
type View = Point & { scale: number; animated: boolean }

export type PanZoomHandle = {
  /** Moves the view by a distance in the content's own pixels, over the same 200ms ease-out as its cards. */
  panBy: (distance: Point) => void
  /** Moves and zooms so that all of an area, in the content's own pixels, is in view. */
  fitArea: (area: Area) => void
}

/** Shows content of a known size that can be dragged around and zoomed. */
export function PanZoom({
  ref,
  label,
  width,
  height,
  className,
  children,
}: {
  ref?: Ref<PanZoomHandle>
  label: string
  width: number
  height: number
  className?: string
  children: ReactNode
}) {
  const frameRef = useRef<HTMLDivElement>(null)
  const contentRef = useRef<HTMLDivElement>(null)
  const [view, setView] = useState<View>({ x: 0, y: 0, scale: 1, animated: false })
  const [dragging, setDragging] = useState(false)
  const pointers = useRef(new Map<number, Point>())
  const dragged = useRef(false)

  function fit(area: Area, minScale: number, animated: boolean) {
    const { clientWidth, clientHeight } = frameRef.current!
    const fitting = Math.min(
      1,
      (clientWidth - FIT_MARGIN * 2) / area.width,
      (clientHeight - FIT_MARGIN * 2) / area.height,
    )
    const scale = Math.max(minScale, fitting)
    setView({
      x: (clientWidth - area.width * scale) / 2 - area.x * scale,
      y: FIT_MARGIN - area.y * scale,
      scale,
      animated,
    })
  }

  const everything = { x: 0, y: 0, width, height }
  const fitAtStart = useRef(() => fit(everything, MIN_STARTING_SCALE, false))
  useLayoutEffect(() => fitAtStart.current(), [])

  useImperativeHandle(ref, () => ({
    panBy: ({ x, y }) => setView((v) => ({ ...v, x: v.x + x * v.scale, y: v.y + y * v.scale, animated: true })),
    fitArea: (area) => fit(area, MIN_SCALE, true),
  }))

  // React's own wheel listeners are passive, so they can't stop the page from scrolling or zooming.
  useEffect(() => {
    const frame = frameRef.current!
    function onWheel(e: WheelEvent) {
      e.preventDefault()
      const pixels = e.deltaMode === WheelEvent.DOM_DELTA_LINE ? e.deltaY * WHEEL_LINE_PX : e.deltaY
      // Browsers report a trackpad pinch as ctrl + wheel, with much smaller distances.
      const factor = Math.exp(-pixels * (e.ctrlKey ? 0.01 : 0.002))
      const cursor = pointInFrame(frame, e)
      setView((v) => zoomedAt(v, cursor, factor))
    }
    frame.addEventListener('wheel', onWheel, { passive: false })
    return () => frame.removeEventListener('wheel', onWheel)
  }, [])

  function zoomFromCenter(factor: number) {
    const { clientWidth, clientHeight } = frameRef.current!
    setView((v) => ({ ...zoomedAt(v, { x: clientWidth / 2, y: clientHeight / 2 }, factor), animated: true }))
  }

  function onPointerDown(e: PointerEvent<HTMLDivElement>) {
    if (e.button !== 0) return
    if (pointers.current.size === 0) dragged.current = false
    pointers.current.set(e.pointerId, pointInFrame(e.currentTarget, e))
  }

  function onPointerMove(e: PointerEvent<HTMLDivElement>) {
    const from = pointers.current.get(e.pointerId)
    if (!from) return
    // The button was released outside the frame.
    if (e.buttons === 0) return onPointerEnd(e)
    const to = pointInFrame(e.currentTarget, e)
    if (!dragged.current) {
      if (distance(from, to) < DRAG_THRESHOLD_PX) return
      dragged.current = true
      setDragging(true)
    }
    // Only once it is a drag: capturing the pointer sooner would take clicks away from links and buttons.
    e.currentTarget.setPointerCapture(e.pointerId)
    pointers.current.set(e.pointerId, to)

    const other = [...pointers.current].find(([id]) => id !== e.pointerId)?.[1]
    if (!other) {
      setView((v) => ({ ...v, x: v.x + to.x - from.x, y: v.y + to.y - from.y, animated: false }))
      return
    }
    const before = midpoint(from, other)
    const after = midpoint(to, other)
    const factor = distance(to, other) / Math.max(1, distance(from, other))
    setView((v) => zoomedAt({ ...v, x: v.x + after.x - before.x, y: v.y + after.y - before.y }, after, factor))
  }

  function onPointerEnd(e: PointerEvent<HTMLDivElement>) {
    pointers.current.delete(e.pointerId)
    if (pointers.current.size === 0) setDragging(false)
  }

  function ignoreClickAfterDrag(e: MouseEvent) {
    // Clicks made with the keyboard have a detail of 0.
    if (!dragged.current || e.detail === 0) return
    e.preventDefault()
    e.stopPropagation()
  }

  function bringFocusIntoView(e: FocusEvent<HTMLDivElement>) {
    if (!e.target.matches(':focus-visible')) return
    const { clientWidth, clientHeight } = e.currentTarget
    const content = contentRef.current!.getBoundingClientRect()
    const target = e.target.getBoundingClientRect()
    // In the content's own pixels, since the view may still be moving to where the last focus was.
    const drawnScale = content.width / width
    const left = (target.left - content.left) / drawnScale
    const top = (target.top - content.top) / drawnScale
    const right = left + target.width / drawnScale
    const bottom = top + target.height / drawnScale
    setView((v) => {
      const inView =
        v.x + left * v.scale >= 0 &&
        v.x + right * v.scale <= clientWidth &&
        v.y + top * v.scale >= 0 &&
        v.y + bottom * v.scale <= clientHeight
      if (inView) return v
      return {
        ...v,
        x: clientWidth / 2 - ((left + right) / 2) * v.scale,
        y: clientHeight / 2 - ((top + bottom) / 2) * v.scale,
        animated: true,
      }
    })
  }

  return (
    <div className={twMerge('relative', className)} role="group" aria-label={label}>
      <div
        ref={frameRef}
        data-dragging={dragging || undefined}
        className="absolute inset-0 cursor-grab touch-none overflow-clip select-none data-dragging:cursor-grabbing data-dragging:**:cursor-grabbing"
        onPointerDown={onPointerDown}
        onPointerMove={onPointerMove}
        onPointerUp={onPointerEnd}
        onPointerCancel={onPointerEnd}
        onClickCapture={ignoreClickAfterDrag}
        onDragStart={(e) => e.preventDefault()}
        onFocus={bringFocusIntoView}
      >
        <div
          ref={contentRef}
          data-animated={view.animated || undefined}
          className="absolute top-0 left-0 origin-top-left data-animated:transition-transform data-animated:duration-200 data-animated:ease-out"
          style={{ width, height, transform: `translate(${view.x}px, ${view.y}px) scale(${view.scale})` }}
        >
          {children}
        </div>
      </div>
      <div className="absolute bottom-4 left-4 flex flex-col border border-ink bg-white">
        <ZoomButton
          label="Zoom in"
          disabled={view.scale >= MAX_SCALE}
          onClick={() => zoomFromCenter(BUTTON_ZOOM_FACTOR)}
        >
          <PlusIcon size={18} />
        </ZoomButton>
        <ZoomButton
          label="Zoom out"
          disabled={view.scale <= MIN_SCALE}
          onClick={() => zoomFromCenter(1 / BUTTON_ZOOM_FACTOR)}
        >
          <MinusIcon size={18} />
        </ZoomButton>
        <ZoomButton label="Fit everything" onClick={() => fit(everything, MIN_SCALE, true)}>
          <MaximizeIcon size={18} />
        </ZoomButton>
      </div>
    </div>
  )
}

function ZoomButton({
  label,
  disabled,
  onClick,
  children,
}: {
  label: string
  disabled?: boolean
  onClick: () => void
  children: ReactNode
}) {
  return (
    <button
      type="button"
      aria-label={label}
      title={label}
      disabled={disabled}
      className={`${iconButtonClassName} disabled:opacity-50`}
      onClick={onClick}
    >
      {children}
    </button>
  )
}

/** Zooms while keeping what is under the point where it is. */
function zoomedAt(view: View, point: Point, factor: number): View {
  const scale = Math.min(MAX_SCALE, Math.max(MIN_SCALE, view.scale * factor))
  const applied = scale / view.scale
  return {
    x: point.x - (point.x - view.x) * applied,
    y: point.y - (point.y - view.y) * applied,
    scale,
    animated: false,
  }
}

function pointInFrame(frame: Element, { clientX, clientY }: { clientX: number; clientY: number }): Point {
  const { left, top } = frame.getBoundingClientRect()
  return { x: clientX - left, y: clientY - top }
}

function distance(a: Point, b: Point) {
  return Math.hypot(a.x - b.x, a.y - b.y)
}

function midpoint(a: Point, b: Point): Point {
  return { x: (a.x + b.x) / 2, y: (a.y + b.y) / 2 }
}
