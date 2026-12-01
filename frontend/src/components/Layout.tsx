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
import '../styles/nav.css'

const NAV_ITEMS = [
  { key: '/', icon: <AppstoreOutlined />, label: 'Dashboard' },
  { key: '/activities', icon: <ThunderboltOutlined />, label: 'Workouts' },
  { key: '/diet', icon: <CoffeeOutlined />, label: 'Diet' },
  { key: '/aerobic', icon: <LineChartOutlined />, label: 'Aerobic' },
  { key: '/shares', icon: <TeamOutlined />, label: 'Shares' },
  { key: '/import', icon: <ImportOutlined />, label: 'Import' },
  { key: '/garmin', icon: <ApiOutlined />, label: 'Garmin' },
  { key: '/apple-health', icon: <AppleOutlined />, label: 'Apple Health' },
]

function selectedKey(pathname: string): string {
  if (pathname.startsWith('/shares') || pathname.startsWith('/shared')) return '/shares'
  if (pathname.startsWith('/activities')) return '/activities'
  if (pathname.startsWith('/diet')) return '/diet'
  if (pathname.startsWith('/aerobic')) return '/aerobic'
  if (pathname.startsWith('/import')) return '/import'
  if (pathname.startsWith('/garmin')) return '/garmin'
  if (pathname.startsWith('/apple-health')) return '/apple-health'
  return '/'
}

export function Layout() {
  const { logout } = useAuth()
  const navigate = useNavigate()
  const location = useLocation()
  const [menuOpen, setMenuOpen] = useState(false)
  const [burgerUsed, setBurgerUsed] = useState(false)

  function onLogout() {
    logout()
    navigate('/login')
  }

  function go(path: string) {
    setMenuOpen(false)
    navigate(path)
  }

  return (
    <div className="shell">
      <nav className="sidebar" aria-label="Main">
        <div className="navtop">
          <div className="logo">
            <span className="logo-dot m-pop" style={{ animationDelay: '200ms' }} />
            tracker
          </div>
          <Button
            className="burger"
            aria-label="Menu"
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
            items={NAV_ITEMS}
            selectedKeys={[selectedKey(location.pathname)]}
            onClick={({ key }) => go(key)}
          />
          <div className="navuser">
            <span>Signed in</span>
            <Button
              className="nav-signout"
              type="text"
              size="small"
              icon={<LogoutOutlined />}
              onClick={onLogout}
            >
              Sign out
            </Button>
          </div>
        </div>
      </nav>
      <main className="content">
        <Outlet />
      </main>
    </div>
  )
}
