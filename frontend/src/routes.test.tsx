import { renderToString } from 'react-dom/server'
import { createMemoryRouter, RouterProvider } from 'react-router'
import { expect, test } from 'vitest'
import { routes } from './routes'

test.each([
  ["/parsing", "Прогресс парсинга"],
  ['/suppliers', 'Поставщики'],
  ['/products', 'Товары'],
  ['/', 'Главная'],
  ['/unrecognized', 'Страница не найдена'],
])('opens %s directly', (path, title) => {
  const router = createMemoryRouter(routes, { initialEntries: [path] })
  expect(renderToString(<RouterProvider router={router} />)).toContain(`<h1>${title}</h1>`)
})

test('redirects the old lists URL and restores the section through history', async () => {
  const router = createMemoryRouter(routes, { initialEntries: ['/'] })
  await router.initialize()
  await router.navigate('/products')
  await router.navigate('/')
  await router.navigate(-1)
  expect(router.state.location.pathname).toBe('/products')
  await router.navigate(1)
  expect(router.state.location.pathname).toBe('/')
  await router.navigate('/lists')
  expect(router.state.location.pathname).toBe('/')
})
