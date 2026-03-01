import { Order, OrderItem } from '../interfaces/order.interface';

export class OrderResponseDto {
  orderId: string;
  customerId: string;
  items: OrderItem[];
  totalAmount: number;
  createdAt: string;

  static fromOrder(order: Order): OrderResponseDto {
    const dto = new OrderResponseDto();
    dto.orderId = order.orderId;
    dto.customerId = order.customerId;
    dto.items = order.items;
    dto.totalAmount = order.totalAmount;
    dto.createdAt = order.createdAt;
    return dto;
  }
}