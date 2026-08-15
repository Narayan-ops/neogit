from fastapi import FastAPI
from pydantic import BaseModel
from commit_message import generate_commit_message
from semantic_diff import semantic_diff
from merge_resolver import resolve_conflict
from time_machine import search_history

app = FastAPI(title="NeoGit AI Service", version="1.0.0")


class DiffRequest(BaseModel):
    diff: str


class SemanticDiffRequest(BaseModel):
    old_source: str
    new_source: str
    language: str  # "python", "go", "javascript"


class MergeRequest(BaseModel):
    ancestor: str
    ours: str
    theirs: str


class SearchRequest(BaseModel):
    query: str
    repo_path: str


@app.post("/commit-message")
async def commit_message_endpoint(req: DiffRequest):
    """Generate a commit message from a diff using AI."""
    msg = await generate_commit_message(req.diff)
    return {"message": msg}


@app.post("/semantic-diff")
async def semantic_diff_endpoint(req: SemanticDiffRequest):
    """Generate a semantic diff using AST parsing."""
    result = semantic_diff(req.old_source, req.new_source, req.language)
    return {"summary": result}


@app.post("/resolve")
async def resolve_endpoint(req: MergeRequest):
    """Resolve merge conflicts using AI."""
    result = await resolve_conflict(req.ancestor, req.ours, req.theirs)
    return {"resolved": result}


@app.post("/when")
async def when_endpoint(req: SearchRequest):
    """Search commit history for when a query was introduced or modified."""
    result = await search_history(req.query, req.repo_path)
    return result


@app.get("/health")
async def health_check():
    """Health check endpoint."""
    return {"status": "healthy"}


if __name__ == "__main__":
    import uvicorn
    uvicorn.run(app, host="0.0.0.0", port=7700)
