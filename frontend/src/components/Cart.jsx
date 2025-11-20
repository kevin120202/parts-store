import { useState, useEffect } from 'react'
import { useNavigate } from 'react-router-dom'
import { getCart, removeFromCart, getSessionId } from '../utils/api'
import './Cart.css'

function Cart() {
  const [cart, setCart] = useState({ items: [] })
  const [loading, setLoading] = useState(true)
  const navigate = useNavigate()

  useEffect(() => {
    loadCart()
  }, [])

  const loadCart = async () => {
    try {
      const sessionId = getSessionId()
      const data = await getCart(sessionId)
      setCart(data)
    } catch (err) {
      console.error('Failed to load cart:', err)
    } finally {
      setLoading(false)
    }
  }

  const handleRemove = async (partNumber) => {
    try {
      const sessionId = getSessionId()
      await removeFromCart(sessionId, partNumber)
      await loadCart()
    } catch (error) {
      alert('Failed to remove item: ' + error.message)
    }
  }

  const calculateTotal = () => {
    return cart.items.reduce((sum, item) => sum + (item.price * item.quantity), 0)
  }

  if (loading) return <div className="loading">Loading cart...</div>

  return (
    <div className="cart">
      <h1>Shopping Cart</h1>
      
      {cart.items.length === 0 ? (
        <div className="empty-cart">
          <p>Your cart is empty</p>
          <button onClick={() => navigate('/')}>Continue Shopping</button>
        </div>
      ) : (
        <>
          <table className="cart-table">
            <thead>
              <tr>
                <th>Item</th>
                <th>Part Number</th>
                <th>Price</th>
                <th>Quantity</th>
                <th>Subtotal</th>
                <th>Action</th>
              </tr>
            </thead>
            <tbody>
              {cart.items.map(item => (
                <tr key={item.part_number}>
                  <td>{item.description}</td>
                  <td>{item.part_number}</td>
                  <td>${item.price.toFixed(2)}</td>
                  <td>{item.quantity}</td>
                  <td>${(item.price * item.quantity).toFixed(2)}</td>
                  <td>
                    <button onClick={() => handleRemove(item.part_number)} className="remove-btn">
                      Remove
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
            <tfoot>
              <tr>
                <td colSpan="4"><strong>Total:</strong></td>
                <td><strong>${calculateTotal().toFixed(2)}</strong></td>
                <td></td>
              </tr>
            </tfoot>
          </table>
          
          <div className="cart-actions">
            <button onClick={() => navigate('/')}>Continue Shopping</button>
            <button onClick={() => navigate('/checkout')} className="checkout-btn">
              Proceed to Checkout
            </button>
          </div>
        </>
      )}
    </div>
  )
}

export default Cart

