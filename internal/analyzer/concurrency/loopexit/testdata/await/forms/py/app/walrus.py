async def save(): pass
def run(pick):
    if (save := pick()):
        save()  # ok
