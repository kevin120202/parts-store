import axios from 'axios'

const API_BASE_URL = 'http://localhost:5050/api'

// Get session ID from localStorage or generate new one
export const getSessionId = () => {
  let sessionId = localStorage.getItem('session_id')
  if (!sessionId) {
    sessionId = `session_${Date.now()}_${Math.random().toString(36).substr(2, 9)}`
    localStorage.setItem('session_id', sessionId)
  }
  return sessionId
}

// Products
export const getProducts = async () => {
  const response = await axios.get(`${API_BASE_URL}/products`)
  return response.data.parts
}

// Cart
export const getCart = async (sessionId) => {
  const response = await axios.get(`${API_BASE_URL}/cart?session_id=${sessionId}`)
  return response.data
}

export const addToCart = async (sessionId, partNumber, quantity) => {
  const response = await axios.post(`${API_BASE_URL}/cart/add`, {
    session_id: sessionId,
    part_number: partNumber,
    quantity: quantity
  })
  return response.data
}

export const removeFromCart = async (sessionId, partNumber) => {
  const response = await axios.delete(`${API_BASE_URL}/cart/remove`, {
    data: {
      session_id: sessionId,
      part_number: partNumber
    }
  })
  return response.data
}

// Orders
export const createOrder = async (orderData) => {
  const response = await axios.post(`${API_BASE_URL}/orders`, orderData)
  return response.data
}

// Warehouse
export const getWarehouseOrders = async (status = 'authorized') => {
  const response = await axios.get(`${API_BASE_URL}/warehouse/orders?status=${status}`)
  return response.data.orders || []
}

export const getPackingList = async (orderId) => {
  const response = await axios.get(`${API_BASE_URL}/warehouse/packing-list?order_id=${orderId}`)
  return response.data
}

export const fulfillOrder = async (orderId) => {
  const response = await axios.post(`${API_BASE_URL}/warehouse/fulfill`, {
    order_id: orderId
  })
  return response.data
}

export const receiveInventory = async (partNumber, quantity) => {
  const response = await axios.post(`${API_BASE_URL}/warehouse/receive`, {
    part_number: partNumber,
    quantity: quantity
  })
  return response.data
}

// Admin
export const getShippingCharges = async () => {
  const response = await axios.get(`${API_BASE_URL}/admin/shipping-charges`)
  return response.data.shipping_charges || []
}

export const createShippingCharge = async (minWeight, maxWeight, charge) => {
  const response = await axios.post(`${API_BASE_URL}/admin/shipping-charges`, {
    min_weight: minWeight,
    max_weight: maxWeight,
    charge: charge
  })
  return response.data
}

export const deleteShippingCharge = async (id) => {
  const response = await axios.delete(`${API_BASE_URL}/admin/shipping-charges`, {
    data: { id }
  })
  return response.data
}

export const getAdminOrders = async (filters = {}) => {
  const params = new URLSearchParams()
  if (filters.dateFrom) params.append('date_from', filters.dateFrom)
  if (filters.dateTo) params.append('date_to', filters.dateTo)
  if (filters.status) params.append('status', filters.status)
  if (filters.priceFrom) params.append('price_from', filters.priceFrom)
  if (filters.priceTo) params.append('price_to', filters.priceTo)
  
  const response = await axios.get(`${API_BASE_URL}/admin/orders?${params}`)
  return response.data.orders || []
}

export const getOrderDetail = async (orderId) => {
  const response = await axios.get(`${API_BASE_URL}/admin/orders/${orderId}`)
  return response.data
}

