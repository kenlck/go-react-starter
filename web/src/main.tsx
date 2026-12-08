import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { QueryClient, QueryClientProvider, useQuery } from '@tanstack/react-query'
import { createRootRoute, createRoute, createRouter, Outlet, redirect, RouterProvider } from '@tanstack/react-router'
import { listProjectsOptions } from './generated/@tanstack/react-query.gen'
import './style.css'

function Projects() {
  const query = useQuery(listProjectsOptions())
  return <main>
    <h1>Projects</h1>
    {query.isPending ? <p role="status">Loading projects…</p> :
      query.isError ? <section role="alert"><p>Projects could not be loaded.</p>
        <button onClick={() => void query.refetch()}>Try again</button></section> :
      query.data.projects.length === 0 ? <section><h2>No projects yet</h2><p>Projects will appear here when added to the database.</p></section> :
      <table><thead><tr><th scope="col">ID</th><th scope="col">Project name</th></tr></thead>
        <tbody>{query.data.projects.map(project => <tr key={project.id}><td>{project.id}</td><td>{project.name}</td></tr>)}</tbody></table>}
  </main>
}

const root = createRootRoute({ component: () => <><header>Local workspace</header><Outlet /></> })
const index = createRoute({ getParentRoute: () => root, path: '/', beforeLoad: () => { throw redirect({ to: '/projects' }) } })
const projects = createRoute({ getParentRoute: () => root, path: '/projects', component: Projects })
const router = createRouter({ routeTree: root.addChildren([index, projects]) })
declare module '@tanstack/react-router' {
  interface Register { router: typeof router }
}

const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
createRoot(document.getElementById('root')!).render(<StrictMode>
  <QueryClientProvider client={queryClient}><RouterProvider router={router} /></QueryClientProvider>
</StrictMode>)
