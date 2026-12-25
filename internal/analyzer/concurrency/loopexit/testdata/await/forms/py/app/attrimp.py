from app import repo
import app.repo
import app.repo as rr
repo.save()  # BAD
app.repo.save()  # BAD
rr.save()  # BAD
