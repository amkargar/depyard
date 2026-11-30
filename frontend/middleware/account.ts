// Shared account pages keep the navigation appropriate to the signed-in role.
export default defineNuxtRouteMiddleware(async (to) => {
  const { refresh, isAdmin } = useAuth()
  if (!(await refresh())) {
    return navigateTo(`/login?redirect=${encodeURIComponent(to.fullPath)}`)
  }
  setPageLayout(isAdmin.value ? 'admin' : 'user')
})
