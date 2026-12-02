# EXAMPLES

Each example of a specific service must contain at least three examples: 
- `simple` (without using adapters), 
- `routing` (using a chain of three standard TCP adapters), 
- `production` (using an existing subnet).

Each example must also contain a `Makefile` in the root with commands to run scripts that test the basic functionality of the service being tested.

## Echo Service

The `echo_service` is a test and basic example of using all possible network functions. This example verifies the functionality of adapters, encryption schemes, and anonymization algorithms.
