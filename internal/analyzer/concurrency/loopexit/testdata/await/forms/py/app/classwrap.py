def sync(fn): return fn
class Repo:
    async def save(self): pass
    save = sync(save)
    def run(self):
        self.save()  # ok
