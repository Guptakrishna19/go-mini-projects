from fastapi import FastAPI,APIRouter,Form
import json

router = APIRouter(tags=["Go API"])

@router.get("/hello")
async def read_root():
    return {"Hello": "World"}

@router.post("/post_data")
async def post_data(data:dict):
    print(type(data))
    return {"you posted :",json.dumps(data)}

@router.post("/post_form")
async def post_form(name: str = Form(...), age: str = Form(...), company: str = Form(...)):
    return {"you posted": {"name": name, "age": age, "company": company}}