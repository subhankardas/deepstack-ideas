import os
import logging
from sqlalchemy import create_engine, text
from typing import Optional, List, Dict, Any

logger = logging.getLogger(__name__)

# --- Database Configuration ---
DB_URL = os.environ.get("DATABASE_URL", "invalid-database-url")
engine = create_engine(DB_URL)

def update_embedding(item_payload: dict, vector: list):
    with engine.connect() as connection:
        with connection.begin():
            stmt = text("UPDATE menu_items SET embedding = :embedding WHERE id = :id")
            result = connection.execute(stmt, {"id": item_payload.get('id'), "embedding": vector})
            if result.rowcount == 0:
                logger.warning(f"No item found with ID {item_payload.get('id')} to update.")
            else:
                logger.info(f"Successfully updated embedding for item ID: {item_payload.get('id')}")

def search_menu_items(vector: list, limit: int = 10, max_price: Optional[float] = None) -> List[Dict[str, Any]]:
    """
    Search menu items using semantic similarity with optional price filter.
    
    Performs hybrid search:
    1. Semantic search using pgvector cosine similarity
    2. Optional price filter if max_price is specified
    
    Args:
        vector: Query embedding vector
        limit: Maximum number of results to return
        max_price: Optional maximum price filter
        
    Returns:
        List of matching menu items with similarity scores
    """
    with engine.connect() as connection:
        # Use parameterized query to prevent SQL injection
        if max_price is not None:
            stmt = text("""
                SELECT id, name, description, price, category, 1 - (embedding <=> CAST(:embedding AS vector)) AS similarity
                FROM menu_items WHERE is_available = true AND price <= :max_price
                ORDER BY similarity DESC
                LIMIT :limit
            """)
            result = connection.execute(stmt, {"embedding": str(vector), "limit": limit, "max_price": max_price})
        else:
            stmt = text("""
                SELECT id, name, description, price, category, 1 - (embedding <=> CAST(:embedding AS vector)) AS similarity
                FROM menu_items WHERE is_available = true
                ORDER BY similarity DESC
                LIMIT :limit
            """)
            result = connection.execute(stmt, {"embedding": str(vector), "limit": limit})
        
        return [dict(row) for row in result.mappings()]
