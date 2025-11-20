import { useState, useEffect } from 'react'
import { useNavigate } from 'react-router-dom'
import { getCart, createOrder, getSessionId } from '../utils/api'
import './Checkout.css'

function Checkout() {
  const [cart, setCart] = useState({ items: [] })
  const [loading, setLoading] = useState(true)
  const [submitting, setSubmitting] = useState(false)
  const [formData, setFormData] = useState({
    customer_name: '',
    customer_email: '',
    mailing_address: '',
    credit_card_number: '',
    credit_card_expiry: ''
  })
  const navigate = useNavigate()

  useEffect(() => {
    loadCart()
  }, [])

  const loadCart = async () => {
    try {
      const sessionId = getSessionId()
      const data = await getCart(sessionId)
      setCart(data)
      if (data.items.length === 0) {
        navigate('/cart')
      }
    } catch (err) {
      console.error('Failed to load cart:', err)
    } finally {
      setLoading(false)
    }
  }

  const handleInputChange = (e) => {
    setFormData({
      ...formData,
      [e.target.name]: e.target.value
    })
  }

  const handleSubmit = async (e) => {
    e.preventDefault()
    setSubmitting(true)

    try {
      const sessionId = getSessionId()
      const orderData = {
        session_id: sessionId,
        ...formData
      }

      const result = await createOrder(orderData)
      alert(`Order placed successfully! Order ID: ${result.order_id}`)
      localStorage.removeItem('session_id')
      navigate('/')
    } catch (err) {
      alert(err.response?.data?.error || 'Failed to place order')
    } finally {
      setSubmitting(false)
    }
  }

  const calculateTotal = () => {
    return cart.items.reduce((sum, item) => sum + (item.price * item.quantity), 0)
  }

  if (loading) return <div className="loading">Loading...</div>

  return (
    <div className="checkout">
      <h1>Checkout</h1>
      
      <div className="checkout-content">
        <div className="order-summary">
          <h2>Order Summary</h2>
          {cart.items.map(item => (
            <div key={item.part_number} className="summary-item">
              <span>{item.description} x {item.quantity}</span>
              <span>${(item.price * item.quantity).toFixed(2)}</span>
            </div>
          ))}
          <div className="summary-total">
            <strong>Subtotal: ${calculateTotal().toFixed(2)}</strong>
            <p className="shipping-note">Shipping & handling will be calculated at checkout</p>
          </div>
        </div>

        <form onSubmit={handleSubmit} className="checkout-form">
          <h2>Customer Information</h2>
          
          <div className="form-group">
            <label>Name *</label>
            <input
              type="text"
              name="customer_name"
              value={formData.customer_name}
              onChange={handleInputChange}
              required
              placeholder="John Doe"
            />
          </div>

          <div className="form-group">
            <label>Email *</label>
            <input
              type="email"
              name="customer_email"
              value={formData.customer_email}
              onChange={handleInputChange}
              required
              placeholder="john@example.com"
            />
          </div>

          <div className="form-group">
            <label>Mailing Address *</label>
            <textarea
              name="mailing_address"
              value={formData.mailing_address}
              onChange={handleInputChange}
              required
              rows="3"
              placeholder="123 Main St, City, State, ZIP"
            />
          </div>

          <h2>Payment Information</h2>

          <div className="form-group">
            <label>Credit Card Number *</label>
            <input
              type="text"
              name="credit_card_number"
              value={formData.credit_card_number}
              onChange={handleInputChange}
              placeholder="6011 1234 4321 1234"
              required
            />
          </div>

          <div className="form-group">
            <label>Expiry Date *</label>
            <input
              type="text"
              name="credit_card_expiry"
              value={formData.credit_card_expiry}
              onChange={handleInputChange}
              placeholder="MM/YYYY"
              required
            />
          </div>

          <button type="submit" disabled={submitting} className="submit-btn">
            {submitting ? 'Processing...' : 'Place Order'}
          </button>
        </form>
      </div>
    </div>
  )
}

export default Checkout

