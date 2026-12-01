import { Link, replace } from 'react-router'
import type { RouteObject } from 'react-router'
import App, { CatalogScreen } from './App'
import SavedLists from './SavedLists'
import ParsingProgress from './ParsingProgress'

export const routes: RouteObject[] = [{
  element: <App />,
  children: [
    { index: true, element: <SavedLists /> },
    { path: 'suppliers', element: <CatalogScreen key="suppliers" section="suppliers" /> },
    { path: 'products', element: <CatalogScreen key="products" section="products" /> },
    { path: 'parsing', element: <ParsingProgress /> },
    { path: 'lists', loader: () => replace('/') },
    { path: '*', element: <><h1>Страница не найдена</h1><Link to="/suppliers">К поставщикам</Link></> },
  ],
}]
