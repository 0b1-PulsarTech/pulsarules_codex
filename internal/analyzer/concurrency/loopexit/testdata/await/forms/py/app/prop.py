class Repo:
    @property
    async def save(self): pass
    def run(self):
        self.save()  # ok
