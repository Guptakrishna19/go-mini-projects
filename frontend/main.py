from fastapi import FastAPI

from fastapi.middleware.cors import CORSMiddleware
from api.go_apis import router
app = FastAPI(title="Go API")
app.include_router(router)

app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)
@app.get("/")
async def read_root():
    return {"Hello": "World"}

