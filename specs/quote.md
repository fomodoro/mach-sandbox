# Quote invariant

The quote total is quantity multiplied by unit price in integer cents. Quantity must be between 1 and 100 inclusive. Negative prices and integer overflow must be rejected. The HTTP fixture returns status 400 for invalid quantities and an exact JSON total for valid quantities.
