import asyncio
from app.repo import save as keep
import app.repo


async def load():
    pass


def plain():
    pass


@shared_task
async def queued():
    pass


async def pages():
    yield 1


class Feed:
    async def push(self):
        pass

    async def run(self, group, client):
        self.push()
        load()
        keep()
        app.repo.save()
        plain()
        queued()
        pages()
        client.push()
        await load()
        one = load()
        asyncio.create_task(load()).add_done_callback(print)
        group.create_task(load())
        await asyncio.gather(load(), self.push())
        yield load()
        return load()
