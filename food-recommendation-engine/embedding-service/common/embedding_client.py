import os
import requests
import logging

logger = logging.getLogger(__name__)

# --- Embedding Model (Local Ollama) ---
# Connects to Ollama: Uses nomic-embed-text model for semantic embeddings

class OllamaEmbeddingClient:
    """Direct HTTP client for Ollama embeddings API"""
    
    def __init__(self, model: str = "nomic-embed-text", base_url: str = "http://ollama:11434"):
        self.model = model
        self.base_url = base_url
        self.embed_endpoint = f"{base_url}/api/embed"
    
    def embed_query(self, text: str) -> list:
        """
        Generate embedding for a query string.
        
        Args:
            text: The text to embed
            
        Returns:
            A list representing the embedding vector
        """
        return self._embed_text(text)
    
    def embed_documents(self, texts: list) -> list:
        """
        Generate embeddings for multiple documents.
        
        Args:
            texts: List of text strings to embed
            
        Returns:
            List of embedding vectors
        """
        embeddings = []
        for text in texts:
            embedding = self._embed_text(text)
            embeddings.append(embedding)
        return embeddings
    
    def _embed_text(self, text: str) -> list:
        """
        Internal method to call Ollama embeddings API.
        
        Args:
            text: Text to embed
            
        Returns:
            Embedding vector as a list
        """
        try:
            response = requests.post(
                self.embed_endpoint,
                json={
                    "model": self.model,
                    "input": text
                },
                timeout=30
            )
            response.raise_for_status()
            
            result = response.json()
            # Ollama returns embeddings in the "embeddings" field (list of lists)
            embeddings = result.get("embeddings", [])
            if embeddings:
                return embeddings[0]  # Return first (and only) embedding
            else:
                logger.error(f"No embeddings returned from Ollama for text: {text}")
                return []
                
        except requests.RequestException as e:
            logger.error(f"Error calling Ollama embeddings API: {e}")
            raise
        except Exception as e:
            logger.error(f"Error processing embedding response: {e}")
            raise


# Initialize the embedding client
embeddings_model = OllamaEmbeddingClient(
    model="nomic-embed-text",
    base_url="http://localhost:11434"
)
