@sync_methods
class Repo:
    async def save(self): pass
    def run(self):
        self.save()  # ok
