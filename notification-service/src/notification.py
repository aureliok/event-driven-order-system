from dataclasses import dataclass
from datetime import datetime
from enum import Enum


class PaymentStatus(Enum):
    APPROVED = "APPROVED"
    DECLINED = "DECLINED"


@dataclass
class PaymentProcessedEvent:
    paymentId: str
    orderId: str
    customerId: str
    totalAmount: float
    status: PaymentStatus
    processedAt: datetime

    @staticmethod
    def from_dict(data: dict) -> "PaymentProcessedEvent":
        return PaymentProcessedEvent(
            paymentId=data["paymentId"],
            orderId=data["orderId"],
            customerId=data["customerId"],
            totalAmount=data["totalAmount"],
            status=PaymentStatus(data["status"]),
            processedAt=datetime.fromisoformat(data["processedAt"]),
        )


def handle_payment_processed(event: PaymentProcessedEvent) -> None:
    if event.status == PaymentStatus.APPROVED:
        print(f"✅ Payment APPROVED for order {event.orderId} "
              f"(customer {event.customerId}) "
              f"amount: ${event.totalAmount:.2f}")
    else:
        print(f"❌ Payment DECLINED for order {event.orderId} "
              f"(customer {event.customerId}) "
              f"amount: ${event.totalAmount:.2f}")