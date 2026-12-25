from app.repo import save
import asyncio
def run():
    save()  # BAD
async def ok():
    await save()  # ok
    keep = save()  # ok
    asyncio.run(save())  # ok
    return save()  # ok
