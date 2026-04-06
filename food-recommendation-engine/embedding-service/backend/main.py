import logging
import os
import sys
from fastapi import FastAPI, HTTPException

# Add the common directory to the system path
sys.path.append(os.path.join(os.path.dirname(__file__), '..'))

from common.database import search_menu_items
from common.prompts import parse_query_with_llm
from common.embedding_client import embeddings_model

# --- Global Configuration ---
logging.basicConfig(level=logging.INFO, format='%(asctime)s - %(levelname)s - %(message)s')
logger = logging.getLogger(__name__)

# --- FastAPI App ---
app = FastAPI()


@app.get("/recommend", responses={500: {"description": "Internal Server Error"}})
async def recommend(query: str, limit: int = 10):
    try:
        # Step 1: Use Llama3.2 to parse query and extract intent + filters
        # Example: "cheesecake under 10 dollars" -> {"intent": "cheesecake", "max_price": 10}
        parsed_query = parse_query_with_llm(query)
        intent = parsed_query.get("intent", query)
        max_price = parsed_query.get("max_price")
        
        logger.info(f"Original query: '{query}'")
        logger.info(f"Parsed intent: '{intent}'")
        logger.info(f"Max price filter: {max_price}")
        
        # Step 2: Embed combined query + intent for richer semantic context
        combined_query_text = f"Query: {query} | Intent: {intent}"
        query_embedding = embeddings_model.embed_query(combined_query_text)
        logger.info(f"Embedding generated for: '{combined_query_text}'")

        # Step 3: Search pgvector with semantic + price filter
        results = search_menu_items(query_embedding, limit, max_price)
        logger.info(f"Found {len(results)} recommendations")
        return {"recommendations": results}
    except Exception as e:
        logger.error(f"Error during recommendation: {e}")
        raise HTTPException(status_code=500, detail="Internal Server Error")

if __name__ == "__main__":
    import uvicorn
    logger.info("Starting FastAPI server...")
    uvicorn.run(app, host="127.0.0.1", port=8000)
