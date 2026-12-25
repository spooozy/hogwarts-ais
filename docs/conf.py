project = "АИС «Хогвартс» — Документация проекта"
language = "ru"

extensions = [
    "myst_parser",
    "sphinxcontrib.mermaid",
]

myst_fence_as_directive = ["mermaid"]
html_theme = "sphinx_rtd_theme"
exclude_patterns = ["_build", "Thumbs.db", ".DS_Store"]