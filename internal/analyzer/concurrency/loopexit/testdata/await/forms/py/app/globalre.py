async def save(): pass
def swap(other):
    global save
    save = other
def run():
    save()  # ok
