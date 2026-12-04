class RocketCANError(ValueError):
    """Raised when RocketCAN input data is invalid. The message includes the path to the bad value."""

    def __init__(self, path: str | None, message: str):
        self.path = path
        self.message = message
        super().__init__(f"{path}: {message}" if path else message)


class ValidationError(Exception):
    """Raised when the optional check of generated files fails."""
