from x import sync_wrap
@sync_wrap
async def save(): pass
save()  # ok
