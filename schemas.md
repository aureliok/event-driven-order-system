Topic: order.created
{
  orderId: string (uuid)
  customerId: string
  items: { productId: string, quantity: number, price: number }[]
  totalAmount: number
  createdAt: string (ISO date)
}