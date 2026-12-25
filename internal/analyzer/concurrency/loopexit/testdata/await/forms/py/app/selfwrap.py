class Repo:
    def __init__(self, sync):
        self.save = sync
    async def save(self): pass
    def run(self):
        self.save()  # ok
