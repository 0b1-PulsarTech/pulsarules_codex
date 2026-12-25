from app import repo
def run(pair):
    repo, _ = pair
    repo.save()  # ok
