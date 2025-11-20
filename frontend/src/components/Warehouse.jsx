import { useState, useEffect } from 'react'
import { getWarehouseOrders, getPackingList, fulfillOrder, receiveInventory } from '../utils/api'
import './Warehouse.css'

function Warehouse() {
  const [orders, setOrders] = useState([])
  const [loading, setLoading] = useState(true)
  const [status, setStatus] = useState('authorized')
  const [packingList, setPackingList] = useState(null)
  const [showReceiveForm, setShowReceiveForm] = useState(false)
  const [receiveForm, setReceiveForm] = useState({ part_number: '', quantity: '' })

  useEffect(() => {
    const loadOrders = async () => {
    try {
      setLoading(true)
      const data = await getWarehouseOrders(status)
      setOrders(data)
      setPackingList(null)
    } catch (err) {
      console.error('Failed to load orders:', err)
    } finally {
      setLoading(false)
    }
    }
    loadOrders()
  }, [status])

  const handleViewPackingList = async (orderId) => {
    try {
      const data = await getPackingList(orderId)
      setPackingList(data)
    } catch {
      alert('Failed to load packing list')
    }
  }

  const handleFulfillOrder = async (orderId) => {
    if (!confirm('Mark this order as fulfilled/shipped?')) return

    try {
      await fulfillOrder(orderId)
      alert('Order marked as fulfilled!')
      // Reload orders
      const data = await getWarehouseOrders(status)
      setOrders(data)
      setPackingList(null)
    } catch (err) {
      alert(err.response?.data?.error || 'Failed to fulfill order')
    }
  }

  const handleReceiveInventory = async (e) => {
    e.preventDefault()
    try {
      await receiveInventory(parseInt(receiveForm.part_number), parseInt(receiveForm.quantity))
      alert('Inventory updated successfully!')
      setReceiveForm({ part_number: '', quantity: '' })
      setShowReceiveForm(false)
    } catch (err) {
      alert(err.response?.data?.error || 'Failed to receive inventory')
    }
  }

  if (loading) return <div className="loading">Loading orders...</div>

  return (
    <div className="warehouse">
      <h1>Warehouse Management</h1>

      <div className="warehouse-tabs">
        <button
          className={status === 'authorized' ? 'active' : ''}
          onClick={() => setStatus('authorized')}
        >
          Authorized Orders
        </button>
        <button
          className={status === 'shipped' ? 'active' : ''}
          onClick={() => setStatus('shipped')}
        >
          Shipped Orders
        </button>
      </div>

      <div className="warehouse-content">
        <div className="orders-section">
          <div className="section-header">
            <h2>{status === 'authorized' ? 'Orders to Fulfill' : 'Shipped Orders'}</h2>
            <button
              onClick={() => setShowReceiveForm(!showReceiveForm)}
              className="receive-btn"
            >
              {showReceiveForm ? 'Cancel' : 'Receive Inventory'}
            </button>
          </div>

          {showReceiveForm && (
            <div className="receive-form">
              <h3>Receive New Inventory</h3>
              <form onSubmit={handleReceiveInventory}>
                <div className="form-group">
                  <label>Part Number</label>
                  <input
                    type="number"
                    value={receiveForm.part_number}
                    onChange={(e) => setReceiveForm({ ...receiveForm, part_number: e.target.value })}
                    required
                  />
                </div>
                <div className="form-group">
                  <label>Quantity</label>
                  <input
                    type="number"
                    value={receiveForm.quantity}
                    onChange={(e) => setReceiveForm({ ...receiveForm, quantity: e.target.value })}
                    required
                    min="1"
                  />
                </div>
                <button type="submit" className="submit-btn">Receive</button>
              </form>
            </div>
          )}

          {orders.length === 0 ? (
            <p className="no-orders">No {status} orders found.</p>
          ) : (
            <div className="orders-list">
              {orders.map(order => (
                <div key={order.id} className="order-card">
                  <div className="order-header">
                    <div>
                      <strong>Order ID:</strong> {order.id.substring(0, 8)}...
                      <br />
                      <strong>Customer:</strong> {order.customer_name}
                      <br />
                      <strong>Date:</strong> {new Date(order.created_at).toLocaleDateString()}
                      <br />
                      <strong>Total:</strong> ${(parseFloat(order.total_price) + parseFloat(order.shipping_handling)).toFixed(2)}
                      <br />
                      <strong>Weight:</strong> {order.weight?.toFixed(2)} lbs
                    </div>
                    <div className="order-actions">
                      <button
                        onClick={() => handleViewPackingList(order.id)}
                        className="view-btn"
                      >
                        View Packing List
                      </button>
                      {status === 'authorized' && (
                        <button
                          onClick={() => handleFulfillOrder(order.id)}
                          className="fulfill-btn"
                        >
                          Mark as Fulfilled
                        </button>
                      )}
                    </div>
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>

        {packingList && (
          <div className="packing-list-section">
            <h2>Packing List</h2>
            <div className="packing-list">
              <div className="packing-header">
                <p><strong>Order ID:</strong> {packingList.order.id.substring(0, 8)}...</p>
                <p><strong>Customer:</strong> {packingList.order.customer_name}</p>
                <p><strong>Address:</strong> {packingList.order.mailing_address}</p>
                <p><strong>Total Weight:</strong> {packingList.order.weight?.toFixed(2)} lbs</p>
              </div>
              <table className="packing-table">
                <thead>
                  <tr>
                    <th>Part #</th>
                    <th>Description</th>
                    <th>Quantity</th>
                    <th>Price</th>
                    <th>Weight</th>
                  </tr>
                </thead>
                <tbody>
                  {packingList.items.map((item, idx) => (
                    <tr key={idx}>
                      <td>{item.part_number}</td>
                      <td>{item.description}</td>
                      <td>{item.quantity}</td>
                      <td>${item.price_per_unit}</td>
                      <td>{item.weight?.toFixed(2)} lbs</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>
        )}
      </div>
    </div>
  )
}

export default Warehouse

