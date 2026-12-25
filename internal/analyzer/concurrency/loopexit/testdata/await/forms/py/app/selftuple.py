class Repo:
    def __init__(self, pair):
        self.save, self.load = pair
    async def save(self): pass
    def run(self):
        self.save()  # ok
