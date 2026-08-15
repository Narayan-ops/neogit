import httpx
import re

# Mock mode - use simple rule-based commit message generation
USE_MOCK = False

OLLAMA_URL = "http://localhost:11434/api/generate"
MODEL = "mistral"


async def generate_commit_message(diff: str) -> str:
    """Generate a commit message from a diff using AI or mock."""
    if USE_MOCK:
        return generate_mock_commit_message(diff)
    
    prompt = f"""You are an expert at writing Git commit messages.
Given the following diff, write a commit message in Conventional Commits format.
Only output the commit message. No explanation. No markdown.

Format:
<type>(<scope>): <short description>

- bullet point detail
- bullet point detail

Diff:
{diff}"""

    try:
        async with httpx.AsyncClient(timeout=30) as client:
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
        # Fallback to mock if AI is unavailable
        return generate_mock_commit_message(diff)


def generate_mock_commit_message(diff: str) -> str:
    """Generate a simple commit message using rule-based approach."""
    # Extract file extensions and patterns
    file_types = set(re.findall(r'\.(\w+)', diff))
    
    # Determine commit type based on content
    commit_type = "feat"
    if "delete" in diff.lower() or "remove" in diff.lower():
        commit_type = "fix"
    elif "fix" in diff.lower() or "bug" in diff.lower():
        commit_type = "fix"
    elif "update" in diff.lower() or "modify" in diff.lower():
        commit_type = "feat"
    elif "test" in diff.lower():
        commit_type = "test"
    elif "doc" in diff.lower() or "readme" in diff.lower():
        commit_type = "docs"
    
    # Determine scope based on file types
    scope = ""
    if "js" in file_types:
        scope = "javascript"
    elif "go" in file_types:
        scope = "go"
    elif "py" in file_types:
        scope = "python"
    elif "md" in file_types:
        scope = "docs"
    
    # Count files
    file_count = len(re.findall(r'File:', diff))
    
    # Build message
    if scope:
        message = f"{commit_type}({scope}): "
    else:
        message = f"{commit_type}: "
    
    if file_count == 1:
        message += "update file"
    else:
        message += f"update {file_count} files"
    
    return message
