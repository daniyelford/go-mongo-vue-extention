
import {
  createRouter,
  createWebHistory,
  createWebHashHistory
} from 'vue-router'

import { sendApi } from '@/plugins/api'
import { getToken } from '@/plugins/authStorage'

import Login from '@/components/user/Login.vue'
import Register from '@/components/user/Register.vue'
import Dashboard from '@/components/Dashboard.vue'
import Home from '@/components/Home.vue'
import Welcome from '@/components/Welcome.vue'
import NotFind from '@/components/NotFind.vue'
import Setting from '@/components/user/Setting.vue'

import ExtentionSidebar from '@/components/tooles/extention-src/extention-layout/ExtentionSidebar.vue'
import ExtentionPublic from '@/components/tooles/extention-src/extention-layout/ExtentionPublic.vue'

import About from '@/components/welcome/About.vue'
import CallManagement from '@/components/welcome/CallManagement.vue'
import Features from '@/components/welcome/Features.vue'
import HowItWorks from '@/components/welcome/HowItWorks.vue'

const isExtension =
  import.meta.env.MODE === 'extension' ||
  import.meta.env.VITE_EXTENSION === 'true'

// --------------------------------------------------
// Extension Routes
// --------------------------------------------------

const extensionRoutes = [
  {
    path: '/',
    component: ExtentionPublic,
    children: [
      {
        path: '',
        name: 'welcome',
        component: Welcome
      },
      {
        path: 'about',
        name: 'about',
        component: About
      },
      {
        path: 'call-management',
        name: 'call-management',
        component: CallManagement
      },
      {
        path: 'features',
        name: 'features',
        component: Features
      },
      {
        path: 'how-it-works',
        name: 'how-it-works',
        component: HowItWorks
      }
    ]
  },
  {
    path: '/',
    component: ExtentionSidebar,
    children: [
      {
        path: 'login',
        name: 'login',
        component: Login,
        meta: {
          guestOnly: true
        }
      },
      {
        path: 'register',
        name: 'register',
        component: Register,
        meta: {
          isLogin: true
        }
      },
      {
        path: 'setting',
        name: 'user-setting',
        component: Setting,
        meta: {
          isLogin: true,
          hasUserInfo: true
        }
      },
      {
        path: 'home',
        name: 'home',
        component: Home,
        meta: {
          isLogin: true,
          hasUserInfo: true
        }
      },
      {
        path: 'dashboard',
        name: 'dashboard',
        component: Dashboard,
        meta: {
          isLogin: true,
          hasUserInfo: true
        }
      }
    ]
  },
  {
    path: '/:pathMatch(.*)*',
    name: '404',
    component: NotFind
  }
]

// --------------------------------------------------
// Web Routes
// --------------------------------------------------

const webRoutes = [
  {
    path: '/',
    name: 'welcome',
    component: Welcome
  },
  {
    path: '/about',
    name: 'about',
    component: About
  },
  {
    path: '/call-management',
    name: 'call-management',
    component: CallManagement
  },
  {
    path: '/features',
    name: 'features',
    component: Features
  },
  {
    path: '/how-it-works',
    name: 'how-it-works',
    component: HowItWorks
  },
  {
    path: '/login',
    name: 'login',
    component: Login,
    meta: {
      guestOnly: true
    }
  },
  {
    path: '/register',
    name: 'register',
    component: Register,
    meta: {
      isLogin: true
    }
  },
  {
    path: '/setting',
    name: 'user-setting',
    component: Setting,
    meta: {
      isLogin: true,
      hasUserInfo: true
    }
  },
  {
    path: '/home',
    name: 'home',
    component: Home,
    meta: {
      isLogin: true,
      hasUserInfo: true
    }
  },
  {
    path: '/dashboard',
    name: 'dashboard',
    component: Dashboard,
    meta: {
      isLogin: true,
      hasUserInfo: true
    }
  },
  {
    path: '/:pathMatch(.*)*',
    name: '404',
    component: NotFind
  }
]

// --------------------------------------------------
// Router
// --------------------------------------------------

const router = createRouter({
  history: isExtension
    ? createWebHashHistory()
    : createWebHistory(),

  routes: isExtension
    ? extensionRoutes
    : webRoutes
})

// --------------------------------------------------
// Authentication Status
// --------------------------------------------------

async function checkTokenStatus() {
  const token = await getToken()

  if (!token) {
    return {
      loggedIn: false,
      userHasInfo: false
    }
  }

  const result = await sendApi({
    method: 'GET',
    url: '/auth/validate',
    autoCheckToken: true
  })

  if (!result || result.error) {
    return {
      loggedIn: false,
      userHasInfo: false,
      unknown: result?.code === 'VALIDATION_FAILED'
    }
  }

  return result
}

// --------------------------------------------------
// Navigation Guard
// --------------------------------------------------

router.beforeEach(async (to) => {
  if (to.name) {
    document.title = String(to.name)
  }

  const mustBeLogin = to.meta.isLogin === true
  const guestOnly = to.meta.guestOnly === true

  if (!mustBeLogin && !guestOnly) {
    return true
  }

  const status = await checkTokenStatus()

  // If the API is temporarily unavailable, don't
  // incorrectly log out a user with a stored token.
  if (status.unknown) {
    return true
  }

  const userIsLogin = status.loggedIn === true
  const userHasInfo = status.userHasInfo === true

  if (mustBeLogin && !userIsLogin) {
    return { name: 'login' }
  }

  if (
    mustBeLogin &&
    to.meta.hasUserInfo === true &&
    userIsLogin &&
    !userHasInfo
  ) {
    return { name: 'register' }
  }

  if (guestOnly && userIsLogin) {
    return userHasInfo
      ? { name: 'home' }
      : { name: 'register' }
  }

  return true
})

export default router
