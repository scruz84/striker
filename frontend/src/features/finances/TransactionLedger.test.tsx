import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { TRANSACTION_TICKET_REVENUE, TRANSACTION_WAGES, type TeamTransaction } from '../../api/types'
import i18n from '../../i18n'
import { stubViewportWidth } from '../../testUtils/viewport'
import { formatCurrency } from '../../utils/formatCurrency'
import { TransactionLedger } from './TransactionLedger'

// The ledger on desktop (from md): each movement is one line - concept, detail, amount - under a
// one-line day header; a phone keeps the two-line movements.

const tx = (id: number, amount: number, reason: number, description: string): TeamTransaction => ({
  id,
  teamId: 1,
  amount,
  reason,
  description,
  createdAt: '2026-12-19T18:00:00Z',
})
const transactions = [tx(1, -48000, TRANSACTION_WAGES, 'Matchday wages'), tx(2, 61000, TRANSACTION_TICKET_REVENUE, 'Home vs Rival FC')]

beforeEach(async () => {
  await i18n.changeLanguage('en')
})
afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

describe('TransactionLedger on desktop', () => {
  it('shows each movement of the open day on one line with its concept, detail and amount', () => {
    stubViewportWidth(1440)
    render(<TransactionLedger transactions={transactions} />)
    const rows = screen.getAllByTestId('ledger-row')
    expect(rows).toHaveLength(2)
    expect(rows[0].textContent).toBe(`${i18n.t('finances.reasons.wages')}Matchday wages${formatCurrency(-48000, { signed: true })}`)
    expect(rows[1].textContent).toContain('Home vs Rival FC')
    // The day header still gives the subtotals.
    expect(screen.getByRole('button', { expanded: true }).textContent).toContain(
      i18n.t('finances.ledger.subtotal', { income: formatCurrency(61000, { compact: true }), expenses: formatCurrency(48000, { compact: true }) }),
    )
  })

  it('keeps the two-line movements on a phone', () => {
    stubViewportWidth(390)
    render(<TransactionLedger transactions={transactions} />)
    expect(screen.queryByTestId('ledger-row')).toBeNull()
    expect(screen.getByText(/Matchday wages/)).toBeTruthy()
  })
})
