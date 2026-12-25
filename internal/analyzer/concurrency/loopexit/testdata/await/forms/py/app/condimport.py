try:
    from app.slow import save
except ImportError:
    from app.repo import save
save()  # ok
