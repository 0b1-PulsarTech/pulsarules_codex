class Repo:
    async def save(self): pass
    def run(self):
        class Inner(Other):
            def go(self):
                self.save()  # ok
