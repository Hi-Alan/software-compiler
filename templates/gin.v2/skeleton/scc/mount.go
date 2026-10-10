package scc

// APIMount is the transport mount point the generated routes hang from.
//
// It is this target's equivalent of the PHP target's framework-mounted api
// route file: a transport convention the target owns, not a compiler fact and
// not a business fact. The frontend client calls the paths the wire contract
// states (absolute, mount included), so the two halves agree because both
// read the same declaration — and a target that mounts elsewhere changes this
// one constant, not the compiler.
const APIMount = "/api"
