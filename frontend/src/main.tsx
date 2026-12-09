import { createRoot } from 'react-dom/client'
import App from './App'
import { telegram } from './telegram'
import './styles.css'

if (telegram?.initData) {
  telegram.ready()
  telegram.expand()
}

createRoot(document.getElementById('root')!).render(<App />)
