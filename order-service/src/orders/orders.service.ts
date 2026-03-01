import { Injectable, OnModuleDestroy, OnModuleInit } from "@nestjs/common";
import { Kafka, Producer } from "kafkajs";
import { CreateOrderDto } from "./dto/create-order.dto";
import { randomUUID } from "crypto";
import { Order } from "./interfaces/order.interface";

@Injectable()
export class OrdersService implements OnModuleInit, OnModuleDestroy {
    private producer: Producer;

    constructor() {
        const kafka = new Kafka({
            clientId: 'order-service',
            brokers: [process.env.KAFKA_BROKER || 'localhost:9092'],
            retry: {
                initialRetryTime: 300,
                retries: 10,
            }
        });

        this.producer = kafka.producer();
    }

    async onModuleInit() {
        await this.producer.connect();
        console.log('Kafka producer connected');
    }

    async onModuleDestroy() {
        await this.producer.disconnect();
        console.log('Kafka producer disconnected');
    }

    async createOrder(dto: CreateOrderDto) {
        const order: Order = {
            orderId: randomUUID(),
            customerId: dto.customerId,
            items: dto.items,
            totalAmount: dto.items.reduce(
                (sum, item) => sum + item.price * item.quantity, 0
            ),
            createdAt: new Date().toISOString(),
        };

        try {
            await this.producer.send({
                topic: 'order.created',
                messages: [
                    {
                        key: order.orderId,
                        value: JSON.stringify(order),
                    },
                ],
            });
        } catch (error) {
            console.error(`Failed to produce order event: ${error}`);
            throw new Error('Failed to publish order event');
        }


        return order;
    }
}