# Spec Delta

## MODIFIED Requirements

### Requirement: ROP-008 The binding checks the eight algorithms of HashAlgorithm

For [REF-008], the binding SHALL support each algorithm that a constant of `HashAlgorithm` names:
`SHA-224`, `SHA-256`, `SHA-384`, `SHA-512`, `SHA3-224`, `SHA3-256`, `SHA3-384` and `SHA3-512`. The
`algorithm` of a hash SHALL be equal to the text of the constant. Each other algorithm is an
algorithm that the binding does not support in [REF-008].

#### Scenario: ROP-008.01 A SHA3-512 hash that differs

- **WHEN** the candidate `rlink` has a `SHA3-512` hash, and the resolver gives other bytes
- **THEN** the operation reports the integrity-error category

#### Scenario: ROP-008.02 An algorithm that the binding does not support

- **WHEN** the candidate `rlink` has only a hash with the algorithm `SHA-999`
- **THEN** the operation reports the integrity-error category, and the message names `SHA-999`

#### Scenario: ROP-008.03 One of two hashes differs

- **WHEN** the candidate `rlink` has a `SHA-256` hash that matches the bytes and a `SHA-512` hash
  that differs
- **THEN** the operation reports the integrity-error category
