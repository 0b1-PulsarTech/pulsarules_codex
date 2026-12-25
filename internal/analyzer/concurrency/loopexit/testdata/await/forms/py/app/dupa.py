async def save(): pass
class A:
    async def save(self): pass
    def run(self):
        self.save()  # BAD
def f(save): pass
def g():
    save()  # miss
