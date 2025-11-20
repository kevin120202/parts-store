import { useState, useEffect } from 'react'
import { useNavigate } from 'react-router-dom'
import { getProducts, addToCart, getSessionId } from '../utils/api'
import './ProductCatalog.css'

function ProductCatalog() {
  const [products, setProducts] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState(null)
  const [quantities, setQuantities] = useState({})
  const navigate = useNavigate()

  useEffect(() => {
    loadProducts()
  }, [])

  const loadProducts = async () => {
    try {
      setLoading(true)
      const data = await getProducts()
      setProducts(data)
      
      // Initialize quantities
      const qtyState = {}
      data.forEach(product => {
        qtyState[product.part_number] = 1
      })
      setQuantities(qtyState)
      setError(null)
    } catch (err) {
      setError('Failed to load products')
      console.error(err)
    } finally {
      setLoading(false)
    }
  }

  const handleAddToCart = async (product) => {
    try {
      const sessionId = getSessionId()
      const quantity = quantities[product.part_number] || 1
      
      if (quantity > product.quantity) {
        alert(`Only ${product.quantity} available in stock`)
        return
      }

      await addToCart(sessionId, product.part_number, quantity)
      alert('Item added to cart!')
    } catch (err) {
      alert(err.response?.data?.error || 'Failed to add item to cart')
    }
  }

  const updateQuantity = (partNumber, value) => {
    const numValue = parseInt(value) || 1
    const maxQty = products.find(p => p.part_number === partNumber)?.quantity || 1
    setQuantities(prev => ({
      ...prev,
      [partNumber]: Math.max(1, Math.min(numValue, maxQty))
    }))
  }

  if (loading) return <div className="loading">Loading products...</div>
  if (error) return <div className="error">{error}</div>

  return (
    <div className="product-catalog">
      <div className="catalog-header">
        <h1>Auto Parts Catalog</h1>
        <button onClick={() => navigate('/cart')} className="view-cart-btn">
          View Cart
        </button>
      </div>

      <div className="products-grid">
        {products.map(product => (
          <div key={product.part_number} className="product-card">
            <img 
              src={product.picture_url || 'https://via.placeholder.com/200'} 
              alt={product.description}
              className="product-image"
              onError={(e) => {
                e.target.src = 'https://via.placeholder.com/200'
              }}
            />
            <div className="product-info">
              <h3>{product.description}</h3>
              <p className="part-number">Part #: {product.part_number}</p>
              <p className="price">${product.price.toFixed(2)}</p>
              <p className={`quantity ${product.quantity > 0 ? 'in-stock' : 'out-of-stock'}`}>
                {product.quantity > 0 ? `Available: ${product.quantity}` : 'Out of Stock'}
              </p>
              <div className="add-to-cart">
                <input
                  type="number"
                  min="1"
                  max={product.quantity}
                  value={quantities[product.part_number] || 1}
                  onChange={(e) => updateQuantity(product.part_number, e.target.value)}
                  className="quantity-input"
                  disabled={product.quantity === 0}
                />
                <button
                  onClick={() => handleAddToCart(product)}
                  disabled={product.quantity === 0}
                  className="add-btn"
                >
                  Add to Cart
                </button>
              </div>
            </div>
          </div>
        ))}
      </div>
    </div>
  )
}

export default ProductCatalog

