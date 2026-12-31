import type { OrgChartNode } from './buildOrgChart'

/** Cards are drawn at exactly these sizes, so the chart can be laid out without measuring them. */
export const CARD_WIDTH = 256
export const CARD_HEADER_HEIGHT = 64
export const CARD_ROW_HEIGHT = 44
export const CARD_TOGGLE_HEIGHT = 36
const CARD_BORDERS_HEIGHT = 2

const SIBLING_GAP = 32
const LEVEL_GAP = 48
// Each branch's line leaves the top card beside the others and turns at its own height, so no color covers another.
const BRANCH_LINE_SPACING = 10
const BRANCH_LINE_MARGIN = 24

export type PlacedCard = {
  node: OrgChartNode
  x: number
  y: number
  height: number
  collapsible: boolean
  expanded: boolean
}
export type PlacedLine = { id: string; path: string; color?: string }
export type OrgChartLayout = { width: number; height: number; cards: PlacedCard[]; lines: PlacedLine[] }

export function layoutOrgChart(root: OrgChartNode, collapsedIds: ReadonlySet<string>): OrgChartLayout {
  const cards: PlacedCard[] = []
  const lines: PlacedLine[] = []

  const isExpanded = (node: OrgChartNode) => !collapsedIds.has(node.id)
  const shownChildren = (node: OrgChartNode) => (isExpanded(node) ? node.children : [])

  // Wide enough for the card and everything showing below it.
  function widthOf(node: OrgChartNode): number {
    const children = shownChildren(node)
    const childrenWidth = children.reduce((total, child) => total + widthOf(child), 0)
    return Math.max(CARD_WIDTH, childrenWidth + SIBLING_GAP * (children.length - 1))
  }

  /** Places the node's card centered over its children. Its y waits until every visible card's height is known. */
  function place(node: OrgChartNode, left: number) {
    const x = left + widthOf(node) / 2 - CARD_WIDTH / 2
    const collapsible = node !== root && node.children.length > 0
    const height = cardHeight(node, collapsible)
    cards.push({ node, x, y: 0, height, collapsible, expanded: isExpanded(node) })

    // Lay the children out side by side, each in the space its own part of the chart needs.
    let childLeft = left
    for (const child of shownChildren(node)) {
      place(child, childLeft)
      childLeft += widthOf(child) + SIBLING_GAP
    }
  }
  place(root, 0)

  // One row per level that has a card showing, as tall as its tallest card.
  const rows = new Map<number, { top: number; nextTop: number }>()
  let top = 0
  for (const level of [...new Set(cards.map((card) => card.node.level))].toSorted()) {
    const tallest = Math.max(...cards.filter((card) => card.node.level === level).map((card) => card.height))
    // The gap below the top card also fits a turn for each branch's line.
    const gap = level === 0 ? BRANCH_LINE_MARGIN * 2 + BRANCH_LINE_SPACING * (root.children.length - 1) : LEVEL_GAP
    const nextTop = top + tallest + gap
    rows.set(level, { top, nextTop })
    top = nextTop
  }
  for (const card of cards) card.y = rows.get(card.node.level)!.top

  // Draw a line from each card to each of its children: down, across, then down.
  const placed = new Map(cards.map((card) => [card.node, card]))
  for (const { node, x, y, height } of cards) {
    const bottom = y + height
    const children = shownChildren(node)
    children.forEach((child, i) => {
      const childCard = placed.get(child)!
      const childCenter = childCard.x + CARD_WIDTH / 2
      let startX = x + CARD_WIDTH / 2
      // Turn just above the next row, so that lines from cards of different heights line up.
      let turnY = rows.get(node.level)!.nextTop - LEVEL_GAP / 2
      if (node === root) {
        // Spread where the lines start around the card's center.
        startX += (i - (children.length - 1) / 2) * BRANCH_LINE_SPACING
        // The outermost lines turn first, so that none crosses another.
        const turnOrder = childCenter < startX ? i : children.length - 1 - i
        turnY = bottom + BRANCH_LINE_MARGIN + turnOrder * BRANCH_LINE_SPACING
      }
      lines.push({
        id: child.id,
        path: `M ${startX} ${bottom} V ${turnY} H ${childCenter} V ${childCard.y}`,
        color: child.color,
      })
    })
  }

  const height = Math.max(...cards.map((card) => card.y + card.height))
  return { width: widthOf(root), height, cards, lines }
}

function cardHeight({ people, emptyText }: OrgChartNode, hasToggle: boolean) {
  // The text for an empty position takes up one row.
  const rows = people.length || (emptyText ? 1 : 0)
  return CARD_BORDERS_HEIGHT + CARD_HEADER_HEIGHT + rows * CARD_ROW_HEIGHT + (hasToggle ? CARD_TOGGLE_HEIGHT : 0)
}
