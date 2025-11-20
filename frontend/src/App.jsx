import { BrowserRouter as Router, Routes, Route, Link } from 'react-router-dom'
import ProductCatalog from './components/ProductCatalog'
import Cart from './components/Cart'
import Checkout from './components/Checkout'
import Warehouse from './components/Warehouse'
import Admin from './components/Admin'
import './App.css'

function App() {
  return (
    <Router>
      <div className="app">
        <nav className="navbar">
          <div className="nav-container">
            <Link to="/" className="nav-logo">Auto Parts Store</Link>
            <div className="nav-links">
              <Link to="/">Products</Link>
              <Link to="/cart">Cart</Link>
              <Link to="/warehouse">Warehouse</Link>
              <Link to="/admin">Admin</Link>
            </div>
          </div>
        </nav>

        <main className="main-content">
          <Routes>
            <Route path="/" element={<ProductCatalog />} />
            <Route path="/cart" element={<Cart />} />
            <Route path="/checkout" element={<Checkout />} />
            <Route path="/warehouse" element={<Warehouse />} />
            <Route path="/admin" element={<Admin />} />
          </Routes>
        </main>
      </div>
    </Router>
  )
}

export default App
