import { useState } from 'react'
import { Outlet, useLocation, useNavigate } from 'react-router-dom'
import { Button, Menu } from 'antd'
import {
  ApiOutlined,
  AppleOutlined,
  AppstoreOutlined,
  CloseOutlined,
  CoffeeOutlined,
  ImportOutlined,
  LineChartOutlined,
  LogoutOutlined,
  MenuOutlined,
  TeamOutlined,
  ThunderboltOutlined,
} from '@ant-design/icons'
import { useAuth } from '../auth/AuthContext'
import { useLanguage } from '../i18n/LanguageContext'
import { isDemoPath, pathFor, selectedNavKey } from '../lib/demo'
import { navKeysForRole } from '../lib/roles'
import { DemoBanner } from './DemoBanner'
import { LanguageSwitch } from './LanguageSwitch'
import '../styles/nav.css'

export function Layout() {
  const { logout, role } = useAuth()
  const { t } = useLanguage()
  const location = useLocation()
  const demo = isDemoPath(location.pathname)
  const allowedKeys = navKeysForRole(role, demo)
  const allNavItems = [
    { key: '/', icon: <AppstoreOutlined />, label: t('common.nav.dashboard') },
    { key: '/activities', icon: <ThunderboltOutlined />, label: t('common.nav.workouts') },
    { key: '/diet', icon: <CoffeeOutlined />, label: t('common.nav.diet') },
    { key: '/aerobic', icon: <LineChartOutlined />, label: t('common.nav.aerobic') },
    { key: '/shares', icon: <TeamOutlined />, label: t('common.nav.shares') },
    { key: '/import', icon: <ImportOutlined />, label: t('common.nav.import') },
    { key: '/garmin', icon: <ApiOutlined />, label: t('common.nav.garmin') },
    { key: '/apple-health', icon: <AppleOutlined />, label: t('common.nav.appleHealth') },
  ]
  const navItems = allNavItems.filter((item) => allowedKeys.includes(item.key))
  const navigate = useNavigate()
  const [menuOpen, setMenuOpen] = useState(false)
  const [burgerUsed, setBurgerUsed] = useState(false)

  function onLogout() {
    logout()
    navigate('/login')
  }

  function go(path: string) {
    setMenuOpen(false)
    navigate(pathFor(path, demo))
  }

  return (
    <div className="shell">
      <nav className="sidebar" aria-label={t('common.nav.main')}>
        <div className="navtop">
          <div className="logo">
            <span className="logo-dot m-pop" style={{ animationDelay: '200ms' }} />
            tracker
          </div>
          <Button
            className="burger"
            aria-label={t('common.nav.menu')}
            aria-expanded={menuOpen}
            icon={
              <span
                key={menuOpen ? 'close' : 'menu'}
                className={burgerUsed ? 'nav-burger-icon m-fade' : 'nav-burger-icon'}
              >
                {menuOpen ? <CloseOutlined /> : <MenuOutlined />}
              </span>
            }
            onClick={() => {
              setBurgerUsed(true)
              setMenuOpen((open) => !open)
            }}
          />
        </div>
        <div className={menuOpen ? 'navlinks open m-rise' : 'navlinks'}>
          <Menu
            mode="inline"
            items={navItems}
            selectedKeys={[selectedNavKey(location.pathname)]}
            onClick={({ key }) => go(key)}
          />
          <div className="navlang">
            <LanguageSwitch />
          </div>
          {!demo && (
            <div className="navuser">
              <span>{t('common.nav.signedIn')}</span>
              <Button
                className="nav-signout"
                type="text"
                size="small"
                icon={<LogoutOutlined />}
                onClick={onLogout}
              >
                {t('common.nav.signOut')}
              </Button>
            </div>
          )}
        </div>
      </nav>
      <main className="content">
        {demo && <DemoBanner />}
        <Outlet />
      </main>
    </div>
  )
}
