import asyncio
from datetime import datetime

from fastapi import FastAPI, Request
from fastapi.responses import StreamingResponse

app = FastAPI()


@app.get("/")
def home():
    return {"message": "Hello from Python"}


@app.get("/events")
async def event_handler(request: Request):

    async def event_generator():

        i = 1

        while True:

            # Detect client disconnect
            if await request.is_disconnected():
                print("Client disconnected")
                break

            timestamp = datetime.now().isoformat()

            # SSE format
            yield f"data: Message {i} - {timestamp}\n\n"

            i += 1

            await asyncio.sleep(1)

    return StreamingResponse(
        event_generator(),
        media_type="text/event-stream",
        headers={
            "Cache-Control": "no-cache",
            "Connection": "keep-alive",
            "X-Accel-Buffering": "no"
        }
    )


if __name__ == "__main__":
    import uvicorn
    uvicorn.run(app, host="0.0.0.0", port=8080)