# Agent instructions

## Error handling

- Return unexpected errors immediately before handling expected cases. Use an early-return guard for errors that are not part of the expected control flow, then handle expected cases such as `os.IsNotExist` separately.

## Function decomposition

- Do not extract a function or variable from its original function when it is used in fewer than three places or the extracted code is fewer than 10 lines.
