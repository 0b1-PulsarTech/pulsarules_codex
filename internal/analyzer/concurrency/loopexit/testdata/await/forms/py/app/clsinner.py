class Repo:
    async def save(self): pass
    def make(self):
        class Inner:
            def go(self):
                self.save()  # ok
