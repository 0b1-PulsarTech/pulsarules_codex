async def save(): pass
run = lambda: save()  # ok
items = [save() for _ in range(2)]  # ok
