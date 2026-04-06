"""
Centralized prompt templates for consistent embedding generation.
Uses local Ollama models:
- nomic-embed-text: For semantic embeddings
- llama3.2: For parsing queries and extracting intent/filters
"""

import json
import logging
import requests

logger = logging.getLogger(__name__)


def format_menu_item_for_embedding(name: str, description: str, category: str) -> str:
    """
    Format a menu item for embedding generation with rich context.
    Includes name, description, and category to capture all semantic aspects
    of the food item for intelligent search matching.
    
    Args:
        name: The name of the food item
        description: The description of the food item
        category: The category of the food item
        
    Returns:
        A formatted prompt string for embedding
    """
    return f"{name}. {description}. Category: {category}."


def parse_query_with_llm(query: str) -> dict:
    """
    Use local Llama3.2 to parse user query and extract intent and filters.
    
    Extracts semantic intent (what they're looking for) and optional filters
    like max_price, category preferences, dietary restrictions, etc.
    
    Args:
        query: The user's natural language search query
        
    Returns:
        A dictionary with 'intent' and optional filters like 'max_price', 'category'
        Example: {"intent": "healthy sweet dessert", "max_price": 15, "category": "Dessert"}
    """
    
    prompt = f"""Parse the following food search query and extract the intent and any filters.
Return a valid JSON with keys: "intent" (the semantic search intent), "max_price" (if mentioned), "category" (if specific category requested).
Only include price/category if explicitly mentioned in the query.
Query: {query}
Return only valid JSON, no other text."""
    
    try:
        # Call Ollama API directly via HTTP
        # Use 'ollama' hostname for Docker service discovery (not localhost)
        response = requests.post(
            "http://localhost:11434/api/generate",
            json={
                "model": "llama3.2",
                "prompt": prompt,
                "stream": False,
                "temperature": 0  # Keep temperature at 0 for strict data extraction
            },
            timeout=30
        )
        response.raise_for_status()
        
        result = response.json()
        response_text = result.get("response", "").strip()
        
        # Try to parse JSON from response
        parsed = json.loads(response_text)
        return parsed
    except json.JSONDecodeError as e:
        logger.warning(f"Failed to parse LLM response as JSON: {e}. Using query as intent.")
        return {"intent": query}
    except requests.RequestException as e:
        logger.error(f"Error calling Ollama service: {e}. Using query as intent.")
        return {"intent": query}
    except Exception as e:
        logger.error(f"Error parsing query with LLM: {e}. Using query as intent.")
        return {"intent": query}


def format_query_for_embedding(query: str) -> str:
    """
    Format a user query for embedding generation.
    Uses LLM to parse the query and extract the semantic intent.
    
    Args:
        query: The user's natural language search query
        
    Returns:
        The extracted semantic intent for embedding
    """
    parsed = parse_query_with_llm(query)
    intent = parsed.get("intent", query)
    return intent



