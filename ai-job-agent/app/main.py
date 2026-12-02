
from fastapi import FastAPI
from app.api.routes import jobs

app = FastAPI(
    title="AI Job Application Agent",
    version="0.1.0"
)

app.include_router(jobs.router, prefix="/api/v1/jobs")


@app.get("/health")
def health():
    return {"status": "healthy"}

@app.get("/")
def root():
    return {
        "message": "AI Job Agent is running!",
        "version": "0.1.0"
    }