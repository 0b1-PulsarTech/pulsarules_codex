class Base:
    async def save(self): pass
class Repo(Base):
    def run(self):
        self.save()  # miss
class Other:
    def go(self, repo):
        Repo().save()  # miss
        async def job(): pass
        job()  # miss
