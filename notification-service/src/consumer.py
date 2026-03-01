import json
import logging
import signal
import sys
from confluent_kafka import Consumer, KafkaError, KafkaException

from src.notification import PaymentProcessedEvent, handle_payment_processed

logging.basicConfig(
    level=logging.INFO,
    format="%(asctime)s - %(levelname)s - %(message)s"
)
logger = logging.getLogger(__name__)


class NotificationConsumer:
    def __init__(self, broker: str):
        self._consumer = Consumer({
            "bootstrap.servers": broker,
            "group.id": "notification-service",
            "auto.offset.reset": "earliest",
        })
        self._running = False

    def start(self):
        self._consumer.subscribe(["payment.processed"])
        self._running = True
        logger.info("Notification service listening for payments...")

        while self._running:
            msg = self._consumer.poll(timeout=1.0)

            if msg is None:
                continue

            if msg.error():
                if msg.error().code() == KafkaError._PARTITION_EOF:
                    continue
                raise KafkaException(msg.error())
            
            logger.info(f"raw message received: {msg.value()}")

            try:
                data = json.loads(msg.value().decode("utf-8"))
                event = PaymentProcessedEvent.from_dict(data)
                handle_payment_processed(event)
            except Exception as e:
                logger.error(f"error processing message: {e}")
                continue

    def stop(self):
        logger.info("Shutting down notification service...")
        self._running = False
        self._consumer.close()