async def save(): pass
def run(value):
    match value:
        case [save, _]:
            save()  # ok
