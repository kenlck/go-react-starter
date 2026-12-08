import { StrictMode, useEffect, useState, type FormEvent } from 'react'
import { createRoot } from 'react-dom/client'
import { QueryClient, QueryClientProvider, useQuery } from '@tanstack/react-query'
import { createRootRoute, createRoute, createRouter, Outlet, redirect, RouterProvider } from '@tanstack/react-router'
import { getSessionOptions, listProjectsOptions } from './generated/@tanstack/react-query.gen'
import { login, logout } from './generated/sdk.gen'
import './style.css'

function SignIn({ refresh }: { refresh: () => Promise<void> }) {
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const form = event.currentTarget
    const data = new FormData(form)
    setBusy(true)
    setError('')
    try {
      const { response } = await login({ body: {
        username: String(data.get('username')), password: String(data.get('password')),
      } })
      if (response?.ok) {
        form.reset()
        await refresh()
      } else {
        setError(response?.status === 401 ? 'Invalid username or password.' : 'Sign-in failed. Please try again.')
      }
    } catch {
      setError('Sign-in failed. Please try again.')
    } finally {
      setBusy(false)
    }
  }

  return <section aria-labelledby="sign-in">
    <h2 id="sign-in">Sign in</h2>
    <form onSubmit={submit}>
      <label>Username<input name="username" autoComplete="username" required /></label>
      <label>Password<input name="password" type="password" autoComplete="current-password" required /></label>
      {error && <p role="alert">{error}</p>}
      <button disabled={busy}>{busy ? 'Signing in…' : 'Sign in'}</button>
    </form>
  </section>
}

function ProjectList({ refresh }: { refresh: () => Promise<void> }) {
  const query = useQuery(listProjectsOptions())
  const expired = query.isError && query.error?.status === 401
  useEffect(() => {
    if (expired) void refresh()
  }, [expired, refresh])

  if (query.isPending || expired) return <p role="status">Loading projects…</p>
  if (query.isError) {
    if (query.error?.status === 403) return <section><h2>Access denied</h2><p>Only administrators can view projects.</p></section>
    return <section role="alert"><p>Projects could not be loaded.</p>
      <button onClick={() => void query.refetch()}>Try again</button></section>
  }
  if (!query.data.projects.length) return <section><h2>No projects yet</h2><p>Projects will appear here when added to the database.</p></section>
  return <table><thead><tr><th scope="col">ID</th><th scope="col">Project name</th></tr></thead>
    <tbody>{query.data.projects.map(project => <tr key={project.id}><td>{project.id}</td><td>{project.name}</td></tr>)}</tbody></table>
}

function SignedIn({ username, role, refresh }: { username: string, role: string, refresh: () => Promise<void> }) {
  const [privateCache] = useState(() => new QueryClient({ defaultOptions: { queries: { retry: false, gcTime: 0 } } }))
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  async function signOut() {
    setBusy(true)
    setError('')
    try {
      const { response } = await logout()
      if (response?.ok || response?.status === 401) {
        privateCache.clear()
        await refresh()
      } else {
        setError('Sign-out failed. Please try again.')
      }
    } catch {
      setError('Sign-out failed. Please try again.')
    } finally {
      setBusy(false)
    }
  }
  return <>
    <div className="account"><span>Signed in as <strong>{username}</strong> ({role})</span>
      <button onClick={signOut} disabled={busy}>{busy ? 'Signing out…' : 'Sign out'}</button></div>
    {error && <p role="alert">{error}</p>}
    <QueryClientProvider client={privateCache}><ProjectList refresh={refresh} /></QueryClientProvider>
  </>
}

function Projects() {
  const session = useQuery(getSessionOptions())
  return <main><h1>Projects</h1>
    {session.isPending ? <p role="status">Checking session…</p> :
      session.isError ? session.error?.status === 401 ? <SignIn refresh={refreshSession} /> :
        <section role="alert"><p>Your session could not be checked.</p><button onClick={refreshSession}>Try again</button></section> :
      <SignedIn key={JSON.stringify([session.data.username, session.data.role])} {...session.data} refresh={refreshSession} />}
  </main>
}

const root = createRootRoute({ component: () => <><header>Local workspace</header><Outlet /></> })
const index = createRoute({ getParentRoute: () => root, path: '/', beforeLoad: () => { throw redirect({ to: '/projects' }) } })
const projects = createRoute({ getParentRoute: () => root, path: '/projects', component: Projects })
const signIn = createRoute({ getParentRoute: () => root, path: '/login', beforeLoad: () => { throw redirect({ to: '/projects' }) } })
const router = createRouter({ routeTree: root.addChildren([index, projects, signIn]) })
declare module '@tanstack/react-router' {
  interface Register { router: typeof router }
}

const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
function refreshSession() {
  return queryClient.resetQueries({ queryKey: getSessionOptions().queryKey })
}

createRoot(document.getElementById('root')!).render(<StrictMode>
  <QueryClientProvider client={queryClient}><RouterProvider router={router} /></QueryClientProvider>
</StrictMode>)
