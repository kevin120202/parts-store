import { useState, useEffect } from 'react'
import {
  getShippingCharges,
  createShippingCharge,
  deleteShippingCharge,
  getAdminOrders,
  getOrderDetail
} from '../utils/api'
import './Admin.css'

function Admin() {
  const [activeTab, setActiveTab] = useState('shipping')
  const [shippingCharges, setShippingCharges] = useState([])
  const [orders, setOrders] = useState([])
  const [selectedOrder, setSelectedOrder] = useState(null)
  const [orderDetail, setOrderDetail] = useState(null)
  const [loading, setLoading] = useState(false)
  const [filters, setFilters] = useState({
    dateFrom: '',
    dateTo: '',
    status: '',
    priceFrom: '',
    priceTo: ''
  })
  const [newCharge, setNewCharge] = useState({
    min_weight: '',
    max_weight: '',
    charge: ''
  })

  useEffect(() => {
    if (activeTab === 'shipping') {
      loadShippingCharges()
    }
  }, [activeTab])

  useEffect(() => {
    if (activeTab === 'orders') {
      loadOrders()
    }
  }, [activeTab, filters])

  const loadShippingCharges = async () => {
    try {
      setLoading(true)
      const data = await getShippingCharges()
      setShippingCharges(data)
    } catch (err) {
      console.error('Failed to load shipping charges:', err)
    } finally {
      setLoading(false)
    }
  }

  const loadOrders = async () => {
    try {
      setLoading(true)
      const data = await getAdminOrders(filters)
      setOrders(data)
      setSelectedOrder(null)
      setOrderDetail(null)
    } catch (err) {
      console.error('Failed to load orders:', err)
    } finally {
      setLoading(false)
    }
  }

  const handleCreateCharge = async (e) => {
    e.preventDefault()
    try {
      await createShippingCharge(
        parseFloat(newCharge.min_weight),
        parseFloat(newCharge.max_weight),
        parseFloat(newCharge.charge)
      )
      alert('Shipping charge created!')
      setNewCharge({ min_weight: '', max_weight: '', charge: '' })
      await loadShippingCharges()
    } catch (err) {
      alert(err.response?.data?.error || 'Failed to create shipping charge')
    }
  }

  const handleDeleteCharge = async (id) => {
    if (!confirm('Delete this shipping charge?')) return
    try {
      await deleteShippingCharge(id)
      await loadShippingCharges()
    } catch (err) {
      alert('Failed to delete shipping charge: ' + err.message)
    }
  }

  const handleViewOrder = async (orderId) => {
    try {
      const data = await getOrderDetail(orderId)
      setOrderDetail(data)
      setSelectedOrder(orderId)
    } catch (err) {
      alert('Failed to load order details: ' + err.message)
    }
  }

  const handleFilterChange = (key, value) => {
    setFilters(prev => ({ ...prev, [key]: value }))
  }

  return (
    <div className="admin">
      <h1>Admin Dashboard</h1>

      <div className="admin-tabs">
        <button
          className={activeTab === 'shipping' ? 'active' : ''}
          onClick={() => setActiveTab('shipping')}
        >
          Shipping Charges
        </button>
        <button
          className={activeTab === 'orders' ? 'active' : ''}
          onClick={() => setActiveTab('orders')}
        >
          Orders
        </button>
      </div>

      {activeTab === 'shipping' && (
        <div className="shipping-section">
          <h2>Manage Shipping Charges</h2>
          
          <div className="create-charge-form">
            <h3>Create New Shipping Charge</h3>
            <form onSubmit={handleCreateCharge}>
              <div className="form-row">
                <div className="form-group">
                  <label>Min Weight (lbs)</label>
                  <input
                    type="number"
                    step="0.01"
                    value={newCharge.min_weight}
                    onChange={(e) => setNewCharge({ ...newCharge, min_weight: e.target.value })}
                    required
                  />
                </div>
                <div className="form-group">
                  <label>Max Weight (lbs)</label>
                  <input
                    type="number"
                    step="0.01"
                    value={newCharge.max_weight}
                    onChange={(e) => setNewCharge({ ...newCharge, max_weight: e.target.value })}
                    required
                  />
                </div>
                <div className="form-group">
                  <label>Charge ($)</label>
                  <input
                    type="number"
                    step="0.01"
                    value={newCharge.charge}
                    onChange={(e) => setNewCharge({ ...newCharge, charge: e.target.value })}
                    required
                  />
                </div>
                <button type="submit" className="submit-btn">Create</button>
              </div>
            </form>
          </div>

          {loading ? (
            <div className="loading">Loading...</div>
          ) : (
            <table className="charges-table">
              <thead>
                <tr>
                  <th>Min Weight</th>
                  <th>Max Weight</th>
                  <th>Charge</th>
                  <th>Created</th>
                  <th>Action</th>
                </tr>
              </thead>
              <tbody>
                {shippingCharges.map(charge => (
                  <tr key={charge.id}>
                    <td>{charge.min_weight} lbs</td>
                    <td>{charge.max_weight} lbs</td>
                    <td>${charge.charge.toFixed(2)}</td>
                    <td>{new Date(charge.created_at).toLocaleDateString()}</td>
                    <td>
                      <button
                        onClick={() => handleDeleteCharge(charge.id)}
                        className="delete-btn"
                      >
                        Delete
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </div>
      )}

      {activeTab === 'orders' && (
        <div className="orders-admin-section">
          <h2>Order Management</h2>

          <div className="filters">
            <h3>Filters</h3>
            <div className="filter-row">
              <div className="form-group">
                <label>Date From</label>
                <input
                  type="date"
                  value={filters.dateFrom}
                  onChange={(e) => handleFilterChange('dateFrom', e.target.value)}
                />
              </div>
              <div className="form-group">
                <label>Date To</label>
                <input
                  type="date"
                  value={filters.dateTo}
                  onChange={(e) => handleFilterChange('dateTo', e.target.value)}
                />
              </div>
              <div className="form-group">
                <label>Status</label>
                <select
                  value={filters.status}
                  onChange={(e) => handleFilterChange('status', e.target.value)}
                >
                  <option value="">All</option>
                  <option value="authorized">Authorized</option>
                  <option value="shipped">Shipped</option>
                </select>
              </div>
              <div className="form-group">
                <label>Min Price</label>
                <input
                  type="number"
                  step="0.01"
                  value={filters.priceFrom}
                  onChange={(e) => handleFilterChange('priceFrom', e.target.value)}
                  placeholder="$"
                />
              </div>
              <div className="form-group">
                <label>Max Price</label>
                <input
                  type="number"
                  step="0.01"
                  value={filters.priceTo}
                  onChange={(e) => handleFilterChange('priceTo', e.target.value)}
                  placeholder="$"
                />
              </div>
            </div>
          </div>

          {loading ? (
            <div className="loading">Loading orders...</div>
          ) : (
            <div className="admin-orders-content">
              <div className="orders-list-admin">
                <h3>Orders ({orders.length})</h3>
                {orders.length === 0 ? (
                  <p className="no-orders">No orders found.</p>
                ) : (
                  <table className="orders-table">
                    <thead>
                      <tr>
                        <th>Order ID</th>
                        <th>Date</th>
                        <th>Customer</th>
                        <th>Status</th>
                        <th>Total</th>
                        <th>Action</th>
                      </tr>
                    </thead>
                    <tbody>
                      {orders.map(order => (
                        <tr key={order.id} className={selectedOrder === order.id ? 'selected' : ''}>
                          <td>{order.id.substring(0, 8)}...</td>
                          <td>{new Date(order.created_at).toLocaleDateString()}</td>
                          <td>{order.customer_name}</td>
                          <td>
                            <span className={`status-badge ${order.status}`}>
                              {order.status}
                            </span>
                          </td>
                          <td>${(order.total_price + order.shipping_handling).toFixed(2)}</td>
                          <td>
                            <button
                              onClick={() => handleViewOrder(order.id)}
                              className="view-btn"
                            >
                              View Details
                            </button>
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                )}
              </div>

              {orderDetail && (
                <div className="order-detail-panel">
                  <h3>Order Details</h3>
                  <div className="detail-section">
                    <h4>Order Information</h4>
                    <p><strong>Order ID:</strong> {orderDetail.order.id}</p>
                    <p><strong>Status:</strong> {orderDetail.order.status}</p>
                    <p><strong>Date:</strong> {new Date(orderDetail.order.created_at).toLocaleString()}</p>
                    <p><strong>Subtotal:</strong> ${orderDetail.order.total_price.toFixed(2)}</p>
                    <p><strong>Shipping:</strong> ${orderDetail.order.shipping_handling.toFixed(2)}</p>
                    <p><strong>Total:</strong> ${(orderDetail.order.total_price + orderDetail.order.shipping_handling).toFixed(2)}</p>
                  </div>
                  <div className="detail-section">
                    <h4>Customer Information</h4>
                    <p><strong>Name:</strong> {orderDetail.order.customer_name}</p>
                    <p><strong>Email:</strong> {orderDetail.order.customer_email}</p>
                    <p><strong>Address:</strong> {orderDetail.order.mailing_address}</p>
                    {orderDetail.order.authorization_number && (
                      <p><strong>Auth #:</strong> {orderDetail.order.authorization_number}</p>
                    )}
                  </div>
                  <div className="detail-section">
                    <h4>Items</h4>
                    <table className="detail-items-table">
                      <thead>
                        <tr>
                          <th>Part #</th>
                          <th>Description</th>
                          <th>Qty</th>
                          <th>Price</th>
                          <th>Weight</th>
                        </tr>
                      </thead>
                      <tbody>
                        {orderDetail.items.map((item, idx) => (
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
          )}
        </div>
      )}
    </div>
  )
}

export default Admin

