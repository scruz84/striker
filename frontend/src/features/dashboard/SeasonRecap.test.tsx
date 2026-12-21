import { render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { NOTIFICATION_AWARD, type Notification } from '../../api/types'
import i18n from '../../i18n'
import { SeasonRecap } from './SeasonRecap'

const feed = vi.hoisted(() => ({ notifications: [] as Notification[] }))

vi.mock('../../api/hooks', () => ({
  useNotifications: () => ({ data: { notifications: feed.notifications, unread: feed.notifications.length } }),
  useMarkNotificationRead: () => ({ mutate: vi.fn() }),
}))

const award = (key: string, messageParams: Record<string, unknown>) =>
  ({
    notificationId: 1,
    notificationType: NOTIFICATION_AWARD,
    message: '',
    messageKey: `notifications.messages.${key}`,
    messageParams,
    read: false,
    createdAt: '2026-01-01T00:00:00Z',
  }) as Notification

describe('SeasonRecap awards', () => {
  beforeEach(async () => {
    await i18n.changeLanguage('en')
  })

  it.each([
    ['goldenBoot', { name: 'Ana', goals: 20 }, 'Golden Boot'],
    ['playerOfSeason', { name: 'Ana' }, 'Player of the Season'],
    ['teamOfTheSeason', { season: 1, names: 'Ana' }, 'Team of the season'],
  ])('titles a %s award', (key, params, title) => {
    feed.notifications = [award(key, params)]
    render(<SeasonRecap enabled />)
    expect(screen.getByText(title)).toBeInTheDocument()
  })

  it('leaves the team of the week to the notification feed', () => {
    feed.notifications = [award('teamOfTheWeek', { week: 6, names: 'Ana' })]
    render(<SeasonRecap enabled />)
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })
})
