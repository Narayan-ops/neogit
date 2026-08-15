import httpx

OLLAMA_URL = "http://localhost:11434/api/generate"
MODEL = "mistral"


def semantic_diff(old_source: str, new_source: str, lang: str) -> str:
    """Generate a semantic diff using AST parsing and AI.
    
    This is a simplified version. The full implementation would use tree-sitter
    to parse the source code into ASTs and compare at the function/class level.
    """
    # TODO: Implement tree-sitter AST parsing
    # For now, use AI to provide a high-level summary
    
    prompt = f"""You are analyzing code changes.
Given the old and new versions of a {lang} file, provide a semantic summary
of what changed at the function/class level.

Old version:
{old_source}

New version:
{new_source}

Provide a plain-English summary of the semantic changes. Focus on:
- Functions that were added/removed/modified
- Classes that were added/removed/modified
- The overall purpose of the changes

Only output the summary. No markdown."""

    try:
        # Use httpx for synchronous request
        with httpx.Client(timeout=30) as client:
            resp = client.post(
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
        return f"Semantic analysis unavailable: {str(e)}"
