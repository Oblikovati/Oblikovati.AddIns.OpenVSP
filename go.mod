// The oblikovati-openvsp add-in: an Apache-2.0, clean-room pure-Go port of
// NASA OpenVSP 3.57.1 built as a native c-shared library (.so/.dll/.dylib) and
// browser WebAssembly (js-wasm) module loaded by the Oblikovati host. The
// shipped library links only the Apache-2.0 automation contract
// (oblikovati.org/api).
module oblikovati.org/openvsp

go 1.27.0

require oblikovati.org/api v0.171.0
