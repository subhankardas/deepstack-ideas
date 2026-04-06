import os
import json
import logging
import sys
from confluent_kafka import Consumer

# Add the common directory to the system path
sys.path.append(os.path.join(os.path.dirname(__file__), '..'))

from common.database import update_embedding
from common.embedding_client import embeddings_model
from common.prompts import format_menu_item_for_embedding

# --- Global Configuration ---
logging.basicConfig(level=logging.INFO, format='%(asctime)s - %(levelname)s - %(message)s')
logger = logging.getLogger(__name__)

# --- Kafka Consumer ---
def process_message(msg):
    try:
        raw_value = msg.value()
        if raw_value is None:
            logger.warning("Received empty message; skipping.")
            return
        payload = json.loads(raw_value.decode('utf-8'))
        if payload.get("type") == 'menu-item-delete':
            logger.info(f"Skipping delete event for item ID: {payload.get('payload_id')}")
            return
        item_payload = payload.get("payload", {})
        name = item_payload.get("name", "")
        description = item_payload.get("description", "")
        category = item_payload.get("category", "")
        
        # Use centralized prompt template for consistent embedding
        document_to_embed = format_menu_item_for_embedding(name, description, category)
        
        vector = embeddings_model.embed_documents([document_to_embed])[0]
        update_embedding(item_payload, vector)
    except json.JSONDecodeError:
        logger.error("Received invalid JSON payload.")
    except Exception as e:
        logger.error(f"Error during embedding generation: {e}")

def consume_and_embed():
    kafka_broker = os.environ.get("KAFKA_BROKER_URL", "invalid-kafka-url")
    consumer = Consumer({
        'bootstrap.servers': kafka_broker,
        'group.id': 'embedding-service-group',
        'auto.offset.reset': 'earliest'
    })
    consumer.subscribe(['menu-events'])
    logger.info("Listening for Kafka messages...")
    try:
        while True:
            msg = consumer.poll(1.0)
            if msg is None:
                continue
            if msg.error():
                logger.error(f"Kafka Error: {msg.error()}")
                continue
            process_message(msg)
    except KeyboardInterrupt:
        logger.info("Stopping consumer.")
    finally:
        consumer.close()

if __name__ == "__main__":
    consume_and_embed()
