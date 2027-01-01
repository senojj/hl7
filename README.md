# hl7

An HL7v2 parser and query library intended for high-throughput.

Crafted deliberately by hand.

---

## Features

* **Zero-Allocation:** Ad-Hoc queries return direct spans into the raw ER7
buffer with zero heap allocations.
* **Pre-Compiled Terser Paths:** Compile terser expressions once into
stack-allocated structs for repeated execution across message streams.
* **Message Parser:** Parse messages into compact in-memory structures for
repeated queries over the same message.
* **Dynamic Delimiter Support:** Automatically respects custom field,
component, repetition, escape, and subcomponent delimiters defined in `MSH-1`
and `MSH-2`.

---

## Terser Path Syntax

Paths follow standard 1-based field/component indexing and 0-based repetition
indexing:

```text
SEG[(seg_rep)]-field[(field_rep)][-component[-subcomponent]]
```

| Expression | Resolves To |
| :--- | :--- |
| `MSH-9-1` | Message type code (e.g., `ADT`) |
| `MSH-9-2` | Trigger event (e.g., `A01`) |
| `PID-5-1` | Patient family name (first repetition) |
| `PID-3(1)-1` | Second repetition of patient identifier list, ID component |
| `OBX(0)-5` | Observation value of the first `OBX` segment |

