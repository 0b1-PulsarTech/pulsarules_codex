async def save(): pass
def run(opener):
    with opener() as save:
        save()  # ok
