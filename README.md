# TODO

- [ ] Strings ending with `_MSG_ID` should be read as an UINT and not a String !!
- [x] Refactor the entry.Marshal() function to be able to determine the size of any int
- [x] Send chat message to all players
- [x] Enc/Dec object for every client (not global like it is right now)
- [x] Fix big packets send
- [x] Fix big packets reveive
- [ ] Figure out what those 08 00 00 05 packets are?
- [ ] Send an ACK of the 08 01 packets (last 8bytes)
- [ ] MongoDB utility/...
