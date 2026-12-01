# Pytest skips this directory during recursive discovery and honors explicit paths into it.
collect_ignore = ["integration"]


def pytest_addoption(parser):
    parser.addoption(
        "--rocketcan",
        metavar="PATH",
        help="RocketCAN YAML for the parsley-ts integration checks",
    )
