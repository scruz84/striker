import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ApiError } from '../../api/client'
import i18n from '../../i18n'
import { LoginPage } from './LoginPage'

const login = vi.hoisted(() => ({ isError: false, error: null as unknown, isPending: false, mutate: () => {} }))

vi.mock('@react-oauth/google', () => ({ GoogleLogin: () => null }))
vi.mock('../../api/hooks', () => ({
  useMe: () => ({ data: null }),
  useLogin: () => login,
  useDevLogin: () => ({ isError: false, error: null, isPending: false, mutate: () => {} }),
  useDevLoginUsers: () => ({ data: [] }),
}))

// openspec api-security "Request rate limits".
describe('LoginPage errors', () => {
  beforeEach(async () => {
    await i18n.changeLanguage('en')
    login.isError = true
  })
  const renderPage = () =>
    render(
      <MemoryRouter>
        <LoginPage />
      </MemoryRouter>,
    )

  it('asks to wait after too many attempts', () => {
    login.error = new ApiError(429, 'too many requests')
    renderPage()
    expect(screen.getByText(i18n.t('login.tooManyAttempts'))).toBeInTheDocument()
  })

  it('says the sign-in failed for any other error', () => {
    login.error = new ApiError(401, 'no')
    renderPage()
    expect(screen.getByText(i18n.t('login.signInFailed'))).toBeInTheDocument()
  })
})
