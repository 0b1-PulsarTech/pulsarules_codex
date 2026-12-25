async def save(): pass
class Repo:
    def save(self): pass
    def run(self):
        self.save()  # ok
        save()  # BAD
