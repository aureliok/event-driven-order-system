import os
import signal
import sys

from src.consumer import NotificationConsumer


def main():
    broker = os.getenv("KAFKA_BROKER", "localhost:9092")
    consumer = NotificationConsumer(broker)

    def handle_shutdown(signum, frame):
        consumer.stop()
        sys.exit(0)

    signal.signal(signal.SIGINT, handle_shutdown)
    signal.signal(signal.SIGTERM, handle_shutdown)

    consumer.start()


if __name__ == "__main__":
    main()