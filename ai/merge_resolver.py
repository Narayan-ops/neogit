import httpx

OLLAMA_URL = "http://localhost:11434/api/generate"
MODEL = "codellama"


async def resolve_conflict(ancestor: str, ours: str, theirs: str) -> str:
    """Resolve a merge conflict using AI."""
    prompt = f"""You are resolving a code merge conflict.

Common ancestor:
{ancestor}

Our version:
{ours}

Their version:
{theirs}

Produce the correctly merged result.
Output only the resolved code. No explanation. No markdown fences."""

    try:
        async with httpx.AsyncClient(timeout=60) as client:
            resp = await client.post(
                OLLAMA_URL,
                json={
                    "model": MODEL,
                    "prompt": prompt,
                    "stream": False
                }
            )
            resp.raise_for_status()
            return resp.json()["response"].strip()
    except Exception as e:
        # Fallback: return a marker indicating AI resolution failed
        return f"<<<<<<< AI_RESOLUTION_FAILED\nError: {str(e)}\n>>>>>>> PLEASE_RESOLVE_MANUALLY"
