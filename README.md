# Parsing
one of the problems that i did find parsing is that tcp sometimes send uncomplete chuncks so for exemple he might send GE and second chunck be T / HTTP ....
so we need a stateful parser to do so to do so we need both buffering and state managemet (stateDone, stateInitialized)

# Headers

when parsing header the standered is to follow the RFC the most challening task in parsing headers are just the edge cases of the whitespace but we should also accepet multiple values 

# Body 